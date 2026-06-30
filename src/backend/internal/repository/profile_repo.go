package repository

import (
	"sync"

	"duiyou/backend/internal/model"
)

// ProfileRepository 用户主页画像仓储接口（多租户隔离硬规则#12：查询均带 user_id 维度）。
// MVP 内存实现，生产环境替换为 PostgreSQL 实现（保持接口不变）。
// 幂等：CreateShareCard 接收 idempotencyKey（硬规则#45），相同键重复请求返回 ErrDuplicate。
type ProfileRepository interface {
	// CreateProfile 创建用户画像。已存在 user_id 返回 ErrDuplicate。
	CreateProfile(p *model.UserProfile) error
	// FindProfileByUserID 按 user_id 查询画像。不存在返回 ErrNotFound。
	FindProfileByUserID(userID string) (*model.UserProfile, error)
	// UpdateProfile 更新画像。不存在返回 ErrNotFound。
	UpdateProfile(p *model.UserProfile) error

	// CreateShareCard 创建分享卡片，并绑定幂等键（硬规则#45）。
	// idempotencyKey 已使用返回 ErrDuplicate。
	CreateShareCard(sc *model.ShareCard, idempotencyKey string) error
	// FindShareCardByTrackingCode 按追踪码查询卡片。不存在返回 ErrNotFound。
	FindShareCardByTrackingCode(code string) (*model.ShareCard, error)
	// FindShareCardByIdempotencyKey 按幂等键查询卡片（用于幂等返回原结果，硬规则#45）。
	// 不存在返回 ErrNotFound。
	FindShareCardByIdempotencyKey(key string) (*model.ShareCard, error)
}

// MemoryProfileRepo 内存画像仓储实现，线程安全。MVP 阶段使用。
// 内部维护 idempotencyKey → ShareCard 映射实现幂等（不污染 model 层）。
type MemoryProfileRepo struct {
	mu             sync.RWMutex
	profiles       map[string]*model.UserProfile // userID → profile
	shareCards     map[string]*model.ShareCard   // shareCardID → card
	byTrackingCode map[string]*model.ShareCard   // trackingCode → card
	byIdempKey     map[string]*model.ShareCard   // idempotencyKey → card
}

// NewMemoryProfileRepo 创建内存画像仓储。
func NewMemoryProfileRepo() *MemoryProfileRepo {
	return &MemoryProfileRepo{
		profiles:       map[string]*model.UserProfile{},
		shareCards:     map[string]*model.ShareCard{},
		byTrackingCode: map[string]*model.ShareCard{},
		byIdempKey:     map[string]*model.ShareCard{},
	}
}

// CreateProfile 创建用户画像。重复 user_id 返回 ErrDuplicate（多租户隔离：user_id 唯一）。
func (r *MemoryProfileRepo) CreateProfile(p *model.UserProfile) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.profiles[p.UserID]; exists {
		return ErrDuplicate
	}
	r.profiles[p.UserID] = cloneProfile(p)
	return nil
}

// FindProfileByUserID 按 user_id 查询画像。返回拷贝避免外部修改存储。
func (r *MemoryProfileRepo) FindProfileByUserID(userID string) (*model.UserProfile, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.profiles[userID]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneProfile(p), nil
}

// UpdateProfile 更新画像。不存在返回 ErrNotFound。
func (r *MemoryProfileRepo) UpdateProfile(p *model.UserProfile) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.profiles[p.UserID]; !exists {
		return ErrNotFound
	}
	r.profiles[p.UserID] = cloneProfile(p)
	return nil
}

// CreateShareCard 创建分享卡片，绑定幂等键（硬规则#45）。
// idempotencyKey 已使用返回 ErrDuplicate；trackingCode 重复亦返回 ErrDuplicate。
func (r *MemoryProfileRepo) CreateShareCard(sc *model.ShareCard, idempotencyKey string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if idempotencyKey != "" {
		if _, exists := r.byIdempKey[idempotencyKey]; exists {
			return ErrDuplicate
		}
	}
	if sc.TrackingCode != "" {
		if _, exists := r.byTrackingCode[sc.TrackingCode]; exists {
			return ErrDuplicate
		}
	}
	stored := cloneShareCard(sc)
	r.shareCards[sc.ID] = stored
	if sc.TrackingCode != "" {
		r.byTrackingCode[sc.TrackingCode] = stored
	}
	if idempotencyKey != "" {
		r.byIdempKey[idempotencyKey] = stored
	}
	return nil
}

// FindShareCardByTrackingCode 按追踪码查询卡片。返回拷贝。
func (r *MemoryProfileRepo) FindShareCardByTrackingCode(code string) (*model.ShareCard, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sc, ok := r.byTrackingCode[code]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneShareCard(sc), nil
}

// FindShareCardByIdempotencyKey 按幂等键查询卡片（用于幂等返回原结果，硬规则#45）。
func (r *MemoryProfileRepo) FindShareCardByIdempotencyKey(key string) (*model.ShareCard, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sc, ok := r.byIdempKey[key]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneShareCard(sc), nil
}

// cloneProfile 深拷贝 UserProfile（含切片字段），避免外部修改污染存储。
func cloneProfile(p *model.UserProfile) *model.UserProfile {
	if p == nil {
		return nil
	}
	cp := *p
	if p.InterestTags != nil {
		cp.InterestTags = append([]string(nil), p.InterestTags...)
	}
	if p.PersonalityTags != nil {
		cp.PersonalityTags = append([]string(nil), p.PersonalityTags...)
	}
	return &cp
}

// cloneShareCard 深拷贝 ShareCard（当前无切片字段，预留扩展）。
func cloneShareCard(sc *model.ShareCard) *model.ShareCard {
	if sc == nil {
		return nil
	}
	cp := *sc
	return &cp
}
