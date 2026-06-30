package repository

import (
	"sync"

	"duiyou/backend/internal/model"
)

// UserRepository 用户仓储接口（多租户隔离硬规则#12：查询均带 user_id 维度）。
// MVP 内存实现，生产环境替换为 PostgreSQL 实现（保持接口不变）。
type UserRepository interface {
	// Create 创建用户。phone 已由 service 层 hash。重复 phone 返回 ErrDuplicate。
	Create(u *model.User) error
	// FindByID 按 ID 查询。不存在返回 ErrNotFound。
	FindByID(id string) (*model.User, error)
	// FindByPhone 按 phone hash 查询。不存在返回 ErrNotFound。
	FindByPhone(phoneHash string) (*model.User, error)
	// Update 更新用户。不存在返回 ErrNotFound。
	Update(u *model.User) error
}

// MemoryUserRepo 内存实现，线程安全。MVP 阶段使用。
type MemoryUserRepo struct {
	mu      sync.RWMutex
	byID    map[string]*model.User
	byPhone map[string]*model.User
}

// NewMemoryUserRepo 创建内存用户仓储。
func NewMemoryUserRepo() *MemoryUserRepo {
	return &MemoryUserRepo{
		byID:    map[string]*model.User{},
		byPhone: map[string]*model.User{},
	}
}

// Create 创建用户。phone 重复返回 ErrDuplicate（AC：手机号唯一）。
func (r *MemoryUserRepo) Create(u *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.byPhone[u.Phone]; exists {
		return ErrDuplicate
	}
	// 深拷贝避免外部引用污染存储
	stored := *u
	r.byID[u.ID] = &stored
	r.byPhone[u.Phone] = &stored
	return nil
}

// FindByID 按 ID 查询。返回拷贝避免外部修改存储。
func (r *MemoryUserRepo) FindByID(id string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *u
	return &cp, nil
}

// FindByPhone 按 phone hash 查询。
func (r *MemoryUserRepo) FindByPhone(phoneHash string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.byPhone[phoneHash]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *u
	return &cp, nil
}

// Update 更新用户。不存在返回 ErrNotFound。
func (r *MemoryUserRepo) Update(u *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.byID[u.ID]; !exists {
		return ErrNotFound
	}
	stored := *u
	r.byID[u.ID] = &stored
	r.byPhone[u.Phone] = &stored
	return nil
}
