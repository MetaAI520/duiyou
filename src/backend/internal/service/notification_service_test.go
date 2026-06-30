package service

import (
	"testing"
	"time"

	"duiyou/backend/internal/model"
	"duiyou/backend/internal/repository"
)

// newNotifTestService 构建测试用 NotificationService。
// nowFunc 固定为 2026-06-27 12:00 UTC（非免打扰时段），便于创建通知测试。
func newNotifTestService(t *testing.T) (*NotificationService, *repository.MemoryNotificationRepo, *repository.MemoryUserRepo, *model.User) {
	t.Helper()
	userRepo := repository.NewMemoryUserRepo()
	notifRepo := repository.NewMemoryNotificationRepo()
	svc := NewNotificationService(notifRepo, userRepo)
	svc.SetNowFunc(func() time.Time { return time.Date(2026, 6, 27, 12, 0, 0, 0, time.UTC) })
	user := model.NewUser("hash_alice", "爱丽丝", time.Now().AddDate(-25, 0, 0))
	if err := userRepo.Create(user); err != nil {
		t.Fatalf("create test user failed: %v", err)
	}
	return svc, notifRepo, userRepo, user
}

// newNotifTestServiceAt 构建指定时间的测试 service（用于免打扰测试）。
func newNotifTestServiceAt(t *testing.T, at time.Time) (*NotificationService, *repository.MemoryNotificationRepo, *repository.MemoryUserRepo, *model.User) {
	t.Helper()
	userRepo := repository.NewMemoryUserRepo()
	notifRepo := repository.NewMemoryNotificationRepo()
	svc := NewNotificationService(notifRepo, userRepo)
	svc.SetNowFunc(func() time.Time { return at })
	user := model.NewUser("hash_alice", "爱丽丝", time.Now().AddDate(-25, 0, 0))
	if err := userRepo.Create(user); err != nil {
		t.Fatalf("create test user failed: %v", err)
	}
	return svc, notifRepo, userRepo, user
}

// ===== CreateNotification =====

func TestCreateNotification_Success(t *testing.T) {
	svc, notifRepo, _, user := newNotifTestService(t)
	n, err := svc.CreateNotification(user.ID, model.NotificationTypeMessage, "新消息", "小明给你发了一条消息", "msg_1")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if n == nil || n.UserID != user.ID || n.Body != "小明给你发了一条消息" {
		t.Fatalf("unexpected: %+v", n)
	}
	// 验证已持久化
	got, _ := notifRepo.FindByID(n.ID)
	if got == nil {
		t.Error("notification should be persisted")
	}
}

func TestCreateNotification_TypeDisabled_ReturnsNil(t *testing.T) {
	svc, notifRepo, _, user := newNotifTestService(t)
	// 关闭 message 通知
	pref := model.NewNotificationPreference(user.ID)
	pref.MessageNotify = false
	svc.UpdatePreference(user.ID, UpdatePreferenceInput{MessageNotify: boolPtr(false)})

	n, err := svc.CreateNotification(user.ID, model.NotificationTypeMessage, "t", "b", "")
	if err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
	if n != nil {
		t.Error("disabled type should return nil notification (filtered)")
	}
	// 验证未持久化
	list, _, _ := svc.ListNotifications(user.ID, "all", 10, 0)
	if len(list) != 0 {
		t.Errorf("no notification should be stored, got %d", len(list))
	}
	_ = notifRepo
	_ = pref
}

func TestCreateNotification_DoNotDisturb_StillCreatesRecord(t *testing.T) {
	// 23:00 处于免打扰时段（AC-35.3）
	svc, notifRepo, _, user := newNotifTestServiceAt(t, time.Date(2026, 6, 27, 23, 0, 0, 0, time.UTC))
	n, err := svc.CreateNotification(user.ID, model.NotificationTypeMessage, "t", "b", "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if n == nil {
		t.Fatal("record should still be created during DND (AC-35.3)")
	}
	// 验证已持久化（免打扰仅影响推送，不影响记录）
	got, _ := notifRepo.FindByID(n.ID)
	if got == nil {
		t.Error("record should be persisted even during DND")
	}
	// 但 ShouldPush 应返回 false
	pref, _ := svc.GetPreference(user.ID)
	if svc.ShouldPush(n, pref) {
		t.Error("ShouldPush should be false during DND")
	}
}

func TestCreateNotification_InvalidType(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	_, err := svc.CreateNotification(user.ID, "unknown", "t", "b", "")
	assertAPIErrCode(t, err, "VALIDATION_ERROR")
}

func TestCreateNotification_UserNotFound(t *testing.T) {
	svc, _, _, _ := newNotifTestService(t)
	_, err := svc.CreateNotification("u_nonexistent", model.NotificationTypeMessage, "t", "b", "")
	assertAPIErrCode(t, err, "NOT_FOUND")
}

// ===== ShouldPush =====

func TestShouldPush(t *testing.T) {
	svc, _, _, user := newNotifTestService(t) // 12:00 非DND
	pref := model.NewNotificationPreference(user.ID)
	n := model.NewNotification(user.ID, model.NotificationTypeMessage, "t", "b", "", svc.nowFunc())
	if !svc.ShouldPush(n, pref) {
		t.Error("enabled + non-DND should push")
	}
	pref.MessageNotify = false
	if svc.ShouldPush(n, pref) {
		t.Error("disabled type should not push")
	}
}

func TestShouldPush_DND(t *testing.T) {
	svc, _, _, user := newNotifTestServiceAt(t, time.Date(2026, 6, 27, 23, 0, 0, 0, time.UTC))
	pref := model.NewNotificationPreference(user.ID) // 22:00-08:00
	n := model.NewNotification(user.ID, model.NotificationTypeMessage, "t", "b", "", svc.nowFunc())
	if svc.ShouldPush(n, pref) {
		t.Error("DND 23:00 should not push")
	}
}

// ===== ListNotifications =====

func TestListNotifications_ReturnsWithUnread(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	svc.CreateNotification(user.ID, model.NotificationTypeMessage, "m1", "b1", "")
	svc.CreateNotification(user.ID, model.NotificationTypeSystem, "s1", "b2", "")

	list, unread, err := svc.ListNotifications(user.ID, "all", 10, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("len=%d, want 2", len(list))
	}
	if unread != 2 {
		t.Errorf("unread=%d, want 2", unread)
	}
}

func TestListNotifications_FilterByType(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	svc.CreateNotification(user.ID, model.NotificationTypeMessage, "m1", "b1", "")
	svc.CreateNotification(user.ID, model.NotificationTypeSystem, "s1", "b2", "")

	list, _, _ := svc.ListNotifications(user.ID, "message", 10, 0)
	if len(list) != 1 || list[0].Type != "message" {
		t.Errorf("filter message failed: %+v", list)
	}
}

func TestListNotifications_InvalidFilterType(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	_, _, err := svc.ListNotifications(user.ID, "unknown", 10, 0)
	assertAPIErrCode(t, err, "VALIDATION_ERROR")
}

func TestListNotifications_DefaultsWhenZero(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	svc.CreateNotification(user.ID, model.NotificationTypeSystem, "s1", "b1", "")
	// limit=0, offset=0 -> 应使用默认值（limit=20）
	list, _, err := svc.ListNotifications(user.ID, "all", 0, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("default limit should return 1, got %d", len(list))
	}
}

// ===== MarkRead / MarkAllRead =====

func TestNotifMarkRead_Success(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	n, _ := svc.CreateNotification(user.ID, model.NotificationTypeMessage, "t", "b", "msg_1")
	if err := svc.MarkRead(user.ID, n.ID); err != nil {
		t.Fatalf("markread: %v", err)
	}
	list, unread, _ := svc.ListNotifications(user.ID, "all", 10, 0)
	if unread != 0 {
		t.Errorf("unread=%d, want 0", unread)
	}
	if list[0].IsRead != true {
		t.Error("should be read")
	}
}

func TestNotifMarkRead_NotFound(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	err := svc.MarkRead(user.ID, "n_none")
	assertAPIErrCode(t, err, "NOT_FOUND")
}

func TestNotifMarkRead_CrossTenant(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	n, _ := svc.CreateNotification(user.ID, model.NotificationTypeMessage, "t", "b", "")
	// 另一用户尝试标记 -> NOT_FOUND（多租户硬规则#12）
	err := svc.MarkRead("u_other", n.ID)
	assertAPIErrCode(t, err, "NOT_FOUND")
}

func TestMarkAllRead_Success(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	svc.CreateNotification(user.ID, model.NotificationTypeMessage, "m1", "b1", "")
	svc.CreateNotification(user.ID, model.NotificationTypeSystem, "s1", "b2", "")
	if err := svc.MarkAllRead(user.ID); err != nil {
		t.Fatalf("markallread: %v", err)
	}
	_, unread, _ := svc.ListNotifications(user.ID, "all", 10, 0)
	if unread != 0 {
		t.Errorf("unread=%d, want 0", unread)
	}
}

// ===== GetPreference =====

func TestGetPreference_DefaultWhenAbsent(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	pref, err := svc.GetPreference(user.ID)
	if err != nil {
		t.Fatalf("get pref: %v", err)
	}
	if pref == nil {
		t.Fatal("should return default preference, not nil")
	}
	if !pref.MessageNotify || pref.DoNotDisturbStart != model.DefaultDNDStart {
		t.Errorf("default pref mismatch: %+v", pref)
	}
}

func TestGetPreference_Existing(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	// 创建自定义偏好
	in := UpdatePreferenceInput{MessageNotify: boolPtr(false)}
	svc.UpdatePreference(user.ID, in)
	pref, _ := svc.GetPreference(user.ID)
	if pref.MessageNotify {
		t.Error("message_notify should be false")
	}
}

// ===== UpdatePreference =====

func TestUpdatePreference_CreatesWhenAbsent(t *testing.T) {
	svc, notifRepo, _, user := newNotifTestService(t)
	in := UpdatePreferenceInput{
		MessageNotify:       boolPtr(false),
		DoNotDisturbStart: strPtr("23:00"),
		DoNotDisturbEnd:   strPtr("07:00"),
	}
	pref, err := svc.UpdatePreference(user.ID, in)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if pref.MessageNotify {
		t.Error("message_notify should be false")
	}
	if pref.DoNotDisturbStart != "23:00" {
		t.Errorf("dnd start=%s", pref.DoNotDisturbStart)
	}
	// 验证已持久化
	got, _ := notifRepo.FindPreferenceByUserID(user.ID)
	if got == nil {
		t.Error("preference should be persisted")
	}
}

func TestUpdatePreference_PartialUpdate(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	// 先创建
	svc.UpdatePreference(user.ID, UpdatePreferenceInput{MatchNotify: boolPtr(false)})
	// 部分更新：只改 SystemNotify，MatchNotify 应保持 false
	svc.UpdatePreference(user.ID, UpdatePreferenceInput{SystemNotify: boolPtr(false)})
	pref, _ := svc.GetPreference(user.ID)
	if pref.MatchNotify {
		t.Error("match_notify should remain false")
	}
	if pref.SystemNotify {
		t.Error("system_notify should be false")
	}
	if !pref.MessageNotify {
		t.Error("message_notify should remain true (default)")
	}
}

func TestUpdatePreference_InvalidDNDFormat(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	in := UpdatePreferenceInput{DoNotDisturbStart: strPtr("invalid")}
	_, err := svc.UpdatePreference(user.ID, in)
	assertAPIErrCode(t, err, "VALIDATION_ERROR")
}

func TestUpdatePreference_UserNotFound(t *testing.T) {
	svc, _, _, _ := newNotifTestService(t)
	_, err := svc.UpdatePreference("u_nonexistent", UpdatePreferenceInput{MessageNotify: boolPtr(false)})
	assertAPIErrCode(t, err, "NOT_FOUND")
}

// ===== RegisterPushToken =====

func TestRegisterPushToken_Success(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	pt, err := svc.RegisterPushToken(user.ID, "tok_1", model.PushPlatformIOS, "idem_1")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if pt == nil || pt.Token != "tok_1" {
		t.Fatalf("unexpected: %+v", pt)
	}
}

func TestRegisterPushToken_IdempotentByToken(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	pt1, _ := svc.RegisterPushToken(user.ID, "tok_same", model.PushPlatformIOS, "idem_1")
	// 同 token 不同幂等键 -> 返回原 token（业务幂等，硬规则#45）
	pt2, err := svc.RegisterPushToken(user.ID, "tok_same", model.PushPlatformAndroid, "idem_2")
	if err != nil {
		t.Fatalf("idempotent: %v", err)
	}
	if pt1.ID != pt2.ID {
		t.Errorf("same token should return same PushToken. id1=%s id2=%s", pt1.ID, pt2.ID)
	}
}

func TestRegisterPushToken_IdempotentByKey(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	pt1, _ := svc.RegisterPushToken(user.ID, "tok_1", model.PushPlatformIOS, "idem_same")
	// 同幂等键不同 token -> 返回原 token（中间件级幂等）
	pt2, err := svc.RegisterPushToken(user.ID, "tok_2", model.PushPlatformIOS, "idem_same")
	if err != nil {
		t.Fatalf("idempotent: %v", err)
	}
	if pt1.ID != pt2.ID {
		t.Errorf("same idempkey should return same PushToken")
	}
}

func TestRegisterPushToken_MissingIdempKey(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	_, err := svc.RegisterPushToken(user.ID, "tok_1", model.PushPlatformIOS, "")
	assertAPIErrCode(t, err, "INVALID_IDEMPOTENCY_KEY")
}

func TestRegisterPushToken_InvalidPlatform(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	_, err := svc.RegisterPushToken(user.ID, "tok_1", "web", "idem_1")
	assertAPIErrCode(t, err, "VALIDATION_ERROR")
}

func TestRegisterPushToken_EmptyToken(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	_, err := svc.RegisterPushToken(user.ID, "", model.PushPlatformIOS, "idem_1")
	assertAPIErrCode(t, err, "VALIDATION_ERROR")
}

func TestRegisterPushToken_UserNotFound(t *testing.T) {
	svc, _, _, _ := newNotifTestService(t)
	_, err := svc.RegisterPushToken("u_nonexistent", "tok_1", model.PushPlatformIOS, "idem_1")
	assertAPIErrCode(t, err, "NOT_FOUND")
}

// ===== AggregateNotifications =====

func TestAggregateNotifications_SameTypeWithin5Min(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	base := svc.nowFunc()
	// 3条 interaction 通知，5分钟内 -> 聚合为1条
	svc.createAt(base, user.ID, model.NotificationTypeInteraction, "点赞", "i1")
	svc.createAt(base.Add(2*time.Minute), user.ID, model.NotificationTypeInteraction, "点赞", "i2")
	svc.createAt(base.Add(4*time.Minute), user.ID, model.NotificationTypeInteraction, "点赞", "i3")

	agg, err := svc.AggregateNotifications(user.ID, base.Add(-time.Minute))
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}
	if len(agg) != 1 {
		t.Fatalf("want 1 aggregated group, got %d", len(agg))
	}
	if agg[0].Count != 3 {
		t.Errorf("count=%d, want 3", agg[0].Count)
	}
}

func TestAggregateNotifications_SplitAcross5Min(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	base := svc.nowFunc()
	// 第一组：2条在5分钟内
	svc.createAt(base, user.ID, model.NotificationTypeInteraction, "点赞", "i1")
	svc.createAt(base.Add(2*time.Minute), user.ID, model.NotificationTypeInteraction, "点赞", "i2")
	// 第二组：6分钟后（超出窗口）
	svc.createAt(base.Add(6*time.Minute), user.ID, model.NotificationTypeInteraction, "点赞", "i3")

	agg, _ := svc.AggregateNotifications(user.ID, base.Add(-time.Minute))
	if len(agg) != 2 {
		t.Fatalf("want 2 groups (5min split), got %d", len(agg))
	}
	total := agg[0].Count + agg[1].Count
	if total != 3 {
		t.Errorf("total count=%d, want 3", total)
	}
}

func TestAggregateNotifications_ByType(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	base := svc.nowFunc()
	svc.createAt(base, user.ID, model.NotificationTypeInteraction, "点赞", "i1")
	svc.createAt(base.Add(time.Minute), user.ID, model.NotificationTypeMessage, "消息", "m1")

	agg, _ := svc.AggregateNotifications(user.ID, base.Add(-time.Minute))
	// 不同类型不聚合
	if len(agg) != 2 {
		t.Fatalf("want 2 groups by type, got %d", len(agg))
	}
}

func TestAggregateNotifications_MultiTenantIsolation(t *testing.T) {
	svc, _, _, user := newNotifTestService(t)
	base := svc.nowFunc()
	svc.createAt(base, user.ID, model.NotificationTypeInteraction, "alice", "i1")
	// 另一用户的通知（不应出现）
	svc.createAt(base, "u_other", model.NotificationTypeInteraction, "bob", "i2")

	agg, _ := svc.AggregateNotifications(user.ID, base.Add(-time.Minute))
	for _, a := range agg {
		if a.Type == "" {
			t.Error("aggregated type should not be empty")
		}
	}
	// 只有 user 的1条
	total := 0
	for _, a := range agg {
		total += a.Count
	}
	if total != 1 {
		t.Errorf("total=%d, want 1 (multi-tenant)", total)
	}
}

// ===== 辅助 =====

// createAt 在指定时间创建通知（绕过 nowFunc，用于聚合测试）。
func (s *NotificationService) createAt(at time.Time, userID, typ, title, relatedID string) {
	orig := s.nowFunc
	s.nowFunc = func() time.Time { return at }
	defer func() { s.nowFunc = orig }()
	_, _ = s.CreateNotification(userID, typ, title, "body", relatedID)
}

func boolPtr(b bool) *bool       { return &b }
func strPtr(s string) *string    { return &s }
