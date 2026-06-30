// Package model 定义数据模型（对应 specs/20-design.md 四、数据模型）。
package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// 会话类型（specs/20-design.md 4.1 Conversation.type）
const (
	ConversationTypeDirect         = "direct"          // 真人直聊
	ConversationTypeAvatarIcebreak = "avatar_icebreak" // AI替身破冰
	ConversationTypeAICompanion    = "ai_companion"    // AI队友
)

// 会话状态（specs/20-design.md 4.1 Conversation.status）
const (
	ConversationStatusActive         = "active"
	ConversationStatusTakeoverNeeded = "takeover_needed" // AI替身轮次用完，需真人接管（REQ-0302）
	ConversationStatusClosed         = "closed"
)

// AvatarMaxRounds AI替身最大轮次（REQ-0302：最多3轮后触发真人接管，不可跳过）
const AvatarMaxRounds = 3

// ErrInvalidTransition 非法状态转换（硬规则#44：状态机显式定义，非法转换由确定性引擎拦截）
var ErrInvalidTransition = errors.New("invalid conversation status transition")

// ErrNotAvatarConversation 非 avatar_icebreak 会话不支持 AI替身轮次操作
var ErrNotAvatarConversation = errors.New("avatar round only for avatar_icebreak conversation")

// conversationTransitions 合法状态转换映射（硬规则#44：状态机显式定义合法转换路径）。
// direct: active ↔ closed（不允许直接到 takeover_needed）
// avatar_icebreak: active → takeover_needed → closed
// ai_companion: active ↔ closed
var conversationTransitions = map[string]map[string]map[string]bool{
	ConversationTypeDirect: {
		ConversationStatusActive: {ConversationStatusClosed: true},
		ConversationStatusClosed:  {ConversationStatusActive: true},
	},
	ConversationTypeAvatarIcebreak: {
		ConversationStatusActive:         {ConversationStatusTakeoverNeeded: true},
		ConversationStatusTakeoverNeeded: {ConversationStatusClosed: true},
	},
	ConversationTypeAICompanion: {
		ConversationStatusActive: {ConversationStatusClosed: true},
		ConversationStatusClosed:  {ConversationStatusActive: true},
	},
}

// Conversation 会话实体（对应 specs/20-design.md 4.1 Conversation）
// 多租户隔离：所有查询强制带 user_id 条件（硬规则#12），用户只能访问自己参与的会话
type Conversation struct {
	ID               string           `json:"id"`
	Participants     []string         `json:"participants"`      // 双方 user_id
	Type             string           `json:"type"`               // direct | avatar_icebreak | ai_companion
	AvatarRoundCount int              `json:"avatar_round_count"` // AI替身已用轮次
	Status           string           `json:"status"`             // active | takeover_needed | closed
	LastMessageID    string           `json:"last_message_id"`
	LastMessageAt    time.Time        `json:"last_message_at"`
	UnreadCount      map[string]int   `json:"unread_count"` // 每个用户的未读数（AC-17.2）
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

// NewConversation 创建新会话。participants 为双方 user_id。
// 默认状态 active，未读计数初始化为 0。
func NewConversation(userA, userB, convType string) *Conversation {
	now := time.Now()
	return &Conversation{
		ID:           "c_" + uuid.NewString(),
		Participants: []string{userA, userB},
		Type:         convType,
		Status:       ConversationStatusActive,
		UnreadCount:  map[string]int{userA: 0, userB: 0},
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// IsParticipant 判断用户是否为会话参与者（多租户隔离硬规则#12：查询前必须校验）
func (c *Conversation) IsParticipant(userID string) bool {
	for _, p := range c.Participants {
		if p == userID {
			return true
		}
	}
	return false
}

// GetUnreadCount 获取指定用户的未读数。非参与者返回 0。
func (c *Conversation) GetUnreadCount(userID string) int {
	return c.UnreadCount[userID]
}

// IncrementUnread 增加指定用户的未读计数（除发送者外，对方未读数+1）。
// 仅对参与者生效。
func (c *Conversation) IncrementUnread(userID string) {
	if !c.IsParticipant(userID) {
		return
	}
	c.UnreadCount[userID]++
	c.UpdatedAt = time.Now()
}

// ResetUnread 重置指定用户的未读计数为0（标记已读，AC-17.2）。
func (c *Conversation) ResetUnread(userID string) {
	if !c.IsParticipant(userID) {
		return
	}
	c.UnreadCount[userID] = 0
	c.UpdatedAt = time.Now()
}

// CanTransition 检查状态转换是否合法（硬规则#44）。
func (c *Conversation) CanTransition(newStatus string) bool {
	allowed, ok := conversationTransitions[c.Type]
	if !ok {
		return false
	}
	fromMap, ok := allowed[c.Status]
	if !ok {
		return false
	}
	return fromMap[newStatus]
}

// TransitionTo 状态转换（硬规则#44：AI只能建议状态转换，非法转换由确定性引擎拦截）。
// 非法转换返回 ErrInvalidTransition。
func (c *Conversation) TransitionTo(newStatus string) error {
	if !c.CanTransition(newStatus) {
		return ErrInvalidTransition
	}
	c.Status = newStatus
	c.UpdatedAt = time.Now()
	return nil
}

// IncrementAvatarRound 增加 AI替身已用轮次（REQ-0302）。
// 达到 AvatarMaxRounds 自动转 takeover_needed，不可跳过。
// 仅 avatar_icebreak 类型会话有效，其他类型返回 ErrNotAvatarConversation。
func (c *Conversation) IncrementAvatarRound() error {
	if c.Type != ConversationTypeAvatarIcebreak {
		return ErrNotAvatarConversation
	}
	c.AvatarRoundCount++
	c.UpdatedAt = time.Now()
	// 达到最大轮次自动触发真人接管（REQ-0302：第3轮对话后自动触发接管，不可跳过）
	if c.AvatarRoundCount >= AvatarMaxRounds {
		return c.TransitionTo(ConversationStatusTakeoverNeeded)
	}
	return nil
}

// UpdateLastMessage 更新会话最后消息信息。
func (c *Conversation) UpdateLastMessage(messageID string, at time.Time) {
	c.LastMessageID = messageID
	c.LastMessageAt = at
	c.UpdatedAt = time.Now()
}
