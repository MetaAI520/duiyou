package model

import (
	"testing"
)

// ===== UserProfile =====

func TestNewUserProfile_AssignsIDAndDefaults(t *testing.T) {
	p := NewUserProfile("u_abc")
	if p.ID == "" {
		t.Error("id should be assigned")
	}
	if p.UserID != "u_abc" {
		t.Errorf("user_id=%s, want u_abc", p.UserID)
	}
	if p.PortraitVisibility != PortraitVisibilityFriendsOnly {
		t.Errorf("default visibility=%s, want friends_only", p.PortraitVisibility)
	}
	if p.InterestTags == nil {
		t.Error("interest_tags should be initialized to avoid JSON null")
	}
	if p.PersonalityTags == nil {
		t.Error("personality_tags should be initialized to avoid JSON null")
	}
	if p.SoulPortrait != "" {
		t.Error("soul_portrait should be empty (filled by AI track, T11.3 task scope)")
	}
}

func TestIsValidPortraitVisibility(t *testing.T) {
	cases := map[string]bool{
		PortraitVisibilityPublic:      true,
		PortraitVisibilityFriendsOnly: true,
		PortraitVisibilityPrivate:     true,
		"":                            false,
		"PUBLIC":                      false, // 大小写敏感
		"friends":                     false, // 部分匹配不算
		"private;":                    false, // 注入尝试
	}
	for v, want := range cases {
		if got := IsValidPortraitVisibility(v); got != want {
			t.Errorf("IsValidPortraitVisibility(%q)=%v, want %v", v, got, want)
		}
	}
}

// 多租户隔离测试（硬规则#12）：3种可见性场景 + 自身访问
func TestUserProfile_VisibleFieldsFor_Self_ReturnsFull(t *testing.T) {
	p := NewUserProfile("u_self")
	p.SoulPortrait = "一个爱看诺兰的人"
	p.InterestTags = []string{"电影", "吉他"}
	p.PersonalityTags = []string{"理性", "幽默"}
	p.Bio = "周末看电影"
	p.PortraitVisibility = PortraitVisibilityPrivate // 即使 private 自己也能看全

	sp, it, pt, bio := p.VisibleFieldsFor("u_self")
	if sp != "一个爱看诺兰的人" {
		t.Errorf("self: soul_portrait=%q, want full", sp)
	}
	if len(it) != 2 || len(pt) != 2 || bio != "周末看电影" {
		t.Errorf("self: it=%v pt=%v bio=%q, want full fields", it, pt, bio)
	}
}

func TestUserProfile_VisibleFieldsFor_Public(t *testing.T) {
	p := NewUserProfile("u_target")
	p.SoulPortrait = "灵魂画像"
	p.InterestTags = []string{"电影"}
	p.PersonalityTags = []string{"理性"}
	p.Bio = "签名"
	p.PortraitVisibility = PortraitVisibilityPublic

	sp, it, pt, bio := p.VisibleFieldsFor("u_viewer")
	if sp != "灵魂画像" || len(it) != 1 || len(pt) != 1 || bio != "签名" {
		t.Errorf("public: viewer should see all. sp=%q it=%v pt=%v bio=%q", sp, it, pt, bio)
	}
}

func TestUserProfile_VisibleFieldsFor_FriendsOnly(t *testing.T) {
	p := NewUserProfile("u_target")
	p.SoulPortrait = "灵魂画像"
	p.InterestTags = []string{"电影"}
	p.PersonalityTags = []string{"理性"}
	p.Bio = "签名"
	p.PortraitVisibility = PortraitVisibilityFriendsOnly

	sp, it, pt, bio := p.VisibleFieldsFor("u_viewer")
	// 他人仅看兴趣标签+签名（隐藏灵魂画像+性格标签）
	if sp != "" {
		t.Errorf("friends_only: soul_portrait should be hidden, got %q", sp)
	}
	if pt != nil {
		t.Errorf("friends_only: personality_tags should be hidden, got %v", pt)
	}
	if len(it) != 1 || it[0] != "电影" {
		t.Errorf("friends_only: interest_tags=%v, want [电影]", it)
	}
	if bio != "签名" {
		t.Errorf("friends_only: bio=%q, want 签名", bio)
	}
}

func TestUserProfile_VisibleFieldsFor_Private(t *testing.T) {
	p := NewUserProfile("u_target")
	p.SoulPortrait = "灵魂画像"
	p.InterestTags = []string{"电影"}
	p.PersonalityTags = []string{"理性"}
	p.Bio = "签名"
	p.PortraitVisibility = PortraitVisibilityPrivate

	sp, it, pt, bio := p.VisibleFieldsFor("u_viewer")
	// 他人仅看昵称+头像（隐藏所有画像信息）
	if sp != "" || it != nil || pt != nil || bio != "" {
		t.Errorf("private: all portrait fields should be hidden. sp=%q it=%v pt=%v bio=%q", sp, it, pt, bio)
	}
}

// ===== ShareCard =====

func TestNewShareCard_AssignsIDAndFields(t *testing.T) {
	sc := NewShareCard("u_abc", ShareCardTypeSoulPortrait, "https://cdn/img.png", "track_xyz")
	if sc.ID == "" {
		t.Error("id should be assigned")
	}
	if sc.UserID != "u_abc" {
		t.Errorf("user_id=%s", sc.UserID)
	}
	if sc.Type != ShareCardTypeSoulPortrait {
		t.Errorf("type=%s", sc.Type)
	}
	if sc.ImageURL != "https://cdn/img.png" {
		t.Errorf("image_url=%s", sc.ImageURL)
	}
	if sc.TrackingCode != "track_xyz" {
		t.Errorf("tracking_code=%s", sc.TrackingCode)
	}
	if sc.ClickCount != 0 || sc.ConversionCount != 0 {
		t.Errorf("counters should init 0, got click=%d conv=%d", sc.ClickCount, sc.ConversionCount)
	}
	if sc.CreatedAt.IsZero() {
		t.Error("created_at should be set")
	}
}
