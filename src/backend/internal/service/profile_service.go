// Package service 实现业务逻辑层。AI原生产品：80%确定性代码（硬规则P6）。
// 个人主页系统：获取主页/可见性设置/分享卡片/画像内容更新。纯确定性，不调用LLM。
package service

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"duiyou/backend/internal/model"
	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/repository"
)

const (
	// shareCardImageURLPlaceholder 分享卡片图片URL占位（T11.3 不渲染真实图片，AI轨/前端后续填充）
	shareCardImageURLPlaceholder = "https://cdn.duiyou.app/share/pending.png"
	// shareCardType 灵魂画像分享的卡片类型
	shareCardType = model.ShareCardTypeSoulPortrait
	// bioMaxLength 个性签名最大长度（AC-28.1 编辑即时生效，限制长度防止滥用）
	bioMaxLength = 200
	// tagMaxCount 标签最大数量（兴趣/性格各）
	tagMaxCount = 20
	// tagMaxLength 单个标签最大长度
	tagMaxLength = 30
)

// sensitiveWords 敏感词列表（AC-28.3 昵称/签名更新需敏感词校验）。
// MVP 简单关键词列表，生产环境接入第三方审核API（REQ-0801）。
// 注：本任务 T11.3 不修改已提交的 user_handler.go（PUT /api/v1/profile 昵称更新），
// 此列表用于 UserProfile.Bio/Tags 的更新校验，并通过 service 层测试覆盖。
var sensitiveWords = []string{
	"广告", "微信号", "微信", "qq", "赌博", "色情", "卖淫", "毒品", "drugs",
	"fuck", "shit", "政治敏感", "反动", "诈骗", "传销", "六合彩", "博彩",
}

// ProfileView 用户主页视图（按可见性过滤后返回给查看者）。
// 包含基础 User 信息（昵称/头像）+ 过滤后的 UserProfile 字段。
type ProfileView struct {
	UserID             string   `json:"user_id"`
	Nickname           string   `json:"nickname"`
	AvatarURL          string   `json:"avatar_url"`
	SoulPortrait       string   `json:"soul_portrait"`
	InterestTags       []string `json:"interest_tags"`
	PersonalityTags    []string `json:"personality_tags"`
	Bio                string   `json:"bio"`
	PortraitVisibility string   `json:"portrait_visibility"`
	IsSelf             bool     `json:"is_self"`
}

// UpdateProfileContentInput 更新画像内容输入（Bio/Tags）。nil 字段不更新。
// 用于未来 PUT /api/v1/profile 扩展画像内容更新，本任务 T11.3 通过 service 层暴露并测试。
type UpdateProfileContentInput struct {
	Bio             *string
	InterestTags    *[]string
	PersonalityTags *[]string
}

// ProfileService 个人主页业务服务。确定性代码，不依赖LLM（硬规则P6/P10）。
// 多租户隔离：所有操作强制校验 user_id（硬规则#12）。
type ProfileService struct {
	profileRepo repository.ProfileRepository
	userRepo    repository.UserRepository
	nowFunc     func() time.Time // 可注入时间，便于测试 UpdatedAt
}

// NewProfileService 创建个人主页服务。
func NewProfileService(profileRepo repository.ProfileRepository, userRepo repository.UserRepository) *ProfileService {
	return &ProfileService{
		profileRepo: profileRepo,
		userRepo:    userRepo,
		nowFunc:     time.Now,
	}
}

// SetNowFunc 注入时间函数，用于测试。生产环境不应调用。
func (s *ProfileService) SetNowFunc(f func() time.Time) {
	s.nowFunc = f
}

// GetProfile 获取用户个人主页（GET /api/v1/profile/:uid）。
// 多租户隔离（硬规则#12）：viewerID != targetUID 时按对方 PortraitVisibility 过滤画像字段。
//   - viewer == target: 返回完整画像（自己的主页）
//   - public: 他人可见灵魂画像+兴趣标签+性格标签+签名
//   - friends_only: 他人可见兴趣标签+签名（隐藏灵魂画像+性格标签）
//   - private: 他人仅可见昵称+头像（隐藏所有画像信息）
//
// 画像不存在时按默认画像（friends_only）返回基础视图。
func (s *ProfileService) GetProfile(viewerID, targetUID string) (*ProfileView, error) {
	if targetUID == "" {
		return nil, apierrors.New("VALIDATION_ERROR", "参数错误",
			"target uid 不能为空", "请检查请求路径")
	}
	user, err := s.userRepo.FindByID(targetUID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "用户不存在",
				"目标用户ID无效", "请检查用户ID")
		}
		return nil, err
	}
	profile, err := s.profileRepo.FindProfileByUserID(targetUID)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
		// 画像未创建：返回默认画像视图（visibility=friends_only，所有画像字段为空）
		profile = model.NewUserProfile(targetUID)
	}
	sp, it, pt, bio := profile.VisibleFieldsFor(viewerID)
	return &ProfileView{
		UserID:             user.ID,
		Nickname:           user.Nickname,
		AvatarURL:          user.AvatarURL,
		SoulPortrait:       sp,
		InterestTags:       ensureStringSlice(it),
		PersonalityTags:    ensureStringSlice(pt),
		Bio:                bio,
		PortraitVisibility: profile.PortraitVisibility,
		IsSelf:             viewerID == targetUID,
	}, nil
}

// UpdatePortraitVisibility 设置灵魂画像可见性（PUT /api/v1/profile/portrait/visibility）。
// 多租户隔离：仅本人可设置自己的画像可见性（硬规则#12）。
// visibility 必须是合法枚举值（硬规则#44 状态机显式定义）。
// 画像不存在时自动创建默认画像后更新可见性。
func (s *ProfileService) UpdatePortraitVisibility(userID, visibility string) (*model.UserProfile, error) {
	if !model.IsValidPortraitVisibility(visibility) {
		return nil, apierrors.New("VALIDATION_ERROR", "可见性参数非法",
			"visibility 必须是 public/friends_only/private",
			"请使用合法的可见性值")
	}
	profile, err := s.profileRepo.FindProfileByUserID(userID)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
		// 画像未创建：自动创建默认画像
		profile = model.NewUserProfile(userID)
		if err := s.profileRepo.CreateProfile(profile); err != nil {
			// 并发创建：重新查找
			if errors.Is(err, repository.ErrDuplicate) {
				profile, err = s.profileRepo.FindProfileByUserID(userID)
				if err != nil {
					return nil, err
				}
			} else {
				return nil, err
			}
		}
	}
	profile.PortraitVisibility = visibility
	profile.UpdatedAt = s.nowFunc()
	if err := s.profileRepo.UpdateProfile(profile); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "画像不存在",
				"用户画像未初始化", "请先访问个人主页")
		}
		return nil, err
	}
	return profile, nil
}

// CreateShareCard 生成灵魂画像分享卡片（POST /api/v1/profile/portrait/share）。
// 幂等（硬规则#45）：相同 idempotencyKey 返回原 ShareCard，不重复创建。
// idempotencyKey 为空时返回校验错误（应用层兜底，中间件已强制非空）。
// 返回 ShareCard 含 tracking_code + image_url 占位（T11.3 不渲染真实图片，AI轨/前端后续填充）。
// 多租户隔离：仅本人可为自己的画像生成分享卡片（硬规则#12）。
func (s *ProfileService) CreateShareCard(userID, idempotencyKey string) (*model.ShareCard, error) {
	if idempotencyKey == "" {
		return nil, apierrors.New("INVALID_IDEMPOTENCY_KEY", "缺少幂等键",
			"写操作必须携带 Idempotency-Key（硬规则#45）",
			"生成唯一幂等键后重试")
	}
	// 幂等：相同 key 已存在则返回原 ShareCard
	if existing, err := s.profileRepo.FindShareCardByIdempotencyKey(idempotencyKey); err == nil {
		return existing, nil
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	// 校验用户存在（多租户隔离：画像归属用户）
	if _, err := s.userRepo.FindByID(userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "用户不存在",
				"用户ID无效", "请重新登录")
		}
		return nil, err
	}
	// 生成唯一 tracking_code：使用 UUID 确保全局唯一
	trackingCode := "sc_" + uuid.NewString()
	sc := model.NewShareCard(userID, shareCardType, shareCardImageURLPlaceholder, trackingCode)
	if err := s.profileRepo.CreateShareCard(sc, idempotencyKey); err != nil {
		// 并发场景：相同 key 已被并发创建，重新查询返回原卡片
		if errors.Is(err, repository.ErrDuplicate) {
			return s.profileRepo.FindShareCardByIdempotencyKey(idempotencyKey)
		}
		return nil, err
	}
	return sc, nil
}

// UpdateProfileContent 更新画像内容（Bio/Tags）。含敏感词校验（AC-28.3）。
// 多租户隔离：仅本人可更新自己的画像内容（硬规则#12）。
// 本任务 T11.3 通过 service 层暴露，HTTP 端点扩展由后续任务接入（不修改已提交的 user_handler.go）。
func (s *ProfileService) UpdateProfileContent(userID string, in UpdateProfileContentInput) (*model.UserProfile, error) {
	// 敏感词校验（AC-28.3）
	if in.Bio != nil {
		if len(*in.Bio) > bioMaxLength {
			return nil, apierrors.New("VALIDATION_ERROR", "签名过长",
				"个性签名超过最大长度", "请精简后重试")
		}
		if word := HasSensitiveWord(*in.Bio); word != "" {
			return nil, apierrors.New("SENSITIVE_WORD", "签名包含敏感词",
				"命中敏感词: "+word, "请修改后重试")
		}
	}
	if in.InterestTags != nil {
		if err := validateTags(*in.InterestTags); err != nil {
			return nil, err
		}
	}
	if in.PersonalityTags != nil {
		if err := validateTags(*in.PersonalityTags); err != nil {
			return nil, err
		}
	}
	profile, err := s.profileRepo.FindProfileByUserID(userID)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
		// 画像未创建：自动创建默认画像
		profile = model.NewUserProfile(userID)
		if err := s.profileRepo.CreateProfile(profile); err != nil {
			if errors.Is(err, repository.ErrDuplicate) {
				profile, err = s.profileRepo.FindProfileByUserID(userID)
				if err != nil {
					return nil, err
				}
			} else {
				return nil, err
			}
		}
	}
	if in.Bio != nil {
		profile.Bio = *in.Bio
	}
	if in.InterestTags != nil {
		profile.InterestTags = append([]string(nil), *in.InterestTags...)
	}
	if in.PersonalityTags != nil {
		profile.PersonalityTags = append([]string(nil), *in.PersonalityTags...)
	}
	profile.UpdatedAt = s.nowFunc()
	if err := s.profileRepo.UpdateProfile(profile); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "画像不存在",
				"用户画像未初始化", "请先访问个人主页")
		}
		return nil, err
	}
	return profile, nil
}

// HasSensitiveWord 检查文本是否包含敏感词，命中返回首个敏感词，未命中返回空字符串（AC-28.3）。
// 大小写不敏感（适配 fuck/FUCK 等变体）。MVP 简单包含匹配，生产环境接第三方审核API（REQ-0801）。
func HasSensitiveWord(text string) string {
	lower := strings.ToLower(text)
	for _, w := range sensitiveWords {
		if strings.Contains(lower, strings.ToLower(w)) {
			return w
		}
	}
	return ""
}

// validateTags 校验标签列表长度与单个标签长度。
func validateTags(tags []string) error {
	if len(tags) > tagMaxCount {
		return apierrors.New("VALIDATION_ERROR", "标签数量过多",
			"标签数量超过最大限制", "请精简标签列表")
	}
	for _, t := range tags {
		if len(t) > tagMaxLength {
			return apierrors.New("VALIDATION_ERROR", "单个标签过长",
				"标签超过最大长度", "请精简标签内容")
		}
		if word := HasSensitiveWord(t); word != "" {
			return apierrors.New("SENSITIVE_WORD", "标签包含敏感词",
				"命中敏感词: "+word, "请修改后重试")
		}
	}
	return nil
}

// ensureStringSlice 确保 nil 切片序列化为空数组 [] 而非 null（JSON 一致性）。
func ensureStringSlice(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
