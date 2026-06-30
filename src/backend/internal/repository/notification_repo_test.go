package repository

import (
	"testing"
	"time"

	"duiyou/backend/internal/model"
)

// nowBase 测试基准时间
var nowBase = time.Date(2026, 6, 27, 12, 0, 0, 0, time.UTC)

func mkNotif(userID, typ, title, relatedID string, created time.Time) *model.Notification {
	return model.NewNotification(userID, typ, title, "body", relatedID, created)
}

// ===== Notification Create/Find =====

func TestNotificationRepo_CreateAndFind(t *testing.T) {
	r := NewMemoryNotificationRepo()
	n := mkNotif("u_1", model.NotificationTypeMessage, "t1", "msg_1", nowBase)
	if err := r.Create(n); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := r.FindByID(n.ID)
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if got.UserID != "u_1" || got.Title != "t1" {
		t.Errorf("mismatch: %+v", got)
	}
}

func TestNotificationRepo_FindByID_NotFound(t *testing.T) {
	r := NewMemoryNotificationRepo()
	if _, err := r.FindByID("n_none"); err != ErrNotFound {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

// ===== ListByUserID =====

func TestNotificationRepo_List_FilterByType(t *testing.T) {
	r := NewMemoryNotificationRepo()
	r.Create(mkNotif("u_1", model.NotificationTypeMessage, "m1", "", nowBase))
	r.Create(mkNotif("u_1", model.NotificationTypeMatch, "m2", "", nowBase.Add(-time.Minute)))
	r.Create(mkNotif("u_1", model.NotificationTypeSystem, "m3", "", nowBase.Add(-2*time.Minute)))
	r.Create(mkNotif("u_2", model.NotificationTypeMessage, "other", "", nowBase)) // 其他用户

	got, err := r.ListByUserID("u_1", "message", 10, 0, nowBase)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 message, got %d", len(got))
	}
	if got[0].Title != "m1" {
		t.Errorf("title=%s", got[0].Title)
	}
}

func TestNotificationRepo_List_AllTypes(t *testing.T) {
	r := NewMemoryNotificationRepo()
	r.Create(mkNotif("u_1", model.NotificationTypeMessage, "m1", "", nowBase))
	r.Create(mkNotif("u_1", model.NotificationTypeSystem, "s1", "", nowBase.Add(-time.Minute)))

	got, err := r.ListByUserID("u_1", "all", 10, 0, nowBase)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2, got %d", len(got))
	}
}

func TestNotificationRepo_List_OrderedDescByTime(t *testing.T) {
	r := NewMemoryNotificationRepo()
	r.Create(mkNotif("u_1", model.NotificationTypeSystem, "old", "", nowBase.Add(-2*time.Minute)))
	r.Create(mkNotif("u_1", model.NotificationTypeSystem, "new", "", nowBase))

	got, _ := r.ListByUserID("u_1", "all", 10, 0, nowBase)
	if len(got) != 2 || got[0].Title != "new" {
		t.Errorf("want new first, got %+v", got)
	}
}

func TestNotificationRepo_List_FiltersExpired(t *testing.T) {
	r := NewMemoryNotificationRepo()
	// 31天前创建 -> 已过期（AC-36.4）
	r.Create(mkNotif("u_1", model.NotificationTypeSystem, "expired", "", nowBase.Add(-31*24*time.Hour)))
	// 当天创建 -> 未过期
	r.Create(mkNotif("u_1", model.NotificationTypeSystem, "valid", "", nowBase))

	got, _ := r.ListByUserID("u_1", "all", 10, 0, nowBase)
	if len(got) != 1 {
		t.Fatalf("want 1 (expired filtered), got %d", len(got))
	}
	if got[0].Title != "valid" {
		t.Errorf("want valid, got %s", got[0].Title)
	}
}

func TestNotificationRepo_List_MultiTenantIsolation(t *testing.T) {
	r := NewMemoryNotificationRepo()
	r.Create(mkNotif("u_1", model.NotificationTypeSystem, "alice", "", nowBase))
	r.Create(mkNotif("u_2", model.NotificationTypeSystem, "bob", "", nowBase))

	got, _ := r.ListByUserID("u_1", "all", 10, 0, nowBase)
	if len(got) != 1 || got[0].UserID != "u_1" {
		t.Errorf("multi-tenant leak: %+v", got)
	}
}

func TestNotificationRepo_List_Pagination(t *testing.T) {
	r := NewMemoryNotificationRepo()
	for i := 0; i < 5; i++ {
		r.Create(mkNotif("u_1", model.NotificationTypeSystem, "n", "", nowBase.Add(time.Duration(i)*time.Minute)))
	}
	// limit=2, offset=1 -> 第2、3条（按倒序）
	got, _ := r.ListByUserID("u_1", "all", 2, 1, nowBase)
	if len(got) != 2 {
		t.Fatalf("want 2, got %d", len(got))
	}
}

// ===== MarkRead / MarkAllRead / CountUnread =====

func TestNotificationRepo_MarkRead_Success(t *testing.T) {
	r := NewMemoryNotificationRepo()
	n := mkNotif("u_1", model.NotificationTypeMessage, "t", "", nowBase)
	r.Create(n)
	if err := r.MarkRead("u_1", n.ID); err != nil {
		t.Fatalf("markread: %v", err)
	}
	got, _ := r.FindByID(n.ID)
	if !got.IsRead {
		t.Error("should be read")
	}
}

func TestNotificationRepo_MarkRead_MultiTenantReject(t *testing.T) {
	r := NewMemoryNotificationRepo()
	n := mkNotif("u_1", model.NotificationTypeMessage, "t", "", nowBase)
	r.Create(n)
	// u_2 试图标记 u_1 的通知 -> NotFound（不泄露存在性，硬规则#12）
	if err := r.MarkRead("u_2", n.ID); err != ErrNotFound {
		t.Errorf("want ErrNotFound for cross-tenant, got %v", err)
	}
}

func TestNotificationRepo_MarkRead_NotFound(t *testing.T) {
	r := NewMemoryNotificationRepo()
	if err := r.MarkRead("u_1", "n_none"); err != ErrNotFound {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestNotificationRepo_MarkAllRead(t *testing.T) {
	r := NewMemoryNotificationRepo()
	r.Create(mkNotif("u_1", model.NotificationTypeMessage, "a", "", nowBase))
	r.Create(mkNotif("u_1", model.NotificationTypeSystem, "b", "", nowBase.Add(-time.Minute)))
	r.Create(mkNotif("u_2", model.NotificationTypeMessage, "c", "", nowBase)) // 其他用户

	if err := r.MarkAllRead("u_1"); err != nil {
		t.Fatalf("markallread: %v", err)
	}
	if got, _ := r.CountUnread("u_1", nowBase); got != 0 {
		t.Errorf("u_1 unread=%d, want 0", got)
	}
	// u_2 的通知不受影响
	if got, _ := r.CountUnread("u_2", nowBase); got != 1 {
		t.Errorf("u_2 unread=%d, want 1", got)
	}
}

func TestNotificationRepo_CountUnread_FiltersExpired(t *testing.T) {
	r := NewMemoryNotificationRepo()
	r.Create(mkNotif("u_1", model.NotificationTypeSystem, "expired-unread", "", nowBase.Add(-31*24*time.Hour)))
	r.Create(mkNotif("u_1", model.NotificationTypeSystem, "valid-unread", "", nowBase))
	// 未过期未读 = 1（过期未读不计）
	if got, _ := r.CountUnread("u_1", nowBase); got != 1 {
		t.Errorf("unread=%d, want 1 (expired excluded)", got)
	}
}

// ===== Preference =====

func TestNotificationRepo_PreferenceCRUD(t *testing.T) {
	r := NewMemoryNotificationRepo()
	if _, err := r.FindPreferenceByUserID("u_1"); err != ErrNotFound {
		t.Errorf("want ErrNotFound, got %v", err)
	}
	p := model.NewNotificationPreference("u_1")
	if err := r.CreatePreference(p); err != nil {
		t.Fatalf("create pref: %v", err)
	}
	got, err := r.FindPreferenceByUserID("u_1")
	if err != nil {
		t.Fatalf("find pref: %v", err)
	}
	if got.UserID != "u_1" {
		t.Errorf("user_id=%s", got.UserID)
	}
	got.MessageNotify = false
	if err := r.UpdatePreference(got); err != nil {
		t.Fatalf("update pref: %v", err)
	}
	got2, _ := r.FindPreferenceByUserID("u_1")
	if got2.MessageNotify {
		t.Error("message_notify should be false after update")
	}
}

func TestNotificationRepo_CreatePreference_Duplicate(t *testing.T) {
	r := NewMemoryNotificationRepo()
	p := model.NewNotificationPreference("u_1")
	r.CreatePreference(p)
	if err := r.CreatePreference(model.NewNotificationPreference("u_1")); err != ErrDuplicate {
		t.Errorf("want ErrDuplicate, got %v", err)
	}
}

func TestNotificationRepo_UpdatePreference_NotFound(t *testing.T) {
	r := NewMemoryNotificationRepo()
	if err := r.UpdatePreference(model.NewNotificationPreference("u_none")); err != ErrNotFound {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

// ===== PushToken 幂等 =====

func TestNotificationRepo_CreatePushToken_Success(t *testing.T) {
	r := NewMemoryNotificationRepo()
	pt := model.NewPushToken("u_1", "tok_1", model.PushPlatformIOS, nowBase)
	if err := r.CreatePushToken(pt, "idem_1"); err != nil {
		t.Fatalf("create: %v", err)
	}
}

func TestNotificationRepo_CreatePushToken_DuplicateToken(t *testing.T) {
	r := NewMemoryNotificationRepo()
	pt1 := model.NewPushToken("u_1", "tok_same", model.PushPlatformIOS, nowBase)
	r.CreatePushToken(pt1, "idem_1")
	// 同 (userID, token) 重复创建 -> ErrDuplicate（硬规则#45 业务幂等）
	pt2 := model.NewPushToken("u_1", "tok_same", model.PushPlatformAndroid, nowBase)
	if err := r.CreatePushToken(pt2, "idem_2"); err != ErrDuplicate {
		t.Errorf("duplicate token should return ErrDuplicate, got %v", err)
	}
}

func TestNotificationRepo_CreatePushToken_DuplicateIdempKey(t *testing.T) {
	r := NewMemoryNotificationRepo()
	pt1 := model.NewPushToken("u_1", "tok_1", model.PushPlatformIOS, nowBase)
	r.CreatePushToken(pt1, "idem_same")
	// 同 idempotencyKey 重复 -> ErrDuplicate（硬规则#45 中间件级幂等）
	pt2 := model.NewPushToken("u_1", "tok_2", model.PushPlatformIOS, nowBase)
	if err := r.CreatePushToken(pt2, "idem_same"); err != ErrDuplicate {
		t.Errorf("duplicate idempkey should return ErrDuplicate, got %v", err)
	}
}

func TestNotificationRepo_FindPushTokenByUserAndToken(t *testing.T) {
	r := NewMemoryNotificationRepo()
	pt := model.NewPushToken("u_1", "tok_1", model.PushPlatformIOS, nowBase)
	r.CreatePushToken(pt, "idem_1")
	got, err := r.FindPushTokenByUserAndToken("u_1", "tok_1")
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if got.ID != pt.ID {
		t.Errorf("id mismatch: %s vs %s", got.ID, pt.ID)
	}
	if _, err := r.FindPushTokenByUserAndToken("u_1", "tok_none"); err != ErrNotFound {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestNotificationRepo_FindPushTokenByIdempotencyKey(t *testing.T) {
	r := NewMemoryNotificationRepo()
	pt := model.NewPushToken("u_1", "tok_1", model.PushPlatformIOS, nowBase)
	r.CreatePushToken(pt, "idem_1")
	got, err := r.FindPushTokenByIdempotencyKey("idem_1")
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if got.ID != pt.ID {
		t.Errorf("id mismatch")
	}
}
