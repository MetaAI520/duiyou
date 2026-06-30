package repository

import (
	"sort"
	"sync"
	"time"

	"duiyou/backend/internal/model"
)

// RelationshipRepository 关系管家仓储接口（多租户隔离硬规则#12：查询均带 user_id 维度）。
// MVP 内存实现，生产环境替换为 PostgreSQL 实现（保持接口不变）。
type RelationshipRepository interface {
	// ===== 关系梯度 =====
	// CreateGradient 创建关系梯度。重复 ID 返回 ErrDuplicate。
	CreateGradient(g *model.RelationshipGradient) error
	// FindGradientByID 按 ID 查询关系梯度。不存在返回 ErrNotFound。
	FindGradientByID(id string) (*model.RelationshipGradient, error)
	// FindGradientByUsers 按双方 user_id 查询关系梯度（顺序无关）。
	// 不存在返回 ErrNotFound。
	FindGradientByUsers(userA, userB string) (*model.RelationshipGradient, error)
	// ListGradientsByUser 查询用户参与的所有关系梯度（按更新时间倒序）。
	ListGradientsByUser(userID string) ([]*model.RelationshipGradient, error)
	// UpdateGradient 更新关系梯度。不存在返回 ErrNotFound。
	UpdateGradient(g *model.RelationshipGradient) error

	// ===== 互动提醒 =====
	// CreateReminder 创建互动提醒。重复 ID 返回 ErrDuplicate。
	CreateReminder(r *model.InteractionReminder) error
	// ListRemindersByRelation 查询关系的所有提醒（按创建时间倒序）。
	ListRemindersByRelation(relationID string) ([]*model.InteractionReminder, error)
	// FindRecentReminder 查找指定关系+类型在 since 时间之后最近的提醒。
	// 用于幂等检查（3天内不重复）。不存在返回 ErrNotFound。
	FindRecentReminder(relationID, reminderType string, since time.Time) (*model.InteractionReminder, error)

	// ===== 提醒设置 =====
	// CreateReminderSettings 创建提醒设置。重复 user_id 返回 ErrDuplicate。
	CreateReminderSettings(s *model.ReminderSettings) error
	// FindReminderSettings 按 user_id 查询提醒设置。不存在返回 ErrNotFound。
	FindReminderSettings(userID string) (*model.ReminderSettings, error)
	// UpdateReminderSettings 更新提醒设置。不存在返回 ErrNotFound。
	UpdateReminderSettings(s *model.ReminderSettings) error
}

// MemoryRelationshipRepo 内存关系管家仓储实现，线程安全。MVP 阶段使用。
type MemoryRelationshipRepo struct {
	mu          sync.RWMutex
	gradients   map[string]*model.RelationshipGradient
	reminders   map[string]*model.InteractionReminder
	settings    map[string]*model.ReminderSettings // userID → settings
}

// NewMemoryRelationshipRepo 创建内存关系管家仓储。
func NewMemoryRelationshipRepo() *MemoryRelationshipRepo {
	return &MemoryRelationshipRepo{
		gradients: map[string]*model.RelationshipGradient{},
		reminders: map[string]*model.InteractionReminder{},
		settings:  map[string]*model.ReminderSettings{},
	}
}

// ===== 关系梯度 =====

// CreateGradient 创建关系梯度。重复 ID 返回 ErrDuplicate。
func (r *MemoryRelationshipRepo) CreateGradient(g *model.RelationshipGradient) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.gradients[g.ID]; exists {
		return ErrDuplicate
	}
	r.gradients[g.ID] = cloneGradient(g)
	return nil
}

// FindGradientByID 按 ID 查询关系梯度。返回拷贝避免外部修改存储。
func (r *MemoryRelationshipRepo) FindGradientByID(id string) (*model.RelationshipGradient, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	g, ok := r.gradients[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneGradient(g), nil
}

// FindGradientByUsers 按双方 user_id 查询关系梯度（顺序无关）。
func (r *MemoryRelationshipRepo) FindGradientByUsers(userA, userB string) (*model.RelationshipGradient, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, g := range r.gradients {
		if (g.UserAID == userA && g.UserBID == userB) ||
			(g.UserAID == userB && g.UserBID == userA) {
			return cloneGradient(g), nil
		}
	}
	return nil, ErrNotFound
}

// ListGradientsByUser 查询用户参与的所有关系梯度（按更新时间倒序）。
func (r *MemoryRelationshipRepo) ListGradientsByUser(userID string) ([]*model.RelationshipGradient, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*model.RelationshipGradient
	for _, g := range r.gradients {
		if g.UserAID == userID || g.UserBID == userID {
			result = append(result, cloneGradient(g))
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].UpdatedAt.After(result[j].UpdatedAt)
	})
	return result, nil
}

// UpdateGradient 更新关系梯度。不存在返回 ErrNotFound。
func (r *MemoryRelationshipRepo) UpdateGradient(g *model.RelationshipGradient) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.gradients[g.ID]; !exists {
		return ErrNotFound
	}
	r.gradients[g.ID] = cloneGradient(g)
	return nil
}

// ===== 互动提醒 =====

// CreateReminder 创建互动提醒。重复 ID 返回 ErrDuplicate。
func (r *MemoryRelationshipRepo) CreateReminder(reminder *model.InteractionReminder) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.reminders[reminder.ID]; exists {
		return ErrDuplicate
	}
	r.reminders[reminder.ID] = cloneReminder(reminder)
	return nil
}

// ListRemindersByRelation 查询关系的所有提醒（按创建时间倒序）。
func (r *MemoryRelationshipRepo) ListRemindersByRelation(relationID string) ([]*model.InteractionReminder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*model.InteractionReminder
	for _, rem := range r.reminders {
		if rem.RelationID == relationID {
			result = append(result, cloneReminder(rem))
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	return result, nil
}

// FindRecentReminder 查找指定关系+类型在 since 时间之后最近的提醒。
// 用于幂等检查（3天内不重复发送，AC-33）。不存在返回 ErrNotFound。
func (r *MemoryRelationshipRepo) FindRecentReminder(relationID, reminderType string, since time.Time) (*model.InteractionReminder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var found *model.InteractionReminder
	for _, rem := range r.reminders {
		if rem.RelationID != relationID || rem.Type != reminderType {
			continue
		}
		if !rem.CreatedAt.After(since) && !rem.CreatedAt.Equal(since) {
			continue // 早于 since，跳过
		}
		if found == nil || rem.CreatedAt.After(found.CreatedAt) {
			found = rem
		}
	}
	if found == nil {
		return nil, ErrNotFound
	}
	return cloneReminder(found), nil
}

// ===== 提醒设置 =====

// CreateReminderSettings 创建提醒设置。重复 user_id 返回 ErrDuplicate。
func (r *MemoryRelationshipRepo) CreateReminderSettings(s *model.ReminderSettings) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.settings[s.UserID]; exists {
		return ErrDuplicate
	}
	r.settings[s.UserID] = cloneSettings(s)
	return nil
}

// FindReminderSettings 按 user_id 查询提醒设置。不存在返回 ErrNotFound。
func (r *MemoryRelationshipRepo) FindReminderSettings(userID string) (*model.ReminderSettings, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.settings[userID]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneSettings(s), nil
}

// UpdateReminderSettings 更新提醒设置。不存在返回 ErrNotFound。
func (r *MemoryRelationshipRepo) UpdateReminderSettings(s *model.ReminderSettings) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.settings[s.UserID]; !exists {
		return ErrNotFound
	}
	r.settings[s.UserID] = cloneSettings(s)
	return nil
}

// ===== 辅助函数 =====

// cloneGradient 深拷贝关系梯度（Dimensions 是值类型，直接拷贝即可）。
func cloneGradient(g *model.RelationshipGradient) *model.RelationshipGradient {
	cp := *g
	return &cp
}

// cloneReminder 深拷贝互动提醒。
func cloneReminder(r *model.InteractionReminder) *model.InteractionReminder {
	cp := *r
	return &cp
}

// cloneSettings 深拷贝提醒设置。
func cloneSettings(s *model.ReminderSettings) *model.ReminderSettings {
	cp := *s
	return &cp
}
