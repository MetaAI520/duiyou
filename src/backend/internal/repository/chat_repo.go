package repository

import (
	"sort"
	"sync"

	"duiyou/backend/internal/model"
)

// ChatRepository 聊天仓储接口（多租户隔离硬规则#12：查询均带 user_id 维度）。
// MVP 内存实现，生产环境替换为 PostgreSQL 实现（保持接口不变）。
type ChatRepository interface {
	// ===== 会话 =====
	// CreateConversation 创建会话。已存在返回 ErrDuplicate。
	CreateConversation(c *model.Conversation) error
	// FindConversation 按 ID 查询会话。不存在返回 ErrNotFound。
	FindConversation(id string) (*model.Conversation, error)
	// FindConversationByParticipants 按双方 user_id + 类型查找会话（顺序无关）。
	// 不存在返回 ErrNotFound（用于 GetOrCreateConversation）。
	FindConversationByParticipants(userA, userB, convType string) (*model.Conversation, error)
	// ListConversationsByUser 查询用户参与的所有会话（按最后消息时间倒序）。
	ListConversationsByUser(userID string) ([]*model.Conversation, error)
	// UpdateConversation 更新会话。不存在返回 ErrNotFound。
	UpdateConversation(c *model.Conversation) error

	// ===== 消息 =====
	// CreateMessage 创建消息。
	CreateMessage(m *model.Message) error
	// FindMessage 按 ID 查询消息。不存在返回 ErrNotFound。
	FindMessage(id string) (*model.Message, error)
	// UpdateMessage 更新消息（撤回/标记已读用）。不存在返回 ErrNotFound。
	UpdateMessage(m *model.Message) error
	// ListMessagesByConversation 分页查询会话消息（按创建时间倒序，最新在前）。
	ListMessagesByConversation(convID string, limit, offset int) ([]*model.Message, error)
}

// MemoryChatRepo 内存聊天仓储实现，线程安全。MVP 阶段使用。
type MemoryChatRepo struct {
	mu            sync.RWMutex
	conversations map[string]*model.Conversation
	messages      map[string]*model.Message
	// convID → 消息列表（按 CreatedAt 升序存储，查询时倒序返回）
	messagesByConv map[string][]*model.Message
}

// NewMemoryChatRepo 创建内存聊天仓储。
func NewMemoryChatRepo() *MemoryChatRepo {
	return &MemoryChatRepo{
		conversations: map[string]*model.Conversation{},
		messages:      map[string]*model.Message{},
		messagesByConv: map[string][]*model.Message{},
	}
}

// ===== 会话 =====

// CreateConversation 创建会话。重复 ID 返回 ErrDuplicate。
func (r *MemoryChatRepo) CreateConversation(c *model.Conversation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.conversations[c.ID]; exists {
		return ErrDuplicate
	}
	stored := cloneConversation(c)
	r.conversations[c.ID] = stored
	return nil
}

// FindConversation 按 ID 查询会话。返回拷贝避免外部修改存储。
func (r *MemoryChatRepo) FindConversation(id string) (*model.Conversation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.conversations[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneConversation(c), nil
}

// FindConversationByParticipants 按双方 user_id + 类型查找会话（顺序无关）。
func (r *MemoryChatRepo) FindConversationByParticipants(userA, userB, convType string) (*model.Conversation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.conversations {
		if c.Type != convType {
			continue
		}
		if participantsMatch(c.Participants, userA, userB) {
			return cloneConversation(c), nil
		}
	}
	return nil, ErrNotFound
}

// ListConversationsByUser 查询用户参与的所有会话（按最后消息时间倒序）。
func (r *MemoryChatRepo) ListConversationsByUser(userID string) ([]*model.Conversation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*model.Conversation
	for _, c := range r.conversations {
		if c.IsParticipant(userID) {
			result = append(result, cloneConversation(c))
		}
	}
	// 按最后消息时间倒序（无消息的排后面）
	sort.Slice(result, func(i, j int) bool {
		return result[i].LastMessageAt.After(result[j].LastMessageAt)
	})
	return result, nil
}

// UpdateConversation 更新会话。不存在返回 ErrNotFound。
func (r *MemoryChatRepo) UpdateConversation(c *model.Conversation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.conversations[c.ID]; !exists {
		return ErrNotFound
	}
	r.conversations[c.ID] = cloneConversation(c)
	return nil
}

// ===== 消息 =====

// CreateMessage 创建消息。
func (r *MemoryChatRepo) CreateMessage(m *model.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.messages[m.ID]; exists {
		return ErrDuplicate
	}
	stored := cloneMessage(m)
	r.messages[m.ID] = stored
	r.messagesByConv[m.ConversationID] = append(r.messagesByConv[m.ConversationID], stored)
	return nil
}

// FindMessage 按 ID 查询消息。返回拷贝避免外部修改存储。
func (r *MemoryChatRepo) FindMessage(id string) (*model.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.messages[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneMessage(m), nil
}

// UpdateMessage 更新消息（撤回/标记已读）。不存在返回 ErrNotFound。
func (r *MemoryChatRepo) UpdateMessage(m *model.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.messages[m.ID]; !exists {
		return ErrNotFound
	}
	stored := cloneMessage(m)
	r.messages[m.ID] = stored
	// 同步更新 messagesByConv 中的引用
	for i, msg := range r.messagesByConv[m.ConversationID] {
		if msg.ID == m.ID {
			r.messagesByConv[m.ConversationID][i] = stored
			break
		}
	}
	return nil
}

// ListMessagesByConversation 分页查询会话消息（按创建时间倒序，最新在前）。
// limit<=0 表示默认上限 50。
func (r *MemoryChatRepo) ListMessagesByConversation(convID string, limit, offset int) ([]*model.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	msgs := r.messagesByConv[convID]
	// 拷贝并倒序（最新在前）
	total := len(msgs)
	reversed := make([]*model.Message, 0, total)
	for i := total - 1; i >= 0; i-- {
		reversed = append(reversed, cloneMessage(msgs[i]))
	}
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	if offset >= len(reversed) {
		return []*model.Message{}, nil
	}
	end := offset + limit
	if end > len(reversed) {
		end = len(reversed)
	}
	return reversed[offset:end], nil
}

// ===== 辅助函数 =====

// participantsMatch 判断参与者列表是否包含两个用户（顺序无关）。
func participantsMatch(participants []string, userA, userB string) bool {
	if len(participants) != 2 {
		return false
	}
	hasA, hasB := false, false
	for _, p := range participants {
		if p == userA {
			hasA = true
		}
		if p == userB {
			hasB = true
		}
	}
	return hasA && hasB
}

// cloneConversation 深拷贝会话（Participants slice + UnreadCount map 需深拷贝）。
func cloneConversation(c *model.Conversation) *model.Conversation {
	cp := *c
	if c.Participants != nil {
		cp.Participants = make([]string, len(c.Participants))
		copy(cp.Participants, c.Participants)
	}
	if c.UnreadCount != nil {
		cp.UnreadCount = make(map[string]int, len(c.UnreadCount))
		for k, v := range c.UnreadCount {
			cp.UnreadCount[k] = v
		}
	}
	return &cp
}

// cloneMessage 深拷贝消息（ReadBy slice + RecalledAt 指针需深拷贝）。
func cloneMessage(m *model.Message) *model.Message {
	cp := *m
	if m.ReadBy != nil {
		cp.ReadBy = make([]string, len(m.ReadBy))
		copy(cp.ReadBy, m.ReadBy)
	}
	if m.RecalledAt != nil {
		t := *m.RecalledAt
		cp.RecalledAt = &t
	}
	return &cp
}
