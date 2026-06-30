package model

import (
	"testing"
	"time"
)

// ===== Notification =====

func TestNewNotification_SetsFieldsAndExpiry(t *testing.T) {
	now := time.Date(2026, 6, 27, 14, 30, 0, 0, time.UTC)
	n := NewNotification("u_alice", NotificationTypeMessage, "新消息", "小明给你发了一条消息", "msg_1", now)
	if n.ID == "" || n.UserID != "u_alice" || n.Type != "message" {
		t.Fatalf("basic fields mismatch: %+v", n)
	}
	if n.IsRead {
		t.Error("new notification must be unread")
	}
	if n.Title != "新消息" || n.Body != "小明给你发了一条消息" || n.RelatedID != "msg_1" {
		t.Errorf("content fields mismatch: %+v", n)
	}
	if !n.CreatedAt.Equal(now) {
		t.Errorf("created_at=%v, want %v", n.CreatedAt, now)
	}
	// AC-36.4：30天后过期
	wantExpiry := now.Add(NotificationExpiryDays * 24 * time.Hour)
	if !n.ExpiresAt.Equal(wantExpiry) {
		t.Errorf("expires_at=%v, want %v", n.ExpiresAt, wantExpiry)
	}
}

func TestNotification_IsExpired(t *testing.T) {
	now := time.Date(2026, 6, 27, 14, 0, 0, 0, time.UTC)
	n := NewNotification("u_1", NotificationTypeSystem, "t", "b", "", now)
	if n.IsExpired(now) {
		t.Error("just-created should not be expired")
	}
	if !n.IsExpired(now.Add(NotificationExpiryDays*24*time.Hour + time.Second)) {
		t.Error("should be expired after 30 days + 1s")
	}
}

func TestIsValidNotificationType(t *testing.T) {
	cases := map[string]bool{
		NotificationTypeMessage:     true,
		NotificationTypeMatch:       true,
		NotificationTypeInteraction: true,
		NotificationTypeSystem:      true,
		"":                         false,
		"unknown":                  false,
		"MESSAGE":                  false, // 大小写敏感
	}
	for typ, want := range cases {
		if got := IsValidNotificationType(typ); got != want {
			t.Errorf("IsValidNotificationType(%q)=%v, want %v", typ, got, want)
		}
	}
}

// ===== NotificationPreference =====

func TestNewNotificationPreference_Defaults(t *testing.T) {
	p := NewNotificationPreference("u_alice")
	if p.UserID != "u_alice" || p.ID == "" {
		t.Fatalf("basic fields mismatch: %+v", p)
	}
	// 默认所有类型开启（AC-35.2 按类型独立开关）
	if !p.MessageNotify || !p.MatchNotify || !p.InteractionNotify || !p.SystemNotify {
		t.Error("default preference should enable all types")
	}
	// AC-35.3 默认免打扰 22:00-08:00
	if p.DoNotDisturbStart != DefaultDNDStart || p.DoNotDisturbEnd != DefaultDNDEnd {
		t.Errorf("dnd default=%s-%s, want %s-%s",
			p.DoNotDisturbStart, p.DoNotDisturbEnd, DefaultDNDStart, DefaultDNDEnd)
	}
}

func TestNotificationPreference_IsTypeEnabled(t *testing.T) {
	p := NewNotificationPreference("u_1")
	p.MessageNotify = false
	p.SystemNotify = false
	if p.IsTypeEnabled(NotificationTypeMessage) {
		t.Error("message disabled should be false")
	}
	if !p.IsTypeEnabled(NotificationTypeMatch) {
		t.Error("match enabled should be true")
	}
	if p.IsTypeEnabled(NotificationTypeSystem) {
		t.Error("system disabled should be false")
	}
	if p.IsTypeEnabled("unknown") {
		t.Error("unknown type should be false")
	}
}

func TestNotificationPreference_IsDoNotDisturb_CrossDay(t *testing.T) {
	p := NewNotificationPreference("u_1") // 22:00-08:00 跨天
	loc := time.UTC
	// 23:00 处于免打扰
	if !p.IsDoNotDisturb(time.Date(2026, 6, 27, 23, 0, 0, 0, loc)) {
		t.Error("23:00 should be DND")
	}
	// 03:00 处于免打扰
	if !p.IsDoNotDisturb(time.Date(2026, 6, 27, 3, 0, 0, 0, loc)) {
		t.Error("03:00 should be DND")
	}
	// 21:59 未到免打扰
	if p.IsDoNotDisturb(time.Date(2026, 6, 27, 21, 59, 0, 0, loc)) {
		t.Error("21:59 should not be DND")
	}
	// 08:00 免打扰结束（左闭右开）
	if p.IsDoNotDisturb(time.Date(2026, 6, 27, 8, 0, 0, 0, loc)) {
		t.Error("08:00 should not be DND (end exclusive)")
	}
	// 12:00 非免打扰
	if p.IsDoNotDisturb(time.Date(2026, 6, 27, 12, 0, 0, 0, loc)) {
		t.Error("12:00 should not be DND")
	}
}

func TestNotificationPreference_IsDoNotDisturb_SameDay(t *testing.T) {
	p := NewNotificationPreference("u_1")
	p.DoNotDisturbStart = "09:00"
	p.DoNotDisturbEnd = "18:00" // 同天
	loc := time.UTC
	if !p.IsDoNotDisturb(time.Date(2026, 6, 27, 12, 0, 0, 0, loc)) {
		t.Error("12:00 should be DND (same day range)")
	}
	if p.IsDoNotDisturb(time.Date(2026, 6, 27, 8, 59, 0, 0, loc)) {
		t.Error("08:59 should not be DND")
	}
	if p.IsDoNotDisturb(time.Date(2026, 6, 27, 18, 0, 0, 0, loc)) {
		t.Error("18:00 should not be DND (end exclusive)")
	}
}

func TestNotificationPreference_IsDoNotDisturb_Disabled(t *testing.T) {
	p := NewNotificationPreference("u_1")
	p.DoNotDisturbStart = "00:00"
	p.DoNotDisturbEnd = "00:00" // start==end 表示无免打扰
	if p.IsDoNotDisturb(time.Date(2026, 6, 27, 3, 0, 0, 0, time.UTC)) {
		t.Error("start==end means no DND")
	}
}

func TestNotificationPreference_IsDoNotDisturb_InvalidFormat(t *testing.T) {
	p := NewNotificationPreference("u_1")
	p.DoNotDisturbStart = "invalid"
	p.DoNotDisturbEnd = "08:00"
	// 非法格式保守返回 false（不阻断通知）
	if p.IsDoNotDisturb(time.Date(2026, 6, 27, 23, 0, 0, 0, time.UTC)) {
		t.Error("invalid format should return false (fail-open)")
	}
}

// ===== PushToken =====

func TestNewPushToken(t *testing.T) {
	now := time.Date(2026, 6, 27, 14, 0, 0, 0, time.UTC)
	pt := NewPushToken("u_1", "token_abc", PushPlatformIOS, now)
	if pt.UserID != "u_1" || pt.Token != "token_abc" || pt.Platform != PushPlatformIOS {
		t.Fatalf("fields mismatch: %+v", pt)
	}
	if pt.ID == "" || !pt.CreatedAt.Equal(now) {
		t.Errorf("id/created_at mismatch: %+v", pt)
	}
}

func TestIsValidPushPlatform(t *testing.T) {
	if !IsValidPushPlatform(PushPlatformIOS) {
		t.Error("ios should be valid")
	}
	if !IsValidPushPlatform(PushPlatformAndroid) {
		t.Error("android should be valid")
	}
	if IsValidPushPlatform("web") {
		t.Error("web should be invalid (MVP)")
	}
	if IsValidPushPlatform("") {
		t.Error("empty should be invalid")
	}
}
