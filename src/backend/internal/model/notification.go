// Package model 定义数据模型（对应 specs/20-design.md 四、数据模型）。
// 通知系统实体（Notification/NotificationPreference/PushToken）对应 specs/20-design.md 4.2。
// 多租户隔离：所有查询强制带 user_id 维度（硬规则#12）。
package model

import (
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// 通知类型枚举（specs/20-design.md 4.2 Notification.type）
const (
	NotificationTypeMessage     = "message"     // 新消息
	NotificationTypeMatch       = "match"        // 新匹配
	NotificationTypeInteraction = "interaction" // 互动（点赞/评论/关系升级）
	NotificationTypeSystem      = "system"      // 系统通知
)

// 推送平台枚举（specs/20-design.md 4.2 PushToken.platform）
const (
	PushPlatformIOS     = "ios"
	PushPlatformAndroid = "android"
)

// 默认免打扰时段（AC-35.3：22:00-08:00）
const (
	DefaultDNDStart = "22:00"
	DefaultDNDEnd   = "08:00"
)

// NotificationExpiryDays 通知保留天数（AC-36.4：30天后过期）
const NotificationExpiryDays = 30

// Notification 通知实体（对应 specs/20-design.md 4.2 Notification）。
// 过期判定（AC-36.4）：查询时过滤 ExpiresAt < now 的记录。
type Notification struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`     // FK，多租户隔离维度（硬规则#12）
	Type      string    `json:"type"`        // message | match | interaction | system
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	IsRead    bool      `json:"is_read"`
	RelatedID string    `json:"related_id"` // 关联实体ID（如消息ID/动态ID）
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"` // 30天后过期（AC-36.4）
}

// NewNotification 创建通知。now 由调用方注入（便于测试），过期时间 = now + 30天。
// ID 前缀 n_ 区分实体类型。
func NewNotification(userID, typ, title, body, relatedID string, now time.Time) *Notification {
	return &Notification{
		ID:        "n_" + uuid.NewString(),
		UserID:    userID,
		Type:      typ,
		Title:     title,
		Body:      body,
		IsRead:    false,
		RelatedID: relatedID,
		CreatedAt: now,
		ExpiresAt: now.Add(NotificationExpiryDays * 24 * time.Hour),
	}
}

// IsExpired 是否已过期（AC-36.4）。now.After(ExpiresAt) 即过期。
func (n *Notification) IsExpired(now time.Time) bool {
	return now.After(n.ExpiresAt)
}

// IsValidNotificationType 校验通知类型是否合法枚举值（硬规则#44：状态机显式定义合法值）。
func IsValidNotificationType(t string) bool {
	switch t {
	case NotificationTypeMessage, NotificationTypeMatch,
		NotificationTypeInteraction, NotificationTypeSystem:
		return true
	}
	return false
}

// NotificationPreference 通知偏好实体（对应 specs/20-design.md 4.2 NotificationPreference）。
// 按类型开关（AC-35.2）+ 免打扰时段（AC-35.3）。
type NotificationPreference struct {
	ID                string `json:"id"`
	UserID            string `json:"user_id"`
	MessageNotify     bool   `json:"message_notify"`
	MatchNotify       bool   `json:"match_notify"`
	InteractionNotify bool   `json:"interaction_notify"`
	SystemNotify      bool   `json:"system_notify"`
	DoNotDisturbStart string `json:"do_not_disturb_start"` // "HH:MM" 默认 22:00
	DoNotDisturbEnd   string `json:"do_not_disturb_end"`   // "HH:MM" 默认 08:00
}

// NewNotificationPreference 创建默认偏好。所有类型开启，免打扰 22:00-08:00。
// ID 前缀 np_ 区分实体类型。
func NewNotificationPreference(userID string) *NotificationPreference {
	return &NotificationPreference{
		ID:                "np_" + uuid.NewString(),
		UserID:            userID,
		MessageNotify:     true,
		MatchNotify:       true,
		InteractionNotify: true,
		SystemNotify:      true,
		DoNotDisturbStart: DefaultDNDStart,
		DoNotDisturbEnd:   DefaultDNDEnd,
	}
}

// IsTypeEnabled 检查某类型通知是否开启（AC-35.2 按类型独立开关）。
func (p *NotificationPreference) IsTypeEnabled(typ string) bool {
	switch typ {
	case NotificationTypeMessage:
		return p.MessageNotify
	case NotificationTypeMatch:
		return p.MatchNotify
	case NotificationTypeInteraction:
		return p.InteractionNotify
	case NotificationTypeSystem:
		return p.SystemNotify
	}
	return false
}

// IsDoNotDisturb 检查给定时间是否处于免打扰时段（AC-35.3）。
// 时段可能跨天（如 22:00-08:00）。start==end 表示无免打扰。
// 非法格式保守返回 false（fail-open，不阻断通知）。
// 注：区间为左闭右开 [start, end)。
func (p *NotificationPreference) IsDoNotDisturb(now time.Time) bool {
	start, ok1 := parseHHMM(p.DoNotDisturbStart)
	end, ok2 := parseHHMM(p.DoNotDisturbEnd)
	if !ok1 || !ok2 {
		return false
	}
	if start == end {
		return false // 无免打扰
	}
	cur := now.Hour()*60 + now.Minute()
	if start < end {
		// 同一天内，如 09:00-18:00
		return cur >= start && cur < end
	}
	// 跨天，如 22:00-08:00：cur >= 22:00 或 cur < 08:00
	return cur >= start || cur < end
}

// parseHHMM 解析 "HH:MM" 为当日分钟数。非法格式返回 (0, false)。
func parseHHMM(s string) (int, bool) {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, false
	}
	h, err := strconv.Atoi(parts[0])
	if err != nil || h < 0 || h > 23 {
		return 0, false
	}
	m, err := strconv.Atoi(parts[1])
	if err != nil || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

// PushToken 设备推送Token实体（对应 specs/20-design.md 4.2 PushToken）。
// 幂等：同 (UserID, Token) 不重复创建（硬规则#45 业务幂等）。
type PushToken struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Token     string    `json:"token"`
	Platform  string    `json:"platform"` // ios | android
	CreatedAt time.Time `json:"created_at"`
}

// NewPushToken 创建推送Token。now 由调用方注入。
// ID 前缀 pt_ 区分实体类型。
func NewPushToken(userID, token, platform string, now time.Time) *PushToken {
	return &PushToken{
		ID:        "pt_" + uuid.NewString(),
		UserID:    userID,
		Token:     token,
		Platform:  platform,
		CreatedAt: now,
	}
}

// IsValidPushPlatform 校验推送平台是否合法（硬规则#44：显式枚举）。
// MVP 仅支持 ios/android，web/小程序后续扩展。
func IsValidPushPlatform(p string) bool {
	return p == PushPlatformIOS || p == PushPlatformAndroid
}
