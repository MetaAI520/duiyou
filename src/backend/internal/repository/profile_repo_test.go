package repository

import (
	"errors"
	"testing"

	"duiyou/backend/internal/model"
)

func newTestProfile(userID string) *model.UserProfile {
	p := model.NewUserProfile(userID)
	p.SoulPortrait = "灵魂画像-" + userID
	p.InterestTags = []string{"电影", "音乐"}
	p.PersonalityTags = []string{"理性"}
	p.Bio = "个性签名"
	return p
}

// ===== CreateProfile =====

func TestMemoryProfileRepo_CreateProfile_Success(t *testing.T) {
	repo := NewMemoryProfileRepo()
	p := newTestProfile("u_a1")
	if err := repo.CreateProfile(p); err != nil {
		t.Fatalf("create failed: %v", err)
	}
}

func TestMemoryProfileRepo_CreateProfile_DuplicateUserID(t *testing.T) {
	repo := NewMemoryProfileRepo()
	p := newTestProfile("u_a2")
	if err := repo.CreateProfile(p); err != nil {
		t.Fatalf("first create failed: %v", err)
	}
	if err := repo.CreateProfile(p); !errors.Is(err, ErrDuplicate) {
		t.Errorf("expected ErrDuplicate, got %v", err)
	}
}

// ===== FindProfileByUserID =====

func TestMemoryProfileRepo_FindProfileByUserID_Found(t *testing.T) {
	repo := NewMemoryProfileRepo()
	p := newTestProfile("u_a3")
	_ = repo.CreateProfile(p)

	got, err := repo.FindProfileByUserID("u_a3")
	if err != nil {
		t.Fatalf("find failed: %v", err)
	}
	if got.UserID != "u_a3" || got.Bio != "个性签名" {
		t.Errorf("returned profile mismatch: %+v", got)
	}
	if len(got.InterestTags) != 2 {
		t.Errorf("interest_tags len=%d, want 2", len(got.InterestTags))
	}
}

func TestMemoryProfileRepo_FindProfileByUserID_NotFound(t *testing.T) {
	repo := NewMemoryProfileRepo()
	_, err := repo.FindProfileByUserID("u_nonexistent")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// 返回拷贝验证：外部修改不应污染存储
func TestMemoryProfileRepo_FindProfileByUserID_ReturnsCopy(t *testing.T) {
	repo := NewMemoryProfileRepo()
	_ = repo.CreateProfile(newTestProfile("u_a4"))

	got, _ := repo.FindProfileByUserID("u_a4")
	got.Bio = "外部篡改"
	got.InterestTags[0] = "篡改"

	again, _ := repo.FindProfileByUserID("u_a4")
	if again.Bio == "外部篡改" || again.InterestTags[0] == "篡改" {
		t.Error("FindProfileByUserID should return copy (深拷贝切片)")
	}
}

// ===== UpdateProfile =====

func TestMemoryProfileRepo_UpdateProfile_Success(t *testing.T) {
	repo := NewMemoryProfileRepo()
	_ = repo.CreateProfile(newTestProfile("u_a5"))

	p, _ := repo.FindProfileByUserID("u_a5")
	p.Bio = "更新后签名"
	p.PortraitVisibility = model.PortraitVisibilityPublic
	if err := repo.UpdateProfile(p); err != nil {
		t.Fatalf("update failed: %v", err)
	}

	got, _ := repo.FindProfileByUserID("u_a5")
	if got.Bio != "更新后签名" || got.PortraitVisibility != model.PortraitVisibilityPublic {
		t.Errorf("update not applied: bio=%s vis=%s", got.Bio, got.PortraitVisibility)
	}
}

func TestMemoryProfileRepo_UpdateProfile_NotFound(t *testing.T) {
	repo := NewMemoryProfileRepo()
	p := newTestProfile("u_nonexistent")
	if err := repo.UpdateProfile(p); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// ===== CreateShareCard =====

func TestMemoryProfileRepo_CreateShareCard_Success(t *testing.T) {
	repo := NewMemoryProfileRepo()
	sc := model.NewShareCard("u_a6", model.ShareCardTypeSoulPortrait, "https://cdn/a.png", "track_a6")
	if err := repo.CreateShareCard(sc, "idem-a6"); err != nil {
		t.Fatalf("create failed: %v", err)
	}

	got, err := repo.FindShareCardByIdempotencyKey("idem-a6")
	if err != nil {
		t.Fatalf("find by idempotency key failed: %v", err)
	}
	if got.TrackingCode != "track_a6" {
		t.Errorf("tracking_code=%s, want track_a6", got.TrackingCode)
	}
}

func TestMemoryProfileRepo_CreateShareCard_DuplicateIdempotencyKey(t *testing.T) {
	repo := NewMemoryProfileRepo()
	sc1 := model.NewShareCard("u_a7", model.ShareCardTypeSoulPortrait, "https://cdn/b.png", "track_a7_1")
	if err := repo.CreateShareCard(sc1, "idem-a7"); err != nil {
		t.Fatalf("first create failed: %v", err)
	}
	// 同一幂等键再创建一张不同 trackingCode 的卡片
	sc2 := model.NewShareCard("u_a7", model.ShareCardTypeSoulPortrait, "https://cdn/c.png", "track_a7_2")
	if err := repo.CreateShareCard(sc2, "idem-a7"); !errors.Is(err, ErrDuplicate) {
		t.Errorf("expected ErrDuplicate for same idempotency key, got %v", err)
	}
}

func TestMemoryProfileRepo_CreateShareCard_DuplicateTrackingCode(t *testing.T) {
	repo := NewMemoryProfileRepo()
	sc1 := model.NewShareCard("u_a8", model.ShareCardTypeSoulPortrait, "https://cdn/d.png", "track_dup")
	if err := repo.CreateShareCard(sc1, "idem-a8-1"); err != nil {
		t.Fatalf("first create failed: %v", err)
	}
	sc2 := model.NewShareCard("u_a8", model.ShareCardTypeSoulPortrait, "https://cdn/e.png", "track_dup")
	if err := repo.CreateShareCard(sc2, "idem-a8-2"); !errors.Is(err, ErrDuplicate) {
		t.Errorf("expected ErrDuplicate for same tracking code, got %v", err)
	}
}

func TestMemoryProfileRepo_CreateShareCard_EmptyIdempotencyKey_Allowed(t *testing.T) {
	// 空幂等键不应阻断（但应用层应通过中间件强制非空，硬规则#45）
	repo := NewMemoryProfileRepo()
	sc := model.NewShareCard("u_a9", model.ShareCardTypeSoulPortrait, "https://cdn/f.png", "track_a9")
	if err := repo.CreateShareCard(sc, ""); err != nil {
		t.Errorf("empty idempotency key should be allowed at repo layer, got %v", err)
	}
}

// ===== FindShareCardByTrackingCode =====

func TestMemoryProfileRepo_FindShareCardByTrackingCode_Found(t *testing.T) {
	repo := NewMemoryProfileRepo()
	sc := model.NewShareCard("u_a10", model.ShareCardTypeSoulPortrait, "https://cdn/g.png", "track_a10")
	_ = repo.CreateShareCard(sc, "idem-a10")

	got, err := repo.FindShareCardByTrackingCode("track_a10")
	if err != nil {
		t.Fatalf("find failed: %v", err)
	}
	if got.UserID != "u_a10" {
		t.Errorf("user_id=%s, want u_a10", got.UserID)
	}
}

func TestMemoryProfileRepo_FindShareCardByTrackingCode_NotFound(t *testing.T) {
	repo := NewMemoryProfileRepo()
	_, err := repo.FindShareCardByTrackingCode("track_nonexistent")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// ===== FindShareCardByIdempotencyKey =====

func TestMemoryProfileRepo_FindShareCardByIdempotencyKey_NotFound(t *testing.T) {
	repo := NewMemoryProfileRepo()
	_, err := repo.FindShareCardByIdempotencyKey("idem_nonexistent")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
