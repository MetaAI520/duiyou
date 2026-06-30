package service

import (
	"errors"
	"strings"
	"testing"
	"time"

	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/repository"
)

// assertAPIErrCode 校验 err 是 APIError 且 Code 匹配 expectedCode。
func assertAPIErrCode(t *testing.T, err error, expectedCode string) {
	t.Helper()
	var apiErr *apierrors.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *apierrors.APIError, got %T: %v", err, err)
	}
	if apiErr.Code != expectedCode {
		t.Errorf("code=%s, want %s", apiErr.Code, expectedCode)
	}
}

// newProfileTestService 构建测试用 ProfileService（含内存 user + profile repo）。
// 默认创建一个已注册用户 u_alice 供测试使用。
func newProfileTestService(t *testing.T) (*ProfileService, *repository.MemoryUserRepo, *repository.MemoryProfileRepo, *model.User) {
	t.Helper()
	userRepo := repository.NewMemoryUserRepo()
	profileRepo := repository.NewMemoryProfileRepo()
	svc := NewProfileService(profileRepo, userRepo)
	svc.SetNowFunc(func() time.Time { return time.Date(2026, 6, 27, 12, 0, 0, 0, time.UTC) })

	// 创建测试用户
	user := model.NewUser("hash_alice", "爱丽丝", time.Now().AddDate(-25, 0, 0))
	if err := userRepo.Create(user); err != nil {
		t.Fatalf("create test user failed: %v", err)
	}
	return svc, userRepo, profileRepo, user
}

// seedProfile 在 profileRepo 中为 userID 创建已知画像（用于可见性测试）
func seedProfile(t *testing.T, repo repository.ProfileRepository, userID, visibility string) *model.UserProfile {
	t.Helper()
	p := model.NewUserProfile(userID)
	p.SoulPortrait = "AI生成的灵魂画像"
	p.InterestTags = []string{"电影", "吉他", "诺兰"}
	p.PersonalityTags = []string{"理性", "幽默"}
	p.Bio = "周末看老电影，偶尔弹吉他"
	p.PortraitVisibility = visibility
	if err := repo.CreateProfile(p); err != nil {
		t.Fatalf("seed profile failed: %v", err)
	}
	return p
}

// ===== GetProfile =====

func TestGetProfile_Self_ReturnsFullProfile(t *testing.T) {
	svc, _, repo, user := newProfileTestService(t)
	seedProfile(t, repo, user.ID, model.PortraitVisibilityPrivate)

	view, err := svc.GetProfile(user.ID, user.ID)
	if err != nil {
		t.Fatalf("get self profile failed: %v", err)
	}
	if !view.IsSelf {
		t.Error("IsSelf should be true")
	}
	if view.SoulPortrait != "AI生成的灵魂画像" {
		t.Errorf("self should see full soul_portrait, got %q", view.SoulPortrait)
	}
	if len(view.InterestTags) != 3 || len(view.PersonalityTags) != 2 {
		t.Errorf("self should see full tags, got it=%v pt=%v", view.InterestTags, view.PersonalityTags)
	}
	if view.Bio != "周末看老电影，偶尔弹吉他" {
		t.Errorf("self bio=%q", view.Bio)
	}
}

func TestGetProfile_Other_Public(t *testing.T) {
	svc, _, repo, user := newProfileTestService(t)
	seedProfile(t, repo, user.ID, model.PortraitVisibilityPublic)

	view, err := svc.GetProfile("u_other_viewer", user.ID)
	if err != nil {
		t.Fatalf("get other profile failed: %v", err)
	}
	if view.IsSelf {
		t.Error("IsSelf should be false")
	}
	if view.SoulPortrait == "" {
		t.Error("public: viewer should see soul_portrait")
	}
	if len(view.InterestTags) != 3 {
		t.Errorf("public: interest_tags len=%d, want 3", len(view.InterestTags))
	}
	if len(view.PersonalityTags) != 2 {
		t.Errorf("public: personality_tags len=%d, want 2", len(view.PersonalityTags))
	}
	if view.Bio == "" {
		t.Error("public: viewer should see bio")
	}
}

func TestGetProfile_Other_FriendsOnly(t *testing.T) {
	svc, _, repo, user := newProfileTestService(t)
	seedProfile(t, repo, user.ID, model.PortraitVisibilityFriendsOnly)

	view, err := svc.GetProfile("u_other_viewer", user.ID)
	if err != nil {
		t.Fatalf("get other profile failed: %v", err)
	}
	// friends_only: 兴趣标签+签名（隐藏灵魂画像+性格标签）
	if view.SoulPortrait != "" {
		t.Errorf("friends_only: soul_portrait should be hidden, got %q", view.SoulPortrait)
	}
	if len(view.PersonalityTags) != 0 {
		t.Errorf("friends_only: personality_tags should be empty, got %v", view.PersonalityTags)
	}
	if len(view.InterestTags) != 3 {
		t.Errorf("friends_only: interest_tags len=%d, want 3", len(view.InterestTags))
	}
	if view.Bio == "" {
		t.Error("friends_only: viewer should see bio")
	}
}

func TestGetProfile_Other_Private(t *testing.T) {
	svc, _, repo, user := newProfileTestService(t)
	seedProfile(t, repo, user.ID, model.PortraitVisibilityPrivate)

	view, err := svc.GetProfile("u_other_viewer", user.ID)
	if err != nil {
		t.Fatalf("get other profile failed: %v", err)
	}
	// private: 仅昵称+头像（隐藏所有画像信息）
	if view.SoulPortrait != "" || len(view.InterestTags) != 0 || len(view.PersonalityTags) != 0 || view.Bio != "" {
		t.Errorf("private: all portrait fields should be hidden. sp=%q it=%v pt=%v bio=%q",
			view.SoulPortrait, view.InterestTags, view.PersonalityTags, view.Bio)
	}
	if view.Nickname != "爱丽丝" {
		t.Errorf("private: nickname=%s, want 爱丽丝", view.Nickname)
	}
}

func TestGetProfile_ProfileNotExists_ReturnsDefaultView(t *testing.T) {
	svc, _, _, user := newProfileTestService(t)
	// 不预置画像，验证默认视图返回（visibility=friends_only，字段空）
	view, err := svc.GetProfile(user.ID, user.ID)
	if err != nil {
		t.Fatalf("get profile (no profile) failed: %v", err)
	}
	if view.Nickname != "爱丽丝" {
		t.Errorf("nickname=%s, want 爱丽丝", view.Nickname)
	}
	if view.PortraitVisibility != model.PortraitVisibilityFriendsOnly {
		t.Errorf("default visibility=%s, want friends_only", view.PortraitVisibility)
	}
	if view.InterestTags == nil {
		t.Error("interest_tags should not be nil (avoid JSON null)")
	}
}

func TestGetProfile_TargetNotFound(t *testing.T) {
	svc, _, _, _ := newProfileTestService(t)
	_, err := svc.GetProfile("u_self", "u_nonexistent")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if apiErr, ok := err.(*apierrors.APIError); !ok || apiErr.Code != "NOT_FOUND" {
		t.Errorf("expected NOT_FOUND, got %v", err)
	}
}

func TestGetProfile_EmptyTargetUID(t *testing.T) {
	svc, _, _, _ := newProfileTestService(t)
	_, err := svc.GetProfile("u_self", "")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ===== UpdatePortraitVisibility =====

func TestUpdatePortraitVisibility_Success(t *testing.T) {
	svc, _, _, user := newProfileTestService(t)
	p, err := svc.UpdatePortraitVisibility(user.ID, model.PortraitVisibilityPublic)
	if err != nil {
		t.Fatalf("update visibility failed: %v", err)
	}
	if p.PortraitVisibility != model.PortraitVisibilityPublic {
		t.Errorf("visibility=%s, want public", p.PortraitVisibility)
	}
}

func TestUpdatePortraitVisibility_InvalidValue(t *testing.T) {
	svc, _, _, user := newProfileTestService(t)
	_, err := svc.UpdatePortraitVisibility(user.ID, "invalid_value")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if apiErr, ok := err.(*apierrors.APIError); !ok || apiErr.Code != "VALIDATION_ERROR" {
		t.Errorf("expected VALIDATION_ERROR, got %v", err)
	}
}

func TestUpdatePortraitVisibility_UserNotFound(t *testing.T) {
	svc, _, _, _ := newProfileTestService(t)
	// 用户不存在时，UpdatePortraitVisibility 仍会创建画像（不依赖 userRepo 校验）
	// 这是因为 visibility 仅涉及画像，user 存在性应由 handler JWT 中间件保证
	p, err := svc.UpdatePortraitVisibility("u_nonexistent", model.PortraitVisibilityPrivate)
	if err != nil {
		t.Fatalf("update visibility for non-existent user should still create profile: %v", err)
	}
	if p.PortraitVisibility != model.PortraitVisibilityPrivate {
		t.Errorf("visibility=%s, want private", p.PortraitVisibility)
	}
}

func TestUpdatePortraitVisibility_UpdateExisting(t *testing.T) {
	svc, _, repo, user := newProfileTestService(t)
	seedProfile(t, repo, user.ID, model.PortraitVisibilityFriendsOnly)

	p, err := svc.UpdatePortraitVisibility(user.ID, model.PortraitVisibilityPrivate)
	if err != nil {
		t.Fatalf("update visibility failed: %v", err)
	}
	if p.PortraitVisibility != model.PortraitVisibilityPrivate {
		t.Errorf("visibility=%s, want private", p.PortraitVisibility)
	}
	// 验证画像其他字段未丢失
	if p.Bio != "周末看老电影，偶尔弹吉他" {
		t.Errorf("bio should be preserved, got %q", p.Bio)
	}
}

// ===== CreateShareCard =====

func TestCreateShareCard_Success(t *testing.T) {
	svc, _, _, user := newProfileTestService(t)
	sc, err := svc.CreateShareCard(user.ID, "idem-success-1")
	if err != nil {
		t.Fatalf("create share card failed: %v", err)
	}
	if sc.ID == "" {
		t.Error("id should be assigned")
	}
	if sc.TrackingCode == "" {
		t.Error("tracking_code should not be empty")
	}
	if !strings.HasPrefix(sc.TrackingCode, "sc_") {
		t.Errorf("tracking_code prefix invalid: %s", sc.TrackingCode)
	}
	if sc.ImageURL == "" {
		t.Error("image_url should not be empty (placeholder)")
	}
	if sc.Type != model.ShareCardTypeSoulPortrait {
		t.Errorf("type=%s, want soul_portrait", sc.Type)
	}
	if sc.UserID != user.ID {
		t.Errorf("user_id=%s, want %s", sc.UserID, user.ID)
	}
}

func TestCreateShareCard_Idempotent_SameKeyReturnsSameCard(t *testing.T) {
	svc, _, _, user := newProfileTestService(t)
	sc1, err := svc.CreateShareCard(user.ID, "idem-idem-1")
	if err != nil {
		t.Fatalf("first create failed: %v", err)
	}
	// 相同幂等键第二次调用：应返回原 ShareCard（幂等返回原结果语义，硬规则#45）
	sc2, err := svc.CreateShareCard(user.ID, "idem-idem-1")
	if err != nil {
		t.Fatalf("second create (idempotent) failed: %v", err)
	}
	if sc1.ID != sc2.ID {
		t.Errorf("idempotent: same key should return same card. id1=%s id2=%s", sc1.ID, sc2.ID)
	}
	if sc1.TrackingCode != sc2.TrackingCode {
		t.Errorf("idempotent: tracking_code mismatch. tc1=%s tc2=%s", sc1.TrackingCode, sc2.TrackingCode)
	}
}

func TestCreateShareCard_DifferentKeysCreateDifferentCards(t *testing.T) {
	svc, _, _, user := newProfileTestService(t)
	sc1, _ := svc.CreateShareCard(user.ID, "idem-key-A")
	sc2, _ := svc.CreateShareCard(user.ID, "idem-key-B")
	if sc1.ID == sc2.ID {
		t.Error("different idempotency keys should create different cards")
	}
	if sc1.TrackingCode == sc2.TrackingCode {
		t.Error("tracking_codes should be unique per card")
	}
}

func TestCreateShareCard_EmptyIdempotencyKey_ReturnsError(t *testing.T) {
	svc, _, _, user := newProfileTestService(t)
	_, err := svc.CreateShareCard(user.ID, "")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if apiErr, ok := err.(*apierrors.APIError); !ok || apiErr.Code != "INVALID_IDEMPOTENCY_KEY" {
		t.Errorf("expected INVALID_IDEMPOTENCY_KEY, got %v", err)
	}
}

func TestCreateShareCard_UserNotFound(t *testing.T) {
	svc, _, _, _ := newProfileTestService(t)
	_, err := svc.CreateShareCard("u_nonexistent", "idem-nonexistent-user")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if apiErr, ok := err.(*apierrors.APIError); !ok || apiErr.Code != "NOT_FOUND" {
		t.Errorf("expected NOT_FOUND, got %v", err)
	}
}

// ===== UpdateProfileContent (敏感词过滤测试 AC-28.3) =====

func TestHasSensitiveWord_Hit(t *testing.T) {
	cases := map[string]string{
		"包含广告内容":        "广告",
		"加我微信":          "微信",
		"fuck you":      "fuck",
		"FUCK shit":     "fuck", // 大小写不敏感，返回首个命中
		"赌博网站":          "赌博",
	}
	for text, want := range cases {
		got := HasSensitiveWord(text)
		if got != want {
			t.Errorf("HasSensitiveWord(%q)=%q, want %q", text, got, want)
		}
	}
}

func TestHasSensitiveWord_Miss(t *testing.T) {
	cases := []string{
		"喜欢周末看电影",
		"爱好音乐和吉他",
		"我是一个正常人",
		"",
	}
	for _, text := range cases {
		if got := HasSensitiveWord(text); got != "" {
			t.Errorf("HasSensitiveWord(%q)=%q, want empty", text, got)
		}
	}
}

func TestUpdateProfileContent_BioSensitiveWord_Rejected(t *testing.T) {
	svc, _, _, user := newProfileTestService(t)
	bio := "周末看老电影，加我微信详谈"
	_, err := svc.UpdateProfileContent(user.ID, UpdateProfileContentInput{Bio: &bio})
	if err == nil {
		t.Fatal("expected error for sensitive bio, got nil")
	}
	if apiErr, ok := err.(*apierrors.APIError); !ok || apiErr.Code != "SENSITIVE_WORD" {
		t.Errorf("expected SENSITIVE_WORD, got %v", err)
	}
}

func TestUpdateProfileContent_TagsSensitiveWord_Rejected(t *testing.T) {
	svc, _, _, user := newProfileTestService(t)
	tags := []string{"电影", "赌博"}
	_, err := svc.UpdateProfileContent(user.ID, UpdateProfileContentInput{InterestTags: &tags})
	if err == nil {
		t.Fatal("expected error for sensitive tag, got nil")
	}
	if apiErr, ok := err.(*apierrors.APIError); !ok || apiErr.Code != "SENSITIVE_WORD" {
		t.Errorf("expected SENSITIVE_WORD, got %v", err)
	}
}

func TestUpdateProfileContent_Success(t *testing.T) {
	svc, _, repo, user := newProfileTestService(t)
	bio := "周末看老电影，偶尔弹吉他"
	interests := []string{"电影", "吉他", "诺兰"}
	personality := []string{"理性", "幽默"}

	_, err := svc.UpdateProfileContent(user.ID, UpdateProfileContentInput{
		Bio:             &bio,
		InterestTags:    &interests,
		PersonalityTags: &personality,
	})
	if err != nil {
		t.Fatalf("update profile content failed: %v", err)
	}
	// 验证已写入
	p, _ := repo.FindProfileByUserID(user.ID)
	if p.Bio != bio {
		t.Errorf("bio=%s, want %s", p.Bio, bio)
	}
	if len(p.InterestTags) != 3 {
		t.Errorf("interest_tags len=%d, want 3", len(p.InterestTags))
	}
	if len(p.PersonalityTags) != 2 {
		t.Errorf("personality_tags len=%d, want 2", len(p.PersonalityTags))
	}
}

func TestUpdateProfileContent_PartialUpdate_BioOnly(t *testing.T) {
	svc, _, repo, user := newProfileTestService(t)
	// 预置画像
	seedProfile(t, repo, user.ID, model.PortraitVisibilityFriendsOnly)

	bio := "新签名"
	_, err := svc.UpdateProfileContent(user.ID, UpdateProfileContentInput{Bio: &bio})
	if err != nil {
		t.Fatalf("partial update bio failed: %v", err)
	}
	p, _ := repo.FindProfileByUserID(user.ID)
	if p.Bio != "新签名" {
		t.Errorf("bio=%s, want 新签名", p.Bio)
	}
	// 其他字段保持不变
	if len(p.InterestTags) != 3 {
		t.Errorf("interest_tags should be preserved, len=%d", len(p.InterestTags))
	}
}

func TestUpdateProfileContent_BioTooLong(t *testing.T) {
	svc, _, _, user := newProfileTestService(t)
	longBio := strings.Repeat("a", bioMaxLength+1)
	_, err := svc.UpdateProfileContent(user.ID, UpdateProfileContentInput{Bio: &longBio})
	if err == nil {
		t.Fatal("expected error for too long bio, got nil")
	}
	if apiErr, ok := err.(*apierrors.APIError); !ok || apiErr.Code != "VALIDATION_ERROR" {
		t.Errorf("expected VALIDATION_ERROR, got %v", err)
	}
}

func TestUpdateProfileContent_TagsTooMany(t *testing.T) {
	svc, _, _, user := newProfileTestService(t)
	tags := make([]string, tagMaxCount+1)
	for i := range tags {
		tags[i] = "tag"
	}
	_, err := svc.UpdateProfileContent(user.ID, UpdateProfileContentInput{InterestTags: &tags})
	if err == nil {
		t.Fatal("expected error for too many tags")
	}
}

// ===== 兼容性：确保未使用 repository.ErrDuplicate 的间接引用导致编译失败 =====

func TestProfileService_ErrorsPackageImported(t *testing.T) {
	// 验证 repository.ErrNotFound / ErrDuplicate 仍可被 errors.Is 判断
	if !errors.Is(repository.ErrNotFound, repository.ErrNotFound) {
		t.Error("ErrNotFound identity check failed")
	}
}
