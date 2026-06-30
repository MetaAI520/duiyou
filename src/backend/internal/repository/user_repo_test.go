package repository

import (
	"testing"
	"time"

	"duiyou/backend/internal/model"
)

func newTestUser(phone, nickname string, birth time.Time) *model.User {
	return model.NewUser(phone, nickname, birth)
}

func TestMemoryUserRepo_Create_Success(t *testing.T) {
	repo := NewMemoryUserRepo()
	u := newTestUser("hash-1", "小明", time.Now().AddDate(-25, 0, 0))
	if err := repo.Create(u); err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if u.ID == "" {
		t.Error("id should be set by model")
	}
}

func TestMemoryUserRepo_Create_DuplicatePhone(t *testing.T) {
	repo := NewMemoryUserRepo()
	u := newTestUser("hash-dup", "小明", time.Now().AddDate(-25, 0, 0))
	if err := repo.Create(u); err != nil {
		t.Fatalf("first create failed: %v", err)
	}
	u2 := newTestUser("hash-dup", "另一个", time.Now().AddDate(-30, 0, 0))
	if err := repo.Create(u2); err != ErrDuplicate {
		t.Errorf("expected ErrDuplicate, got %v", err)
	}
}

func TestMemoryUserRepo_FindByID_Found(t *testing.T) {
	repo := NewMemoryUserRepo()
	u := newTestUser("hash-2", "小红", time.Now().AddDate(-22, 0, 0))
	_ = repo.Create(u)

	got, err := repo.FindByID(u.ID)
	if err != nil {
		t.Fatalf("find by id failed: %v", err)
	}
	if got.ID != u.ID || got.Nickname != "小红" {
		t.Errorf("returned user mismatch: %+v", got)
	}
}

func TestMemoryUserRepo_FindByID_NotFound(t *testing.T) {
	repo := NewMemoryUserRepo()
	_, err := repo.FindByID("u_nonexistent")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryUserRepo_FindByPhone_Found(t *testing.T) {
	repo := NewMemoryUserRepo()
	u := newTestUser("hash-3", "小刚", time.Now().AddDate(-28, 0, 0))
	_ = repo.Create(u)

	got, err := repo.FindByPhone("hash-3")
	if err != nil {
		t.Fatalf("find by phone failed: %v", err)
	}
	if got.ID != u.ID {
		t.Errorf("returned user id=%s, want %s", got.ID, u.ID)
	}
}

func TestMemoryUserRepo_FindByPhone_NotFound(t *testing.T) {
	repo := NewMemoryUserRepo()
	_, err := repo.FindByPhone("hash-missing")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryUserRepo_Update_Success(t *testing.T) {
	repo := NewMemoryUserRepo()
	u := newTestUser("hash-4", "小华", time.Now().AddDate(-26, 0, 0))
	_ = repo.Create(u)

	u.Nickname = "华仔"
	u.AvatarEnabled = false
	if err := repo.Update(u); err != nil {
		t.Fatalf("update failed: %v", err)
	}
	got, _ := repo.FindByID(u.ID)
	if got.Nickname != "华仔" {
		t.Errorf("nickname=%s, want 华仔", got.Nickname)
	}
	if got.AvatarEnabled {
		t.Error("avatar_enabled should be false after update")
	}
}

func TestMemoryUserRepo_Update_NotFound(t *testing.T) {
	repo := NewMemoryUserRepo()
	u := newTestUser("hash-5", "路人", time.Now().AddDate(-20, 0, 0))
	// 未 Create 直接 Update
	if err := repo.Update(u); err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryUserRepo_Isolation_BetweenInstances(t *testing.T) {
	repo1 := NewMemoryUserRepo()
	repo2 := NewMemoryUserRepo()
	u := newTestUser("hash-iso", "隔离测试", time.Now().AddDate(-25, 0, 0))
	_ = repo1.Create(u)

	if _, err := repo2.FindByID(u.ID); err != ErrNotFound {
		t.Error("repo instances should be isolated (multi-tenant data isolation)")
	}
}
