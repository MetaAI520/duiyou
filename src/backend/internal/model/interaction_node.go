// Package model 定义数据模型（对应 specs/20-design.md 4.2 新增实体）。
// 记忆回廊：InteractionNode 互动节点 + Milestone 里程碑。
// 状态机显式定义合法值（硬规则#44），AI轨后续填充 Summary/ReviewText。
package model

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// 互动节点类型枚举（specs/20-design.md 4.2 InteractionNode.type）
// 硬规则#44：状态机显式定义合法值，非法值由确定性引擎拦截。
const (
	InteractionTypeFirstChat           = "first_chat"           // 首次对话
	InteractionTypeRelationshipUpgrade = "relationship_upgrade" // 关系升级
	InteractionTypeCommonTopic         = "common_topic"          // 共同话题
	InteractionTypeHighlight           = "highlight"             // 高光时刻
)

// 里程碑类型枚举（specs/20-design.md 4.2 Milestone.type，AC-30.1）
const (
	MilestoneTypeRounds50  = "rounds_50"
	MilestoneTypeRounds100 = "rounds_100"
	MilestoneTypeRounds500 = "rounds_500"
	MilestoneTypeDays7     = "days_7"
	MilestoneTypeDays30    = "days_30"
	MilestoneTypeDays100   = "days_100"
)

// 里程碑阈值（AC-30.1：50/100/500轮，7/30/100天）
const (
	MilestoneRoundThreshold50  = 50
	MilestoneRoundThreshold100 = 100
	MilestoneRoundThreshold500 = 500
	MilestoneDayThreshold7     = 7
	MilestoneDayThreshold30    = 30
	MilestoneDayThreshold100   = 100
)

// 里程碑分类（硬规则#44：用于区分轮次/天数触发逻辑）
const (
	MilestoneCategoryRounds = "rounds"
	MilestoneCategoryDays   = "days"
)

// ErrInvalidInteractionType 非法互动节点类型（硬规则#44）
var ErrInvalidInteractionType = errors.New("invalid interaction node type")

// ErrInvalidMilestoneType 非法里程碑类型（硬规则#44）
var ErrInvalidMilestoneType = errors.New("invalid milestone type")

// validInteractionTypes 合法互动节点类型集合（硬规则#44：显式定义合法值）
var validInteractionTypes = map[string]bool{
	InteractionTypeFirstChat:           true,
	InteractionTypeRelationshipUpgrade: true,
	InteractionTypeCommonTopic:         true,
	InteractionTypeHighlight:          true,
}

// validMilestoneTypes 合法里程碑类型集合（硬规则#44）
var validMilestoneTypes = map[string]bool{
	MilestoneTypeRounds50:  true,
	MilestoneTypeRounds100: true,
	MilestoneTypeRounds500: true,
	MilestoneTypeDays7:     true,
	MilestoneTypeDays30:    true,
	MilestoneTypeDays100:   true,
}

// InteractionNode 互动节点实体（对应 specs/20-design.md 4.2 InteractionNode）。
// 多租户隔离：仅 UserAID/UserBID 双方可见（AC-29.4，硬规则#12）。
// Summary 字段由 AI 轨填充（P4 先验AI后做界面），本任务用模板字符串。
type InteractionNode struct {
	ID         string    `json:"id"`
	UserAID    string    `json:"user_a_id"`
	UserBID    string    `json:"user_b_id"`
	Type       string    `json:"type"`        // first_chat | relationship_upgrade | common_topic | highlight
	Summary    string    `json:"summary"`     // AI生成摘要（AI轨填充，本任务模板）
	RoundCount int       `json:"round_count"` // 累计对话轮次
	OccurredAt time.Time `json:"occurred_at"`
	Visible    bool      `json:"visible"` // 用户可删除/隐藏（AC-29.3）
	CreatedAt  time.Time `json:"created_at"`
}

// NewInteractionNode 创建互动节点。类型合法性校验，默认 visible=true。
// Summary 用模板填充（AI轨后续覆盖）。ID 前缀 in_ 区分实体类型。
func NewInteractionNode(userA, userB, nodeType string, roundCount int, occurredAt time.Time) (*InteractionNode, error) {
	if !IsValidInteractionType(nodeType) {
		return nil, ErrInvalidInteractionType
	}
	if occurredAt.IsZero() {
		occurredAt = time.Now()
	}
	return &InteractionNode{
		ID:         "in_" + uuid.NewString(),
		UserAID:    userA,
		UserBID:    userB,
		Type:       nodeType,
		Summary:    templateSummary(nodeType),
		RoundCount: roundCount,
		OccurredAt: occurredAt,
		Visible:    true,
		CreatedAt:  time.Now(),
	}, nil
}

// IsValidInteractionType 校验互动节点类型是否合法（硬规则#44）。
func IsValidInteractionType(t string) bool {
	return validInteractionTypes[t]
}

// IsValidMilestoneType 校验里程碑类型是否合法（硬规则#44）。
func IsValidMilestoneType(t string) bool {
	return validMilestoneTypes[t]
}

// InvolvesUser 判断用户是否为该互动节点的参与方（多租户隔离硬规则#12）。
// 顺序无关：UserA/UserB 任一匹配即返回 true。
func (n *InteractionNode) InvolvesUser(userID string) bool {
	return n.UserAID == userID || n.UserBID == userID
}

// IsVisibleTo 节点对指定用户是否可见（隐藏节点不返回，AC-29.3）。
func (n *InteractionNode) IsVisibleTo(userID string) bool {
	return n.Visible && n.InvolvesUser(userID)
}

// Hide 隐藏节点（AC-29.3：用户可删除/隐藏任意节点）。
func (n *InteractionNode) Hide() {
	n.Visible = false
}

// templateSummary 按类型生成模板摘要（AI轨后续填充，本任务80/20确定性托底 P6）。
func templateSummary(nodeType string) string {
	switch nodeType {
	case InteractionTypeFirstChat:
		return "首次对话"
	case InteractionTypeRelationshipUpgrade:
		return "关系升级"
	case InteractionTypeCommonTopic:
		return "发现共同话题"
	case InteractionTypeHighlight:
		return "高光时刻"
	default:
		return "互动记录"
	}
}

// Milestone 里程碑实体（对应 specs/20-design.md 4.2 Milestone）。
// ReviewText 由 AI 轨填充（P4），本任务用模板字符串。
// 幂等：同一 RelationID + Type 只触发一次（AC-30.1）。
type Milestone struct {
	ID            string    `json:"id"`
	RelationID    string    `json:"relation_id"` // 关系对ID（canonical）
	Type          string    `json:"type"`        // rounds_50 | rounds_100 | rounds_500 | days_7 | days_30 | days_100
	ReviewText    string    `json:"review_text"` // AI生成回顾（AI轨填充，本任务模板）
	ReviewCardURL string    `json:"review_card_url"`
	TriggeredAt   time.Time `json:"triggered_at"`
	Shared        bool      `json:"shared"`
	CreatedAt     time.Time `json:"created_at"`
}

// NewMilestone 创建里程碑。类型合法性校验。
// ReviewText 用模板填充（AI轨后续覆盖）。ID 前缀 ms_ 区分实体类型。
func NewMilestone(relationID, mType string, triggeredAt time.Time, roundCount, daysKnown int) (*Milestone, error) {
	if !IsValidMilestoneType(mType) {
		return nil, ErrInvalidMilestoneType
	}
	if triggeredAt.IsZero() {
		triggeredAt = time.Now()
	}
	return &Milestone{
		ID:          "ms_" + uuid.NewString(),
		RelationID:  relationID,
		Type:        mType,
		ReviewText:  templateReviewText(mType, roundCount, daysKnown),
		TriggeredAt: triggeredAt,
		CreatedAt:   time.Now(),
	}, nil
}

// MarkShared 标记里程碑已分享（AC-30.3：回顾卡片支持分享）。幂等：重复标记无副作用。
func (m *Milestone) MarkShared() {
	m.Shared = true
}

// MilestoneCategory 返回里程碑分类（rounds/days）。未知类型返回空串。
func MilestoneCategory(mType string) string {
	switch mType {
	case MilestoneTypeRounds50, MilestoneTypeRounds100, MilestoneTypeRounds500:
		return MilestoneCategoryRounds
	case MilestoneTypeDays7, MilestoneTypeDays30, MilestoneTypeDays100:
		return MilestoneCategoryDays
	}
	return ""
}

// MilestoneThreshold 返回里程碑阈值。未知类型返回 0。
func MilestoneThreshold(mType string) int {
	switch mType {
	case MilestoneTypeRounds50:
		return MilestoneRoundThreshold50
	case MilestoneTypeRounds100:
		return MilestoneRoundThreshold100
	case MilestoneTypeRounds500:
		return MilestoneRoundThreshold500
	case MilestoneTypeDays7:
		return MilestoneDayThreshold7
	case MilestoneTypeDays30:
		return MilestoneDayThreshold30
	case MilestoneTypeDays100:
		return MilestoneDayThreshold100
	}
	return 0
}

// AllMilestoneTypes 返回全部里程碑类型（按定义顺序，便于遍历触发检查）。
func AllMilestoneTypes() []string {
	return []string{
		MilestoneTypeRounds50,
		MilestoneTypeRounds100,
		MilestoneTypeRounds500,
		MilestoneTypeDays7,
		MilestoneTypeDays30,
		MilestoneTypeDays100,
	}
}

// templateReviewText 按类型+上下文生成模板回顾文本（AI轨后续填充）。
// rounds 类型使用 roundCount，days 类型使用 daysKnown（AC-30.1）。
func templateReviewText(mType string, roundCount, daysKnown int) string {
	switch MilestoneCategory(mType) {
	case MilestoneCategoryRounds:
		return fmt.Sprintf("你们已经聊了%d轮，关系越来越近了", roundCount)
	case MilestoneCategoryDays:
		return fmt.Sprintf("你们已相识%d天，时光见证了这段友谊", daysKnown)
	}
	return "里程碑达成"
}

// RelationID 计算关系对ID（canonical：小ID在前大ID在后，双向唯一）。
// 用于 Milestone.RelationID 与幂等检查（AC-30.1：同一里程碑只触发一次）。
func RelationID(userA, userB string) string {
	if userA <= userB {
		return userA + ":" + userB
	}
	return userB + ":" + userA
}
