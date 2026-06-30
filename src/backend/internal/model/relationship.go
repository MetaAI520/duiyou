// Package model 定义数据模型（对应 specs/20-design.md 四、数据模型）。
// 关系管家：关系梯度 + 互动提醒 + 提醒设置（REQ-12xx）。
package model

import (
	"time"

	"github.com/google/uuid"
)

// 关系梯度等级（specs/20-design.md 4.2 RelationshipGradient.level）
const (
	LevelStranger    = "stranger"     // 陌生人
	LevelMatched     = "matched"      // 匹配者
	LevelFriend      = "friend"       // 好友
	LevelCloseFriend = "close_friend" // 密友
)

// 互动提醒类型（specs/20-design.md 4.2 InteractionReminder.type）
const (
	ReminderTypeCloseFriend3d = "close_friend_3d" // 密友3天未互动
	ReminderTypeFriend7d     = "friend_7d"        // 好友7天未互动
	ReminderTypeMatched14d   = "matched_14d"     // 匹配者14天未互动
)

// 梯度计算权重（AC-32.1：互动频次30%+对话深度30%+人格契合度25%+互动时长15%）
const (
	WeightInteractionFreq     = 0.30
	WeightConversationDepth   = 0.30
	WeightPersonalityFit      = 0.25
	WeightInteractionDuration = 0.15
)

// 关系梯度分数阈值（AC-32.1）
const (
	ScoreThresholdMatched    = 20.0 // stranger → matched
	ScoreThresholdFriend     = 40.0 // matched → friend
	ScoreThresholdCloseFriend = 75.0 // friend → close_friend
)

// CriticalMargin 临界值裕量（AC-32.4：score处于阈值±2时不升级）
const CriticalMargin = 2.0

// ReminderIdempotencyWindow 提醒幂等窗口（同一关系同类型3天内不重复，AC-33）
const ReminderIdempotencyWindow = 3 * 24 * time.Hour

// levelRank 等级排序（用于状态机比较，硬规则#44）
var levelRank = map[string]int{
	LevelStranger:    0,
	LevelMatched:     1,
	LevelFriend:      2,
	LevelCloseFriend: 3,
}

// upgradeThreshold 每个等级升级到下一级的阈值（硬规则#44）
var upgradeThreshold = map[string]float64{
	LevelStranger:    ScoreThresholdMatched,
	LevelMatched:     ScoreThresholdFriend,
	LevelFriend:      ScoreThresholdCloseFriend,
	LevelCloseFriend: 200, // 无更高等级
}

// reminderThresholdDays 各等级未互动提醒阈值天数（AC-33.1）
var reminderThresholdDays = map[string]int{
	LevelCloseFriend: 3,
	LevelFriend:      7,
	LevelMatched:     14,
	LevelStranger:    0, // stranger 无提醒
}

// reminderTypeForLevel 各等级对应的提醒类型
var reminderTypeForLevel = map[string]string{
	LevelCloseFriend: ReminderTypeCloseFriend3d,
	LevelFriend:      ReminderTypeFriend7d,
	LevelMatched:     ReminderTypeMatched14d,
}

// GradientDimensions 关系梯度四维度（每个 0-100）
type GradientDimensions struct {
	InteractionFreq     float64 `json:"interaction_freq"`      // 30% 互动频次
	ConversationDepth   float64 `json:"conversation_depth"`    // 30% 对话深度
	PersonalityFit      float64 `json:"personality_fit"`        // 25% 人格契合度（AI轨填充，默认0）
	InteractionDuration float64 `json:"interaction_duration"`  // 15% 互动时长
}

// RelationshipGradient 关系梯度（specs/20-design.md 4.2）
// 多租户隔离：查询强制校验 user_id（硬规则#12）
type RelationshipGradient struct {
	ID             string             `json:"id"`
	UserAID        string             `json:"user_a_id"`
	UserBID        string             `json:"user_b_id"`
	Level          string             `json:"level"`
	Score          float64            `json:"score"`
	Dimensions     GradientDimensions `json:"dimensions"`
	ManualOverride bool               `json:"manual_override"`
	UpdatedAt      time.Time          `json:"updated_at"`
	CreatedAt      time.Time          `json:"created_at"`
}

// NewRelationshipGradient 创建新关系梯度，初始等级 stranger，分数 0。
func NewRelationshipGradient(userA, userB string) *RelationshipGradient {
	now := time.Now()
	return &RelationshipGradient{
		ID:        "rg_" + uuid.NewString(),
		UserAID:   userA,
		UserBID:   userB,
		Level:     LevelStranger,
		Score:     0,
		UpdatedAt: now,
		CreatedAt: now,
	}
}

// NewRelationshipGradientMatched 创建新匹配关系梯度，初始等级 matched（REQ-1201 AI行为规格-边界）。
func NewRelationshipGradientMatched(userA, userB string) *RelationshipGradient {
	now := time.Now()
	return &RelationshipGradient{
		ID:        "rg_" + uuid.NewString(),
		UserAID:   userA,
		UserBID:   userB,
		Level:     LevelMatched,
		Score:     ScoreThresholdMatched,
		UpdatedAt: now,
		CreatedAt: now,
	}
}

// IsUserInRelationship 判断用户是否属于该关系（多租户隔离硬规则#12）。
func (g *RelationshipGradient) IsUserInRelationship(userID string) bool {
	return g.UserAID == userID || g.UserBID == userID
}

// CalculateScore 计算梯度分数（AC-32.1）。
// Score = InteractionFreq*0.3 + ConversationDepth*0.3 + PersonalityFit*0.25 + InteractionDuration*0.15
func CalculateScore(dims GradientDimensions) float64 {
	return dims.InteractionFreq*WeightInteractionFreq +
		dims.ConversationDepth*WeightConversationDepth +
		dims.PersonalityFit*WeightPersonalityFit +
		dims.InteractionDuration*WeightInteractionDuration
}

// LevelFromScore 根据分数推算等级（纯函数，不含状态机逻辑）。
// score<20=stranger, 20-40=matched, 40-75=friend, >=75=close_friend
func LevelFromScore(score float64) string {
	switch {
	case score >= ScoreThresholdCloseFriend:
		return LevelCloseFriend
	case score >= ScoreThresholdFriend:
		return LevelFriend
	case score >= ScoreThresholdMatched:
		return LevelMatched
	default:
		return LevelStranger
	}
}

// ApplyAutoGradient 应用自动计算的分数和维度（状态机硬规则#44）。
// manual_override=false 时：只升级不降级，临界值不升级（AC-32.4）。
// manual_override=true 时：锁定 level 不变（仅更新 score/dimensions）。
func (g *RelationshipGradient) ApplyAutoGradient(score float64, dims GradientDimensions) {
	g.Score = score
	g.Dimensions = dims
	if !g.ManualOverride {
		desired := LevelFromScore(score)
		// 仅允许升级（关系不倒退）
		if levelRank[desired] > levelRank[g.Level] {
			threshold := upgradeThreshold[g.Level]
			// AC-32.4: score处于阈值±2时不升级（临界值裕量）
			if score > threshold+CriticalMargin {
				g.Level = desired
			}
		}
	}
	g.UpdatedAt = time.Now()
}

// ApplyManualGradient 应用手动调整（manual_override=true，允许任意调整）。
func (g *RelationshipGradient) ApplyManualGradient(level string, score float64, dims GradientDimensions) {
	g.Level = level
	g.Score = score
	g.Dimensions = dims
	g.ManualOverride = true
	g.UpdatedAt = time.Now()
}

// ReminderTypeForLevel 根据等级返回提醒类型（stranger 返回空，无提醒）。
func ReminderTypeForLevel(level string) string {
	return reminderTypeForLevel[level]
}

// ReminderThresholdDays 根据等级返回未互动提醒阈值天数（stranger 返回0）。
func ReminderThresholdDays(level string) int {
	return reminderThresholdDays[level]
}

// InteractionReminder 互动提醒（specs/20-design.md 4.2）
type InteractionReminder struct {
	ID         string    `json:"id"`
	RelationID string    `json:"relation_id"`
	Type       string    `json:"type"`
	Content    string    `json:"content"`
	SentAt     time.Time `json:"sent_at"`
	Clicked    bool      `json:"clicked"`
	CreatedAt  time.Time `json:"created_at"`
}

// NewInteractionReminder 创建互动提醒。
func NewInteractionReminder(relationID, reminderType, content string) *InteractionReminder {
	now := time.Now()
	return &InteractionReminder{
		ID:         "ir_" + uuid.NewString(),
		RelationID: relationID,
		Type:       reminderType,
		Content:    content,
		SentAt:     now,
		CreatedAt:  now,
	}
}

// MarkClicked 标记提醒已点击。
func (r *InteractionReminder) MarkClicked() {
	r.Clicked = true
}

// ReminderSettings 互动提醒偏好（每用户独立）
type ReminderSettings struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	Enabled         bool      `json:"enabled"`            // 总开关
	CloseFriend3dOn bool      `json:"close_friend_3d_on"` // 密友3天提醒
	Friend7dOn      bool      `json:"friend_7d_on"`       // 好友7天提醒
	Matched14dOn    bool      `json:"matched_14d_on"`     // 匹配者14天提醒
	UpdatedAt       time.Time `json:"updated_at"`
}

// NewReminderSettings 创建默认提醒设置（全部开启）。
func NewReminderSettings(userID string) *ReminderSettings {
	now := time.Now()
	return &ReminderSettings{
		ID:              "rs_" + uuid.NewString(),
		UserID:          userID,
		Enabled:         true,
		CloseFriend3dOn: true,
		Friend7dOn:      true,
		Matched14dOn:    true,
		UpdatedAt:       now,
	}
}

// IsTypeEnabled 检查指定提醒类型是否启用。
func (s *ReminderSettings) IsTypeEnabled(reminderType string) bool {
	if !s.Enabled {
		return false
	}
	switch reminderType {
	case ReminderTypeCloseFriend3d:
		return s.CloseFriend3dOn
	case ReminderTypeFriend7d:
		return s.Friend7dOn
	case ReminderTypeMatched14d:
		return s.Matched14dOn
	default:
		return false
	}
}

// InteractionStats 互动统计数据（梯度计算输入，由调用方填充）
type InteractionStats struct {
	MessageCount30Days        int     // 近30天消息数
	AvgRoundsPerConversation float64 // 平均对话轮次
	DaysSinceFirstInteraction int     // 首次互动至今天数
	DaysSinceLastInteraction  int     // 最后互动至今天数（提醒调度用）
}
