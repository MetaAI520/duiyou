// Package service 实现业务逻辑层。AI原生产品：80%确定性代码（硬规则P6）。
// 通知系统：通知生成/列表/已读/偏好/推送Token/聚合。纯确定性，不调用LLM。
// 多租户隔离：所有操作强制校验 user_id（硬规则#12）。
// 通知文案 MVP 用模板（"XX给你发了一条消息"格式），AI轨后续替换为个性化文案（REQ-1301）。
package service

import (
	"errors"
	"sort"
	"strings"
	"time"

	"duiyou/backend/internal/model"
	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/repository"
)

const (
	// defaultListLimit 列表默认分页大小
	defaultListLimit = 20
	// maxListLimit 列表最大分页大小（防止滥用）
	maxListLimit = 100
	// aggregateWindow 聚合时间窗口（5分钟内同类型合并展示）
	aggregateWindow = 5 * time.Minute
	// notifTZName 免打扰时区名（AC-35.3，复用 user_service.go 的 shanghaiTZ 常量值）
	notifTZName = "Asia/Shanghai"
)

// UpdatePreferenceInput 更新通知偏好输入。nil 字段不更新（部分更新）。
type UpdatePreferenceInput struct {
	MessageNotify     *bool
	MatchNotify       *bool
	InteractionNotify *bool
	SystemNotify      *bool
	DoNotDisturbStart *string
	DoNotDisturbEnd   *string
}

// AggregatedNotification 聚合通知视图（同类型5分钟窗口内合并展示）。
// MVP 聚合文案用第一条正文；AI轨后续替换为个性化聚合文案（如"XX等3人点赞了你的动态"）。
type AggregatedNotification struct {
	Type      string    `json:"type"`
	Count     int       `json:"count"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	FirstAt   time.Time `json:"first_at"`
	LastAt    time.Time `json:"last_at"`
	RelatedID string    `json:"related_id"`
}

// NotificationService 通知业务服务。确定性代码，不依赖LLM（硬规则P6/P10）。
type NotificationService struct {
	repo     repository.NotificationRepository
	userRepo repository.UserRepository
	nowFunc  func() time.Time // 可注入时间，便于测试免打扰/过期
	tz       *time.Location   // 免打扰时区（AC-35.3）
}

// NewNotificationService 创建通知服务。时区默认 Asia/Shanghai（AC-35.3）。
func NewNotificationService(repo repository.NotificationRepository, userRepo repository.UserRepository) *NotificationService {
	loc, err := time.LoadLocation(notifTZName)
	if err != nil {
		loc = time.FixedZone("CST", 8*3600) // 兜底 UTC+8
	}
	return &NotificationService{
		repo:    repo,
		userRepo: userRepo,
		nowFunc: time.Now,
		tz:     loc,
	}
}

// SetNowFunc 注入时间函数，用于测试。生产环境不应调用。
func (s *NotificationService) SetNowFunc(f func() time.Time) { s.nowFunc = f }

// now 当前时间（可注入）。
func (s *NotificationService) now() time.Time { return s.nowFunc() }

// CreateNotification 创建通知（核心方法）。
// 行为规格（硬规则#64 AI行为规格）：
//   - 正常：类型开启 -> 创建记录，返回通知
//   - 边界：类型开关关闭 -> 返回 (nil, nil) 表示被偏好过滤（不创建记录，AC-35.2）
//   - 边界：免打扰时段 -> 仍创建记录（AC-35.3 仅影响推送，不影响记录创建）
//   - 异常：用户不存在 -> NOT_FOUND；类型非法 -> VALIDATION_ERROR
func (s *NotificationService) CreateNotification(userID, typ, title, body, relatedID string) (*model.Notification, error) {
	if !model.IsValidNotificationType(typ) {
		return nil, apierrors.New("VALIDATION_ERROR", "通知类型非法",
			"type 必须是 message/match/interaction/system",
			"请使用合法的通知类型")
	}
	if _, err := s.userRepo.FindByID(userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "用户不存在",
				"用户ID无效", "请重新登录")
		}
		return nil, err
	}
	pref := s.getOrCreatePreference(userID)
	// AC-35.2：类型开关关闭 -> 不创建记录（被偏好过滤）
	if !pref.IsTypeEnabled(typ) {
		return nil, nil
	}
	n := model.NewNotification(userID, typ, title, body, relatedID, s.now())
	if err := s.repo.Create(n); err != nil {
		return nil, err
	}
	// 免打扰时段仅影响推送（ShouldPush），不影响记录创建（AC-35.3）
	return n, nil
}

// ShouldPush 判断通知是否应推送（类型开启 + 非免打扰时段）。
// MVP 无实际推送通道，仅暴露判断供推送层调用（AC-35.3）。
func (s *NotificationService) ShouldPush(n *model.Notification, pref *model.NotificationPreference) bool {
	if pref == nil {
		pref = model.NewNotificationPreference(n.UserID)
	}
	if !pref.IsTypeEnabled(n.Type) {
		return false
	}
	return !pref.IsDoNotDisturb(s.now().In(s.tz))
}

// ListNotifications 列表查询（过滤过期 AC-36.4 + 分类筛选 + 倒序 + 分页）+ 未读数。
// filterType: "all" 或具体类型。
func (s *NotificationService) ListNotifications(userID, filterType string, limit, offset int) ([]*model.Notification, int, error) {
	if filterType != repository.FilterTypeAll && !model.IsValidNotificationType(filterType) {
		return nil, 0, apierrors.New("VALIDATION_ERROR", "筛选类型非法",
			"filter type 必须是 all/message/match/interaction/system",
			"请使用合法的筛选类型")
	}
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}
	if offset < 0 {
		offset = 0
	}
	list, err := s.repo.ListByUserID(userID, filterType, limit, offset, s.now())
	if err != nil {
		return nil, 0, err
	}
	unread, err := s.repo.CountUnread(userID, s.now())
	if err != nil {
		return nil, 0, err
	}
	return list, unread, nil
}

// MarkRead 标记单条已读（多租户：跨用户返回 NOT_FOUND，硬规则#12）。
func (s *NotificationService) MarkRead(userID, id string) error {
	if err := s.repo.MarkRead(userID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apierrors.New("NOT_FOUND", "通知不存在",
				"通知ID无效或不属于当前用户", "请刷新通知列表")
		}
		return err
	}
	return nil
}

// MarkAllRead 标记某用户全部未读通知为已读。
func (s *NotificationService) MarkAllRead(userID string) error {
	return s.repo.MarkAllRead(userID)
}

// GetPreference 获取通知偏好。不存在则返回默认偏好（AC-35.2/35.3 默认值）。
func (s *NotificationService) GetPreference(userID string) (*model.NotificationPreference, error) {
	pref, err := s.repo.FindPreferenceByUserID(userID)
	if err == nil {
		return pref, nil
	}
	if errors.Is(err, repository.ErrNotFound) {
		return model.NewNotificationPreference(userID), nil // 返回默认，不持久化
	}
	return nil, err
}

// getOrCreatePreference 内部获取偏好，不存在则创建并持久化默认偏好。
func (s *NotificationService) getOrCreatePreference(userID string) *model.NotificationPreference {
	pref, err := s.repo.FindPreferenceByUserID(userID)
	if err == nil {
		return pref
	}
	if !errors.Is(err, repository.ErrNotFound) {
		// 查询异常：兜底返回默认偏好（fail-open，不阻断通知创建）
		return model.NewNotificationPreference(userID)
	}
	def := model.NewNotificationPreference(userID)
	if err := s.repo.CreatePreference(def); err != nil {
		// 并发创建：重新查找
		if p, e := s.repo.FindPreferenceByUserID(userID); e == nil {
			return p
		}
	}
	return def
}

// UpdatePreference 更新通知偏好（按类型开关 + 免打扰时段）。
// 不存在则创建默认后更新（upsert）。nil 字段不更新。
// 多租户隔离：仅本人可设置自己的偏好（硬规则#12）。
func (s *NotificationService) UpdatePreference(userID string, in UpdatePreferenceInput) (*model.NotificationPreference, error) {
	// 校验用户存在
	if _, err := s.userRepo.FindByID(userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "用户不存在",
				"用户ID无效", "请重新登录")
		}
		return nil, err
	}
	// 校验 DND 时段格式
	if in.DoNotDisturbStart != nil && !isValidHHMM(*in.DoNotDisturbStart) {
		return nil, apierrors.New("VALIDATION_ERROR", "免打扰开始时间格式错误",
			"需 HH:MM 格式", "请使用如 22:00 的格式")
	}
	if in.DoNotDisturbEnd != nil && !isValidHHMM(*in.DoNotDisturbEnd) {
		return nil, apierrors.New("VALIDATION_ERROR", "免打扰结束时间格式错误",
			"需 HH:MM 格式", "请使用如 08:00 的格式")
	}
	pref := s.getOrCreatePreference(userID)
	if in.MessageNotify != nil {
		pref.MessageNotify = *in.MessageNotify
	}
	if in.MatchNotify != nil {
		pref.MatchNotify = *in.MatchNotify
	}
	if in.InteractionNotify != nil {
		pref.InteractionNotify = *in.InteractionNotify
	}
	if in.SystemNotify != nil {
		pref.SystemNotify = *in.SystemNotify
	}
	if in.DoNotDisturbStart != nil {
		pref.DoNotDisturbStart = *in.DoNotDisturbStart
	}
	if in.DoNotDisturbEnd != nil {
		pref.DoNotDisturbEnd = *in.DoNotDisturbEnd
	}
	// upsert：已存在则 Update，不存在则 Create
	if err := s.repo.UpdatePreference(pref); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			if e := s.repo.CreatePreference(pref); e != nil {
				if errors.Is(e, repository.ErrDuplicate) {
					// 并发创建：重新 Update
					if e2 := s.repo.UpdatePreference(pref); e2 != nil {
						return nil, e2
					}
				} else {
					return nil, e
				}
			}
		} else {
			return nil, err
		}
	}
	return pref, nil
}

// RegisterPushToken 注册设备推送Token（幂等硬规则#45）。
// 幂等两层：
//   - 中间件级：相同 idempotencyKey 返回原 PushToken
//   - 业务级：相同 (userID, token) 返回原 PushToken（同 token 不重复创建）
func (s *NotificationService) RegisterPushToken(userID, token, platform, idempotencyKey string) (*model.PushToken, error) {
	if idempotencyKey == "" {
		return nil, apierrors.New("INVALID_IDEMPOTENCY_KEY", "缺少幂等键",
			"写操作必须携带 Idempotency-Key（硬规则#45）",
			"生成唯一幂等键后重试")
	}
	if token == "" {
		return nil, apierrors.New("VALIDATION_ERROR", "Token 不能为空",
			"推送 token 必填", "请提供有效的推送 token")
	}
	if !model.IsValidPushPlatform(platform) {
		return nil, apierrors.New("VALIDATION_ERROR", "平台非法",
			"platform 必须是 ios/android",
			"请使用合法的平台标识")
	}
	if _, err := s.userRepo.FindByID(userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "用户不存在",
				"用户ID无效", "请重新登录")
		}
		return nil, err
	}
	// 幂等1：相同 idempotencyKey 返回原结果
	if existing, err := s.repo.FindPushTokenByIdempotencyKey(idempotencyKey); err == nil {
		return existing, nil
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	// 幂等2：相同 (userID, token) 返回原结果（业务幂等，硬规则#45）
	if existing, err := s.repo.FindPushTokenByUserAndToken(userID, token); err == nil {
		return existing, nil
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	pt := model.NewPushToken(userID, token, platform, s.now())
	if err := s.repo.CreatePushToken(pt, idempotencyKey); err != nil {
		// 并发场景：相同 key 或 token 已被并发创建，重新查询返回
		if errors.Is(err, repository.ErrDuplicate) {
			if existing, e := s.repo.FindPushTokenByIdempotencyKey(idempotencyKey); e == nil {
				return existing, nil
			}
			if existing, e := s.repo.FindPushTokenByUserAndToken(userID, token); e == nil {
				return existing, nil
			}
		}
		return nil, err
	}
	return pt, nil
}

// AggregateNotifications 批量聚合（MVP：同类型5分钟窗口内合并展示）。
// 查询 since 之后的通知，按类型分桶，每桶内按5分钟窗口聚合。
// 多租户隔离：仅查询 userID 的通知（硬规则#12）。
func (s *NotificationService) AggregateNotifications(userID string, since time.Time) ([]*AggregatedNotification, error) {
	// 查询全部未过期通知（limit 取最大值，过滤 CreatedAt >= since 由本层完成）
	list, err := s.repo.ListByUserID(userID, repository.FilterTypeAll, maxListLimit, 0, s.now())
	if err != nil {
		return nil, err
	}
	// 按 type 分桶（仅保留 CreatedAt >= since）
	buckets := map[string][]*model.Notification{}
	for _, n := range list {
		if n.CreatedAt.Before(since) {
			continue
		}
		buckets[n.Type] = append(buckets[n.Type], n)
	}
	var result []*AggregatedNotification
	for typ, items := range buckets {
		// 桶内按时间正序（窗口聚合需有序）
		sort.Slice(items, func(i, j int) bool {
			return items[i].CreatedAt.Before(items[j].CreatedAt)
		})
		// 滑动5分钟窗口聚合
		var cur *AggregatedNotification
		for _, n := range items {
			if cur == nil || n.CreatedAt.Sub(cur.FirstAt) >= aggregateWindow {
				// 开新窗口
				if cur != nil {
					result = append(result, cur)
				}
				cur = &AggregatedNotification{
					Type:      typ,
					Count:     1,
					Title:     n.Title,
					Body:      n.Body,
					FirstAt:   n.CreatedAt,
					LastAt:    n.CreatedAt,
					RelatedID: n.RelatedID,
				}
			} else {
				cur.Count++
				cur.LastAt = n.CreatedAt
			}
		}
		if cur != nil {
			result = append(result, cur)
		}
	}
	// 按 FirstAt 倒序输出
	sort.Slice(result, func(i, j int) bool {
		return result[i].FirstAt.After(result[j].FirstAt)
	})
	return result, nil
}

// isValidHHMM 校验 "HH:MM" 格式。
func isValidHHMM(s string) bool {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return false
	}
	if len(parts[0]) != 2 || len(parts[1]) != 2 {
		return false
	}
	h, m := 0, 0
	for _, ch := range parts[0] {
		if ch < '0' || ch > '9' {
			return false
		}
		h = h*10 + int(ch-'0')
	}
	for _, ch := range parts[1] {
		if ch < '0' || ch > '9' {
			return false
		}
		m = m*10 + int(ch-'0')
	}
	return h >= 0 && h <= 23 && m >= 0 && m <= 59
}
