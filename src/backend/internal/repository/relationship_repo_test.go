package repository

import (
	"testing"
	"time"

	"duiyou/backend/internal/model"
)

// ===== RelationshipGradient =====

func TestCreateGradient_Success(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	g := model.NewRelationshipGradient("u_a", "u_b")
	if err := repo.CreateGradient(g); err != nil {
		t.Fatalf("create failed: %v", err)
	}
}

func TestCreateGradient_Duplicate(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	g := model.NewRelationshipGradient("u_a", "u_b")
	_ = repo.CreateGradient(g)
	if err := repo.CreateGradient(g); err != ErrDuplicate {
		t.Errorf("expected ErrDuplicate, got %v", err)
	}
}

func TestFindGradientByUsers_Success(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	g := model.NewRelationshipGradient("u_a", "u_b")
	_ = repo.CreateGradient(g)
	// 顺序无关查询
	got, err := repo.FindGradientByUsers("u_a", "u_b")
	if err != nil {
		t.Fatalf("find failed: %v", err)
	}
	if got.ID != g.ID {
		t.Errorf("id=%s, want %s", got.ID, g.ID)
	}
}

func TestFindGradientByUsers_ReverseOrder(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	g := model.NewRelationshipGradient("u_a", "u_b")
	_ = repo.CreateGradient(g)
	// 反向查询也返回
	got, err := repo.FindGradientByUsers("u_b", "u_a")
	if err != nil {
		t.Fatalf("find reverse failed: %v", err)
	}
	if got.ID != g.ID {
		t.Errorf("id=%s, want %s", got.ID, g.ID)
	}
}

func TestFindGradientByUsers_NotFound(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	_, err := repo.FindGradientByUsers("u_a", "u_b")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestFindGradientByID_Success(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	g := model.NewRelationshipGradient("u_a", "u_b")
	_ = repo.CreateGradient(g)
	got, err := repo.FindGradientByID(g.ID)
	if err != nil {
		t.Fatalf("find failed: %v", err)
	}
	if got.ID != g.ID {
		t.Errorf("id=%s, want %s", got.ID, g.ID)
	}
}

func TestFindGradientByID_NotFound(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	_, err := repo.FindGradientByID("rg_nonexistent")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUpdateGradient_Success(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	g := model.NewRelationshipGradient("u_a", "u_b")
	_ = repo.CreateGradient(g)
	g.ApplyAutoGradient(50, model.GradientDimensions{InteractionFreq: 50})
	if err := repo.UpdateGradient(g); err != nil {
		t.Fatalf("update failed: %v", err)
	}
	got, _ := repo.FindGradientByID(g.ID)
	if got.Score != 50 {
		t.Errorf("score=%v, want 50", got.Score)
	}
}

func TestUpdateGradient_NotFound(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	g := model.NewRelationshipGradient("u_a", "u_b")
	if err := repo.UpdateGradient(g); err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestListGradientsByUser(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	_ = repo.CreateGradient(model.NewRelationshipGradient("u_a", "u_b"))
	_ = repo.CreateGradient(model.NewRelationshipGradient("u_a", "u_c"))
	_ = repo.CreateGradient(model.NewRelationshipGradient("u_b", "u_c"))
	got, err := repo.ListGradientsByUser("u_a")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("len=%d, want 2 (多租户隔离: u_a only sees own relationships)", len(got))
	}
}

// ===== InteractionReminder =====

func TestCreateReminder_Success(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	r := model.NewInteractionReminder("rel_1", model.ReminderTypeFriend7d, "该联系了")
	if err := repo.CreateReminder(r); err != nil {
		t.Fatalf("create failed: %v", err)
	}
}

func TestCreateReminder_Duplicate(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	r := model.NewInteractionReminder("rel_1", model.ReminderTypeFriend7d, "该联系了")
	_ = repo.CreateReminder(r)
	if err := repo.CreateReminder(r); err != ErrDuplicate {
		t.Errorf("expected ErrDuplicate, got %v", err)
	}
}

func TestListRemindersByRelation(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	_ = repo.CreateReminder(model.NewInteractionReminder("rel_1", model.ReminderTypeFriend7d, "msg1"))
	_ = repo.CreateReminder(model.NewInteractionReminder("rel_1", model.ReminderTypeCloseFriend3d, "msg2"))
	_ = repo.CreateReminder(model.NewInteractionReminder("rel_2", model.ReminderTypeFriend7d, "msg3"))
	got, err := repo.ListRemindersByRelation("rel_1")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("len=%d, want 2", len(got))
	}
}

func TestFindRecentReminder_Found(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	r := model.NewInteractionReminder("rel_1", model.ReminderTypeFriend7d, "该联系了")
	_ = repo.CreateReminder(r)
	got, err := repo.FindRecentReminder("rel_1", model.ReminderTypeFriend7d, time.Now().Add(-1*time.Hour))
	if err != nil {
		t.Fatalf("find recent failed: %v", err)
	}
	if got.ID != r.ID {
		t.Errorf("id=%s, want %s", got.ID, r.ID)
	}
}

func TestFindRecentReminder_NotFound_TooOld(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	// 创建一个4天前的提醒（超3天幂等窗口）
	old := &model.InteractionReminder{
		ID:         "ir_old",
		RelationID: "rel_1",
		Type:       model.ReminderTypeFriend7d,
		Content:    "该联系了",
		SentAt:     time.Now().Add(-4 * 24 * time.Hour),
		CreatedAt:  time.Now().Add(-4 * 24 * time.Hour),
	}
	_ = repo.CreateReminder(old)
	// 查询3天内的提醒（4天前的应找不到）
	_, err := repo.FindRecentReminder("rel_1", model.ReminderTypeFriend7d, time.Now().Add(-3*24*time.Hour))
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound (超窗口), got %v", err)
	}
}

func TestFindRecentReminder_NotFound_TypeMismatch(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	_ = repo.CreateReminder(model.NewInteractionReminder("rel_1", model.ReminderTypeFriend7d, "msg"))
	// 不同类型应找不到
	_, err := repo.FindRecentReminder("rel_1", model.ReminderTypeCloseFriend3d, time.Now().Add(-1*time.Hour))
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound (type mismatch), got %v", err)
	}
}

// ===== ReminderSettings =====

func TestCreateReminderSettings_Success(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	s := model.NewReminderSettings("u_a")
	if err := repo.CreateReminderSettings(s); err != nil {
		t.Fatalf("create failed: %v", err)
	}
}

func TestCreateReminderSettings_Duplicate(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	s := model.NewReminderSettings("u_a")
	_ = repo.CreateReminderSettings(s)
	if err := repo.CreateReminderSettings(s); err != ErrDuplicate {
		t.Errorf("expected ErrDuplicate, got %v", err)
	}
}

func TestFindReminderSettings_Success(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	s := model.NewReminderSettings("u_a")
	_ = repo.CreateReminderSettings(s)
	got, err := repo.FindReminderSettings("u_a")
	if err != nil {
		t.Fatalf("find failed: %v", err)
	}
	if got.UserID != "u_a" {
		t.Errorf("user_id=%s, want u_a", got.UserID)
	}
}

func TestFindReminderSettings_NotFound(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	_, err := repo.FindReminderSettings("u_nobody")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUpdateReminderSettings_Success(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	s := model.NewReminderSettings("u_a")
	_ = repo.CreateReminderSettings(s)
	s.Enabled = false
	if err := repo.UpdateReminderSettings(s); err != nil {
		t.Fatalf("update failed: %v", err)
	}
	got, _ := repo.FindReminderSettings("u_a")
	if got.Enabled {
		t.Error("enabled should be false after update")
	}
}

func TestUpdateReminderSettings_NotFound(t *testing.T) {
	repo := NewMemoryRelationshipRepo()
	s := model.NewReminderSettings("u_a")
	if err := repo.UpdateReminderSettings(s); err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// ===== 隔离测试：不同 repo 实例互不影响 =====

func TestMemoryRelationshipRepo_Isolation(t *testing.T) {
	repo1 := NewMemoryRelationshipRepo()
	repo2 := NewMemoryRelationshipRepo()
	_ = repo1.CreateGradient(model.NewRelationshipGradient("u_a", "u_b"))
	// repo2 不应有数据
	_, err := repo2.FindGradientByUsers("u_a", "u_b")
	if err != ErrNotFound {
		t.Errorf("repo2 should be isolated, got %v", err)
	}
}
