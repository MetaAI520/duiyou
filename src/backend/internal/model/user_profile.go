// Package model 定义数据模型（对应 specs/20-design.md 四、数据模型）。
package model

import (
	"time"

	"github.com/google/uuid"
)

// 画像可见性枚举（specs/20-design.md 4.2 UserProfile.portrait_visibility）
// 影响 GET /profile/:uid 他人主页可见字段（REQ-1001/1002 多租户隔离硬规则#12）。
const (
	PortraitVisibilityPublic      = "public"       // 他人可见：灵魂画像+兴趣标签+性格标签+签名
	PortraitVisibilityFriendsOnly = "friends_only" // 他人可见：兴趣标签+签名（隐藏灵魂画像+性格标签）
	PortraitVisibilityPrivate     = "private"      // 他人仅可见：昵称+头像（隐藏所有画像信息）
)

// 分享卡片类型枚举（specs/20-design.md 4.2 ShareCard.type）
const (
	ShareCardTypeSoulPortrait    = "soul_portrait"    // 灵魂画像分享
	ShareCardTypeHighlightReview = "highlight_review" // 高光回顾分享
	ShareCardTypeHandshake       = "handshake"        // AI握手结果分享
)

// UserProfile 用户主页画像实体（对应 specs/20-design.md 4.2 UserProfile）。
// 多租户隔离：所有查询强制带 user_id 维度（硬规则#12），他人访问受 PortraitVisibility 约束。
// SoulPortrait 字段由 AI 轨填充（P4 先验AI后做界面），本任务 T11.3 留空字段。
type UserProfile struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	SoulPortrait       string    `json:"soul_portrait"`        // AI生成的灵魂画像摘要（AI轨填充，本任务留空）
	InterestTags       []string  `json:"interest_tags"`        // 兴趣标签
	PersonalityTags    []string  `json:"personality_tags"`     // 性格标签
	Bio                string    `json:"bio"`                   // 个性签名
	PortraitVisibility string    `json:"portrait_visibility"`  // public | friends_only | private
	ShareCardURL       string    `json:"share_card_url"`        // 分享卡片图片URL
	UpdatedAt          time.Time `json:"updated_at"`
}

// NewUserProfile 创建默认画像。可见性默认 friends_only（保守默认，平衡展示与隐私）。
// ID 前缀 up_ 区分实体类型。tags 初始化为空切片避免 JSON null。
func NewUserProfile(userID string) *UserProfile {
	return &UserProfile{
		ID:                 "up_" + uuid.NewString(),
		UserID:             userID,
		InterestTags:       []string{},
		PersonalityTags:    []string{},
		PortraitVisibility: PortraitVisibilityFriendsOnly,
		UpdatedAt:          time.Now(),
	}
}

// IsValidPortraitVisibility 校验可见性枚举值是否合法（硬规则#44：状态机显式定义合法值）。
func IsValidPortraitVisibility(v string) bool {
	return v == PortraitVisibilityPublic ||
		v == PortraitVisibilityFriendsOnly ||
		v == PortraitVisibilityPrivate
}

// VisibleFieldsFor 按可见性规则返回画像字段（specs REQ-1001/1002 多租户隔离）。
// viewerID == UserID 时返回完整字段（自己的主页）；
// 否则按 PortraitVisibility 过滤：
//   - public: 灵魂画像+兴趣标签+性格标签+签名
//   - friends_only: 兴趣标签+签名（隐藏灵魂画像+性格标签）
//   - private: 全部隐藏
//
// 返回的切片为 nil 时表示该字段对查看者不可见。
func (p *UserProfile) VisibleFieldsFor(viewerID string) (soulPortrait string, interestTags, personalityTags []string, bio string) {
	if viewerID == p.UserID {
		return p.SoulPortrait, p.InterestTags, p.PersonalityTags, p.Bio
	}
	switch p.PortraitVisibility {
	case PortraitVisibilityPublic:
		return p.SoulPortrait, p.InterestTags, p.PersonalityTags, p.Bio
	case PortraitVisibilityFriendsOnly:
		return "", p.InterestTags, nil, p.Bio
	case PortraitVisibilityPrivate:
		return "", nil, nil, ""
	}
	// 未知可见性（不应出现）保守返回空
	return "", nil, nil, ""
}

// ShareCard 分享卡片实体（对应 specs/20-design.md 4.2 ShareCard）。
// 用于追踪分享转化（点击数/转化数），tracking_code 唯一。
type ShareCard struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	Type            string    `json:"type"` // soul_portrait | highlight_review | handshake
	ImageURL        string    `json:"image_url"`
	TrackingCode    string    `json:"tracking_code"`    // 唯一追踪码
	ClickCount      int       `json:"click_count"`
	ConversionCount int       `json:"conversion_count"`
	CreatedAt       time.Time `json:"created_at"`
}

// NewShareCard 创建分享卡片。trackingCode 由调用方注入（service 层保证唯一+幂等）。
// ID 前缀 sc_ 区分实体类型。
func NewShareCard(userID, cardType, imageURL, trackingCode string) *ShareCard {
	return &ShareCard{
		ID:           "sc_" + uuid.NewString(),
		UserID:       userID,
		Type:         cardType,
		ImageURL:     imageURL,
		TrackingCode: trackingCode,
		CreatedAt:    time.Now(),
	}
}
