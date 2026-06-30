package repository

import (
	"sort"
	"sync"
	"time"

	"duiyou/backend/internal/model"
)

// FilterTypeAll 表示不按类型筛选（查询全部类型）。
const FilterTypeAll = "all"

// NotificationRepository 通知仓储接口（多租户隔离硬规则#12：查询均带 user_id 维度）。
// MVP 内存实现，生产环境替换为 PostgreSQL 实现（保持接口不变）。
// 过期过滤（AC-36.4）：List/Count 方法接收 now 参数，过滤 ExpiresAt < now 的记录。
// PushToken 幂等（硬规则#45）：CreatePushToken 绑定 idempotencyKey，同 key 或同 (userID, token) 返回 ErrDuplicate。
type NotificationRepository interface {
	// Create 创建通知记录。
	Create(n *model.Notification) error
	// FindByID 按 ID 查询。不存在返回 ErrNotFound。
	FindByID(id string) (*model.Notification, error)
	// ListByUserID 按 user_id 查询通知列表。
	//   filterType: "all" 或具体类型；now: 过滤已过期记录（AC-36.4）；按 CreatedAt 倒序；分页。
	ListByUserID(userID, filterType string, limit, offset int, now time.Time) ([]*model.Notification, error)
	// MarkRead 标记单条已读。多租户：userID 不匹配返回 ErrNotFound（硬规则#12）。
	MarkRead(userID, id string) error
	// MarkAllRead 标记某用户全部未读通知为已读。
	MarkAllRead(userID string) error
	// CountUnread 统计未读数（过滤已过期，AC-36.4）。
	CountUnread(userID string, now time.Time) (int, error)

	// CreatePreference 创建通知偏好。已存在 user_id 返回 ErrDuplicate。
	CreatePreference(p *model.NotificationPreference) error
	// FindPreferenceByUserID 按 user_id 查询偏好。不存在返回 ErrNotFound。
	FindPreferenceByUserID(userID string) (*model.NotificationPreference, error)
	// UpdatePreference 更新偏好。不存在返回 ErrNotFound。
	UpdatePreference(p *model.NotificationPreference) error

	// CreatePushToken 创建推送Token，绑定幂等键（硬规则#45）。
	//   idempotencyKey 已使用 或 (userID, token) 已存在 均返回 ErrDuplicate。
	CreatePushToken(pt *model.PushToken, idempotencyKey string) error
	// FindPushTokenByUserAndToken 按 (userID, token) 查询（业务幂等）。不存在返回 ErrNotFound。
	FindPushTokenByUserAndToken(userID, token string) (*model.PushToken, error)
	// FindPushTokenByIdempotencyKey 按幂等键查询（中间件级幂等返回原结果，硬规则#45）。不存在返回 ErrNotFound。
	FindPushTokenByIdempotencyKey(key string) (*model.PushToken, error)
}

// MemoryNotificationRepo 内存通知仓储实现，线程安全。MVP 阶段使用。
// 内部维护 idempotencyKey → PushToken 与 (userID, token) → PushToken 映射实现幂等（不污染 model 层）。
type MemoryNotificationRepo struct {
	mu              sync.RWMutex
	byID            map[string]*model.Notification              // notificationID → notification
	prefs           map[string]*model.NotificationPreference   // userID → preference
	pushTokens      map[string]*model.PushToken                 // pushTokenID → token
	pushByUserToken map[string]*model.PushToken                 // "userID:token" → token
	pushByIdemp     map[string]*model.PushToken                 // idempotencyKey → token
}

// NewMemoryNotificationRepo 创建内存通知仓储。
func NewMemoryNotificationRepo() *MemoryNotificationRepo {
	return &MemoryNotificationRepo{
		byID:            map[string]*model.Notification{},
		prefs:           map[string]*model.NotificationPreference{},
		pushTokens:      map[string]*model.PushToken{},
		pushByUserToken: map[string]*model.PushToken{},
		pushByIdemp:     map[string]*model.PushToken{},
	}
}

// Create 创建通知。存储深拷贝避免外部修改污染。
func (r *MemoryNotificationRepo) Create(n *model.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *n
	r.byID[n.ID] = &cp
	return nil
}

// FindByID 按 ID 查询。返回拷贝。
func (r *MemoryNotificationRepo) FindByID(id string) (*model.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n, ok := r.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *n
	return &cp, nil
}

// ListByUserID 按 user_id 查询通知列表（AC-36.4 过期过滤 + 倒序 + 分页）。
func (r *MemoryNotificationRepo) ListByUserID(userID, filterType string, limit, offset int, now time.Time) ([]*model.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var list []*model.Notification
	for _, n := range r.byID {
		if n.UserID != userID {
			continue // 多租户隔离（硬规则#12）
		}
		if filterType != FilterTypeAll && n.Type != filterType {
			continue
		}
		if now.After(n.ExpiresAt) {
			continue // 已过期过滤（AC-36.4）
		}
		cp := *n
		list = append(list, &cp)
	}
	// 按 CreatedAt 倒序
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})
	// 分页
	if offset >= len(list) {
		return []*model.Notification{}, nil
	}
	list = list[offset:]
	if limit > 0 && limit < len(list) {
		list = list[:limit]
	}
	return list, nil
}

// MarkRead 标记单条已读（多租户：userID 不匹配返回 ErrNotFound，硬规则#12）。
func (r *MemoryNotificationRepo) MarkRead(userID, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.byID[id]
	if !ok || n.UserID != userID {
		return ErrNotFound // 不泄露存在性
	}
	n.IsRead = true
	return nil
}

// MarkAllRead 标记某用户全部未读通知为已读。
func (r *MemoryNotificationRepo) MarkAllRead(userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, n := range r.byID {
		if n.UserID == userID {
			n.IsRead = true
		}
	}
	return nil
}

// CountUnread 统计未读数（过滤已过期，AC-36.4）。
func (r *MemoryNotificationRepo) CountUnread(userID string, now time.Time) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	count := 0
	for _, n := range r.byID {
		if n.UserID == userID && !n.IsRead && !now.After(n.ExpiresAt) {
			count++
		}
	}
	return count, nil
}

// CreatePreference 创建偏好。重复 user_id 返回 ErrDuplicate。
func (r *MemoryNotificationRepo) CreatePreference(p *model.NotificationPreference) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.prefs[p.UserID]; exists {
		return ErrDuplicate
	}
	cp := *p
	r.prefs[p.UserID] = &cp
	return nil
}

// FindPreferenceByUserID 按 user_id 查询偏好。返回拷贝。
func (r *MemoryNotificationRepo) FindPreferenceByUserID(userID string) (*model.NotificationPreference, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.prefs[userID]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *p
	return &cp, nil
}

// UpdatePreference 更新偏好。不存在返回 ErrNotFound。
func (r *MemoryNotificationRepo) UpdatePreference(p *model.NotificationPreference) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.prefs[p.UserID]; !exists {
		return ErrNotFound
	}
	cp := *p
	r.prefs[p.UserID] = &cp
	return nil
}

// CreatePushToken 创建推送Token，绑定幂等键（硬规则#45）。
// idempotencyKey 已使用 或 (userID, token) 已存在 均返回 ErrDuplicate。
func (r *MemoryNotificationRepo) CreatePushToken(pt *model.PushToken, idempotencyKey string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	userTokenKey := pt.UserID + ":" + pt.Token
	if _, exists := r.pushByUserToken[userTokenKey]; exists {
		return ErrDuplicate // 业务幂等：同 token 不重复
	}
	if idempotencyKey != "" {
		if _, exists := r.pushByIdemp[idempotencyKey]; exists {
			return ErrDuplicate // 中间件级幂等
		}
	}
	stored := *pt
	r.pushTokens[pt.ID] = &stored
	r.pushByUserToken[userTokenKey] = &stored
	if idempotencyKey != "" {
		r.pushByIdemp[idempotencyKey] = &stored
	}
	return nil
}

// FindPushTokenByUserAndToken 按 (userID, token) 查询（业务幂等）。返回拷贝。
func (r *MemoryNotificationRepo) FindPushTokenByUserAndToken(userID, token string) (*model.PushToken, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	pt, ok := r.pushByUserToken[userID+":"+token]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *pt
	return &cp, nil
}

// FindPushTokenByIdempotencyKey 按幂等键查询（中间件级幂等返回原结果，硬规则#45）。返回拷贝。
func (r *MemoryNotificationRepo) FindPushTokenByIdempotencyKey(key string) (*model.PushToken, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	pt, ok := r.pushByIdemp[key]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *pt
	return &cp, nil
}
