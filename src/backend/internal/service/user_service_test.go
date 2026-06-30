package service

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"duiyou/backend/internal/middleware"
	"duiyou/backend/internal/repository"
)

const testSecret = "test-secret"

func newTestService(t *testing.T) (*UserService, *repository.MemoryUserRepo) {
	t.Helper()
	repo := repository.NewMemoryUserRepo()
	svc := NewUserService(repo, testSecret, time.Hour)
	return svc, repo
}

func shanghaiTime(year, month, day, hour int) time.Time {
	loc, _ := time.LoadLocation("Asia/Shanghai")
	return time.Date(year, time.Month(month), day, hour, 0, 0, 0, loc)
}

// verifyToken 解析JWT并校验 UserID。
func verifyToken(t *testing.T, token, wantUserID string) {
	t.Helper()
	claims := &middleware.Claims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(testSecret), nil
	})
	if err != nil || !parsed.Valid {
		t.Fatalf("invalid token: %v", err)
	}
	if claims.UserID != wantUserID {
		t.Errorf("token user_id=%s, want %s", claims.UserID, wantUserID)
	}
}

// ===== Register =====

func TestRegister_Success(t *testing.T) {
	svc, _ := newTestService(t)
	user, token, err := svc.Register("13800000001", "小明", "2000-01-01", "123456")
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if user.Nickname != "小明" {
		t.Errorf("nickname=%s, want 小明", user.Nickname)
	}
	if token == "" {
		t.Error("token should not be empty")
	}
	if user.IsMinor {
		t.Error("2000-born should not be minor")
	}
	if user.Phone == "13800000001" {
		t.Error("phone should be hashed, not plaintext")
	}
	verifyToken(t, token, user.ID)
}

func TestRegister_WrongSMSCode(t *testing.T) {
	svc, _ := newTestService(t)
	_, _, err := svc.Register("13800000002", "小明", "2000-01-01", "000000")
	if err == nil {
		t.Fatal("expected error for wrong sms code")
	}
}

func TestRegister_DuplicatePhone(t *testing.T) {
	svc, _ := newTestService(t)
	_, _, _ = svc.Register("13800000003", "小明", "2000-01-01", "123456")
	_, _, err := svc.Register("13800000003", "另一个", "1995-01-01", "123456")
	if err == nil {
		t.Fatal("expected error for duplicate phone")
	}
}

func TestRegister_InvalidBirthDate(t *testing.T) {
	svc, _ := newTestService(t)
	_, _, err := svc.Register("13800000004", "小明", "not-a-date", "123456")
	if err == nil {
		t.Fatal("expected error for invalid birth date")
	}
}

func TestRegister_MinorDetected(t *testing.T) {
	svc, _ := newTestService(t)
	birth := time.Now().AddDate(-16, 0, 0).Format("2006-01-02")
	user, _, err := svc.Register("13800000005", "少年", birth, "123456")
	if err != nil {
		t.Fatalf("register minor failed: %v", err)
	}
	if !user.IsMinor {
		t.Error("16-year-old should be minor")
	}
}

// ===== Login =====

func TestLogin_Success(t *testing.T) {
	svc, _ := newTestService(t)
	_, _, _ = svc.Register("13800000010", "小明", "2000-01-01", "123456")
	user, token, err := svc.Login("13800000010", "123456")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if user.Nickname != "小明" {
		t.Errorf("nickname=%s, want 小明", user.Nickname)
	}
	if token == "" {
		t.Error("token should not be empty")
	}
	verifyToken(t, token, user.ID)
}

func TestLogin_WrongSMSCode(t *testing.T) {
	svc, _ := newTestService(t)
	_, _, _ = svc.Register("13800000011", "小明", "2000-01-01", "123456")
	_, _, err := svc.Login("13800000011", "000000")
	if err == nil {
		t.Fatal("expected error for wrong sms code")
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, _, err := svc.Login("13900000099", "123456")
	if err == nil {
		t.Fatal("expected error for not found")
	}
}

func TestLogin_MinorAtNight_Blocked(t *testing.T) {
	svc, _ := newTestService(t)
	birth := time.Now().AddDate(-16, 0, 0).Format("2006-01-02")
	_, _, _ = svc.Register("13800000030", "少年", birth, "123456")
	// 23:00 上海时间
	svc.nowFunc = func() time.Time { return shanghaiTime(2026, 6, 30, 23) }
	_, _, err := svc.Login("13800000030", "123456")
	if err == nil {
		t.Fatal("minor at night should be blocked (AC-16.2)")
	}
}

func TestLogin_MinorAtDaytime_Allowed(t *testing.T) {
	svc, _ := newTestService(t)
	birth := time.Now().AddDate(-16, 0, 0).Format("2006-01-02")
	_, _, _ = svc.Register("13800000031", "少年", birth, "123456")
	// 10:00 上海时间
	svc.nowFunc = func() time.Time { return shanghaiTime(2026, 6, 30, 10) }
	_, _, err := svc.Login("13800000031", "123456")
	if err != nil {
		t.Fatalf("minor at daytime should be allowed: %v", err)
	}
}

func TestLogin_AdultAtNight_Allowed(t *testing.T) {
	svc, _ := newTestService(t)
	_, _, _ = svc.Register("13800000032", "成年", "2000-01-01", "123456")
	// 23:00 上海时间，但成年人
	svc.nowFunc = func() time.Time { return shanghaiTime(2026, 6, 30, 23) }
	_, _, err := svc.Login("13800000032", "123456")
	if err != nil {
		t.Fatalf("adult at night should be allowed: %v", err)
	}
}

// ===== RefreshToken =====

func TestRefreshToken_Success(t *testing.T) {
	svc, _ := newTestService(t)
	user, _, _ := svc.Register("13800000040", "小明", "2000-01-01", "123456")
	token, err := svc.RefreshToken(user.ID)
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if token == "" {
		t.Error("token should not be empty")
	}
	verifyToken(t, token, user.ID)
}

func TestRefreshToken_UserNotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.RefreshToken("u_nonexistent")
	if err == nil {
		t.Fatal("expected error for not found")
	}
}

// ===== GetProfile =====

func TestGetProfile_Success(t *testing.T) {
	svc, _ := newTestService(t)
	user, _, _ := svc.Register("13800000050", "小明", "2000-01-01", "123456")
	got, err := svc.GetProfile(user.ID)
	if err != nil {
		t.Fatalf("get profile failed: %v", err)
	}
	if got.ID != user.ID {
		t.Errorf("id=%s, want %s", got.ID, user.ID)
	}
	if got.Nickname != "小明" {
		t.Errorf("nickname=%s", got.Nickname)
	}
}

func TestGetProfile_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.GetProfile("u_nonexistent")
	if err == nil {
		t.Fatal("expected error for not found")
	}
}

// ===== UpdateProfile =====

func TestUpdateProfile_PartialUpdate(t *testing.T) {
	svc, _ := newTestService(t)
	user, _, _ := svc.Register("13800000060", "小明", "2000-01-01", "123456")

	nick := "大明"
	avatar := false
	in := UpdateProfileInput{Nickname: &nick, AvatarEnabled: &avatar}
	got, err := svc.UpdateProfile(user.ID, in)
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if got.Nickname != "大明" {
		t.Errorf("nickname=%s, want 大明", got.Nickname)
	}
	if got.AvatarEnabled {
		t.Error("avatar_enabled should be false")
	}
	// 未传入的字段应保持原值
	if got.PortraitVisible {
		t.Error("portrait_visible should remain default false")
	}
}

func TestUpdateProfile_AllFields(t *testing.T) {
	svc, _ := newTestService(t)
	user, _, _ := svc.Register("13800000061", "小明", "2000-01-01", "123456")

	url := "http://example.com/a.png"
	pv := true
	dc := true
	in := UpdateProfileInput{
		AvatarURL:        &url,
		PortraitVisible:  &pv,
		DataCollectionOK: &dc,
	}
	got, err := svc.UpdateProfile(user.ID, in)
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if got.AvatarURL != url {
		t.Errorf("avatar_url=%s", got.AvatarURL)
	}
	if !got.PortraitVisible {
		t.Error("portrait_visible should be true")
	}
	if !got.DataCollectionOK {
		t.Error("data_collection_ok should be true")
	}
}

func TestUpdateProfile_EmptyInput_NoChange(t *testing.T) {
	svc, _ := newTestService(t)
	user, _, _ := svc.Register("13800000062", "小明", "2000-01-01", "123456")
	got, err := svc.UpdateProfile(user.ID, UpdateProfileInput{})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if got.Nickname != "小明" {
		t.Errorf("nickname changed unexpectedly: %s", got.Nickname)
	}
}

func TestUpdateProfile_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.UpdateProfile("u_nonexistent", UpdateProfileInput{})
	if err == nil {
		t.Fatal("expected error for not found")
	}
}

// ===== CheckMinorTimeRestriction (AC-16.2) =====

func TestCheckMinorTimeRestriction_MinorAtNight(t *testing.T) {
	svc, _ := newTestService(t)
	birth := time.Now().AddDate(-16, 0, 0).Format("2006-01-02")
	user, _, _ := svc.Register("13800000070", "少年", birth, "123456")
	svc.nowFunc = func() time.Time { return shanghaiTime(2026, 6, 30, 23) }
	if !svc.CheckMinorTimeRestriction(user) {
		t.Error("minor at 23:00 should be restricted")
	}
}

func TestCheckMinorTimeRestriction_MinorAtMidnight(t *testing.T) {
	svc, _ := newTestService(t)
	birth := time.Now().AddDate(-16, 0, 0).Format("2006-01-02")
	user, _, _ := svc.Register("13800000071", "少年", birth, "123456")
	svc.nowFunc = func() time.Time { return shanghaiTime(2026, 6, 30, 2) }
	if !svc.CheckMinorTimeRestriction(user) {
		t.Error("minor at 02:00 should be restricted")
	}
}

func TestCheckMinorTimeRestriction_MinorAtDaytime(t *testing.T) {
	svc, _ := newTestService(t)
	birth := time.Now().AddDate(-16, 0, 0).Format("2006-01-02")
	user, _, _ := svc.Register("13800000072", "少年", birth, "123456")
	svc.nowFunc = func() time.Time { return shanghaiTime(2026, 6, 30, 10) }
	if svc.CheckMinorTimeRestriction(user) {
		t.Error("minor at 10:00 should not be restricted")
	}
}

func TestCheckMinorTimeRestriction_BoundaryHour6(t *testing.T) {
	svc, _ := newTestService(t)
	birth := time.Now().AddDate(-16, 0, 0).Format("2006-01-02")
	user, _, _ := svc.Register("13800000073", "少年", birth, "123456")
	// 06:00 边界：hour=6 不在禁止范围（>=6 且 <22）
	svc.nowFunc = func() time.Time { return shanghaiTime(2026, 6, 30, 6) }
	if svc.CheckMinorTimeRestriction(user) {
		t.Error("minor at 06:00 should not be restricted")
	}
}

func TestCheckMinorTimeRestriction_BoundaryHour22(t *testing.T) {
	svc, _ := newTestService(t)
	birth := time.Now().AddDate(-16, 0, 0).Format("2006-01-02")
	user, _, _ := svc.Register("13800000074", "少年", birth, "123456")
	// 22:00 边界：hour=22 进入禁止范围
	svc.nowFunc = func() time.Time { return shanghaiTime(2026, 6, 30, 22) }
	if !svc.CheckMinorTimeRestriction(user) {
		t.Error("minor at 22:00 should be restricted")
	}
}

func TestCheckMinorTimeRestriction_AdultAlwaysAllowed(t *testing.T) {
	svc, _ := newTestService(t)
	user, _, _ := svc.Register("13800000075", "成年", "2000-01-01", "123456")
	svc.nowFunc = func() time.Time { return shanghaiTime(2026, 6, 30, 23) }
	if svc.CheckMinorTimeRestriction(user) {
		t.Error("adult should never be restricted")
	}
}
