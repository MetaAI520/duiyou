// Package model 定义数据模型（对应 specs/20-design.md 四、数据模型）。
package model

import (
	"time"

	"github.com/google/uuid"
)

// 消息发送者类型（specs/20-design.md 4.1 Message.sender_type）
const (
	SenderTypeHuman     = "human"
	SenderTypeAvatar    = "ai_avatar"
	SenderTypeCompanion = "ai_companion"
)

// 消息内容类型（specs/20-design.md 4.1 Message.content_type）
const (
	ContentTypeText   = "text"
	ContentTypeImage  = "image"
	ContentTypeVoice  = "voice"
	ContentTypeSystem = "system"
)

// Message 消息实体（对应 specs/20-design.md 4.1 Message）
type Message struct {
	ID             string     `json:"id"`
	ConversationID string     `json:"conversation_id"`
	SenderType     string     `json:"sender_type"`     // human | ai_avatar | ai_companion
	SenderID       string     `json:"sender_id"`       // 发送者 user_id
	Content        string     `json:"content"`        // 消息内容
	ContentType    string     `json:"content_type"`    // text | image | voice | system
	AIFlavorScore  float64    `json:"ai_flavor_score,omitempty"` // AI味检测评分，仅 ai_avatar 类型（REQ-0301）
	CreatedAt      time.Time  `json:"created_at"`
	Recalled       bool       `json:"recalled"`       // 是否已撤回
	RecalledAt     *time.Time `json:"recalled_at,omitempty"` // 撤回时间
	ReadBy         []string   `json:"read_by"`        // 已读用户 user_id 列表（AC-17.2）
}

// NewMessage 创建新消息。默认未撤回，ReadBy 为空切片。
func NewMessage(convID, senderID, senderType, content, contentType string) *Message {
	return &Message{
		ID:             "m_" + uuid.NewString(),
		ConversationID: convID,
		SenderType:     senderType,
		SenderID:       senderID,
		Content:        content,
		ContentType:    contentType,
		CreatedAt:      time.Now(),
		ReadBy:         []string{},
	}
}

// MarkReadBy 标记消息已被某用户读取（幂等，重复标记无副作用）。
func (m *Message) MarkReadBy(userID string) {
	for _, u := range m.ReadBy {
		if u == userID {
			return // 已标记，幂等返回
		}
	}
	m.ReadBy = append(m.ReadBy, userID)
}

// IsReadBy 消息是否已被某用户读取。
func (m *Message) IsReadBy(userID string) bool {
	for _, u := range m.ReadBy {
		if u == userID {
			return true
		}
	}
	return false
}

// Recall 撤回消息（仅标记状态，时间限制由 service 层校验——AC-17.3：2分钟内可撤回）。
func (m *Message) Recall() {
	m.Recalled = true
	now := time.Now()
	m.RecalledAt = &now
}

// IsRecalled 消息是否已撤回。
func (m *Message) IsRecalled() bool {
	return m.Recalled
}

// IsSentBy 消息是否由指定用户发送（撤回权限校验用：仅发送者本人可撤回）。
func (m *Message) IsSentBy(userID string) bool {
	return m.SenderID == userID
}
