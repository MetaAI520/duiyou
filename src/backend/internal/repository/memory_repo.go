package repository

import (
	"sort"
	"strings"
	"sync"
	"time"

	"duiyou/backend/internal/model"
)

// MemoryRepository 记忆回廊仓储接口（多租户隔离硬规则#12：查询均带 user_id 维度）。
// MVP 内存实现，生产环境替换为 PostgreSQL 实现（保持接口不变）。
type MemoryRepository interface {
	// ===== 互动节点 =====
	// CreateInteractionNode 创建互动节点。重复 ID 返回 ErrDuplicate。
	CreateInteractionNode(n *model.InteractionNode) error
	// FindInteractionNode 按 ID 查询互动节点。不存在返回 ErrNotFound。
	FindInteractionNode(id string) (*model.InteractionNode, error)
	// ListInteractionNodesByPair 查询双方互动节点（顺序无关，按 OccurredAt 倒序）。
	// 仅返回 visible=true 的节点（AC-29.3：隐藏节点不返回）。
	ListInteractionNodesByPair(userA, userB string) ([]*model.InteractionNode, error)
	// ListInteractionNodesByUser 查询用户参与的所有互动节点（跨所有 peer）。
	// 用于关系记忆检索（REQ-1103）。仅返回 visible=true。
	ListInteractionNodesByUser(userID string) ([]*model.InteractionNode, error)
	// FirstInteractionAt 查询双方首个互动节点的时间。无记录返回 ErrNotFound。
	FirstInteractionAt(userA, userB string) (time.Time, error)
	// UpdateInteractionNode 更新互动节点（隐藏用）。不存在返回 ErrNotFound。
	UpdateInteractionNode(n *model.InteractionNode) error

	// ===== 里程碑 =====
	// CreateMilestone 创建里程碑。重复 ID 返回 ErrDuplicate。
	CreateMilestone(m *model.Milestone) error
	// FindMilestone 按 ID 查询里程碑。不存在返回 ErrNotFound。
	FindMilestone(id string) (*model.Milestone, error)
	// FindMilestoneByRelation 按关系对ID+类型查找里程碑（幂等检查用，AC-30.1）。
	// 不存在返回 ErrNotFound。
	FindMilestoneByRelation(relationID, mType string) (*model.Milestone, error)
	// ListMilestonesByRelation 查询关系对的所有里程碑（按 TriggeredAt 倒序）。
	ListMilestonesByRelation(relationID string) ([]*model.Milestone, error)
	// UpdateMilestone 更新里程碑（分享用）。不存在返回 ErrNotFound。
	UpdateMilestone(m *model.Milestone) error
}

// MemoryMemoryRepo 内存记忆回廊仓储实现，线程安全。MVP 阶段使用。
type MemoryMemoryRepo struct {
	mu         sync.RWMutex
	nodes      map[string]*model.InteractionNode
	milestones map[string]*model.Milestone
}

// NewMemoryMemoryRepo 创建内存记忆回廊仓储。
func NewMemoryMemoryRepo() *MemoryMemoryRepo {
	return &MemoryMemoryRepo{
		nodes:      map[string]*model.InteractionNode{},
		milestones: map[string]*model.Milestone{},
	}
}

// ===== 互动节点 =====

// CreateInteractionNode 创建互动节点。重复 ID 返回 ErrDuplicate。
func (r *MemoryMemoryRepo) CreateInteractionNode(n *model.InteractionNode) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.nodes[n.ID]; exists {
		return ErrDuplicate
	}
	r.nodes[n.ID] = cloneInteractionNode(n)
	return nil
}

// FindInteractionNode 按 ID 查询互动节点。返回拷贝避免外部修改存储。
func (r *MemoryMemoryRepo) FindInteractionNode(id string) (*model.InteractionNode, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n, ok := r.nodes[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneInteractionNode(n), nil
}

// ListInteractionNodesByPair 查询双方互动节点（顺序无关，按 OccurredAt 倒序）。
// 仅返回 visible=true（AC-29.3）。
func (r *MemoryMemoryRepo) ListInteractionNodesByPair(userA, userB string) ([]*model.InteractionNode, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*model.InteractionNode
	for _, n := range r.nodes {
		if !n.Visible {
			continue
		}
		if pairMatch(n.UserAID, n.UserBID, userA, userB) {
			result = append(result, cloneInteractionNode(n))
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].OccurredAt.After(result[j].OccurredAt)
	})
	return result, nil
}

// ListInteractionNodesByUser 查询用户参与的所有互动节点（跨所有 peer，REQ-1103 检索用）。
// 仅返回 visible=true。按 OccurredAt 倒序。
func (r *MemoryMemoryRepo) ListInteractionNodesByUser(userID string) ([]*model.InteractionNode, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*model.InteractionNode
	for _, n := range r.nodes {
		if !n.Visible {
			continue
		}
		if n.InvolvesUser(userID) {
			result = append(result, cloneInteractionNode(n))
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].OccurredAt.After(result[j].OccurredAt)
	})
	return result, nil
}

// FirstInteractionAt 查询双方首个互动节点的时间（含 hidden 节点，用于天数计算）。
// 无记录返回 ErrNotFound。
func (r *MemoryMemoryRepo) FirstInteractionAt(userA, userB string) (time.Time, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var earliest time.Time
	found := false
	for _, n := range r.nodes {
		if !pairMatch(n.UserAID, n.UserBID, userA, userB) {
			continue
		}
		if !found || n.OccurredAt.Before(earliest) {
			earliest = n.OccurredAt
			found = true
		}
	}
	if !found {
		return time.Time{}, ErrNotFound
	}
	return earliest, nil
}

// UpdateInteractionNode 更新互动节点（隐藏用，AC-29.3）。不存在返回 ErrNotFound。
func (r *MemoryMemoryRepo) UpdateInteractionNode(n *model.InteractionNode) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.nodes[n.ID]; !exists {
		return ErrNotFound
	}
	r.nodes[n.ID] = cloneInteractionNode(n)
	return nil
}

// ===== 里程碑 =====

// CreateMilestone 创建里程碑。重复 ID 返回 ErrDuplicate。
func (r *MemoryMemoryRepo) CreateMilestone(m *model.Milestone) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.milestones[m.ID]; exists {
		return ErrDuplicate
	}
	r.milestones[m.ID] = cloneMilestone(m)
	return nil
}

// FindMilestone 按 ID 查询里程碑。返回拷贝避免外部修改存储。
func (r *MemoryMemoryRepo) FindMilestone(id string) (*model.Milestone, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.milestones[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneMilestone(m), nil
}

// FindMilestoneByRelation 按关系对ID+类型查找里程碑（幂等检查用，AC-30.1）。
func (r *MemoryMemoryRepo) FindMilestoneByRelation(relationID, mType string) (*model.Milestone, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, m := range r.milestones {
		if m.RelationID == relationID && m.Type == mType {
			return cloneMilestone(m), nil
		}
	}
	return nil, ErrNotFound
}

// ListMilestonesByRelation 查询关系对的所有里程碑（按 TriggeredAt 倒序）。
func (r *MemoryMemoryRepo) ListMilestonesByRelation(relationID string) ([]*model.Milestone, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*model.Milestone
	for _, m := range r.milestones {
		if m.RelationID == relationID {
			result = append(result, cloneMilestone(m))
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].TriggeredAt.After(result[j].TriggeredAt)
	})
	return result, nil
}

// UpdateMilestone 更新里程碑（分享用，AC-30.3）。不存在返回 ErrNotFound。
func (r *MemoryMemoryRepo) UpdateMilestone(m *model.Milestone) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.milestones[m.ID]; !exists {
		return ErrNotFound
	}
	r.milestones[m.ID] = cloneMilestone(m)
	return nil
}

// ===== 辅助函数 =====

// pairMatch 判断两对 user_id 是否匹配（顺序无关）。
func pairMatch(aID, bID, qA, qB string) bool {
	return (aID == qA && bID == qB) || (aID == qB && bID == qA)
}

// cloneInteractionNode 深拷贝互动节点。
func cloneInteractionNode(n *model.InteractionNode) *model.InteractionNode {
	cp := *n
	return &cp
}

// cloneMilestone 深拷贝里程碑。
func cloneMilestone(m *model.Milestone) *model.Milestone {
	cp := *m
	return &cp
}

// 关键字匹配辅助（关系记忆检索 REQ-1103：MVP 关键词匹配 Summary）。
// 大小写不敏感，空 query 返回 false。
func summaryContainsKeyword(summary, query string) bool {
	if query == "" {
		return false
	}
	return strings.Contains(strings.ToLower(summary), strings.ToLower(query))
}
