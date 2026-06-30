package repository

import (
	"testing"

	"duiyou/backend/internal/model"
)

func newTestConversation(userA, userB, convType string) *model.Conversation {
	return model.NewConversation(userA, userB, convType)
}

func newTestMessage(convID, senderID, content string) *model.Message {
	return model.NewMessage(convID, senderID, model.SenderTypeHuman, content, model.ContentTypeText)
}

// ===== CreateConversation =====

func TestMemoryChatRepo_CreateConversation_Success(t *testing.T) {
	repo := NewMemoryChatRepo()
	c := newTestConversation("u_a", "u_b", model.ConversationTypeDirect)
	if err := repo.CreateConversation(c); err != nil {
		t.Fatalf("create failed: %v", err)
	}
}

func TestMemoryChatRepo_CreateConversation_Duplicate(t *testing.T) {
	repo := NewMemoryChatRepo()
	c := newTestConversation("u_a", "u_b", model.ConversationTypeDirect)
	_ = repo.CreateConversation(c)
	// 同一对象再创建应失败
	if err := repo.CreateConversation(c); err != ErrDuplicate {
		t.Errorf("expected ErrDuplicate, got %v", err)
	}
}

// ===== FindConversation =====

func TestMemoryChatRepo_FindConversation_Found(t *testing.T) {
	repo := NewMemoryChatRepo()
	c := newTestConversation("u_a", "u_b", model.ConversationTypeDirect)
	_ = repo.CreateConversation(c)
	got, err := repo.FindConversation(c.ID)
	if err != nil {
		t.Fatalf("find failed: %v", err)
	}
	if got.ID != c.ID {
		t.Errorf("id=%s, want %s", got.ID, c.ID)
	}
}

func TestMemoryChatRepo_FindConversation_NotFound(t *testing.T) {
	repo := NewMemoryChatRepo()
	_, err := repo.FindConversation("c_nonexistent")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// 修改返回的拷贝不应影响存储（深拷贝验证）
func TestMemoryChatRepo_FindConversation_ReturnsCopy(t *testing.T) {
	repo := NewMemoryChatRepo()
	c := newTestConversation("u_a", "u_b", model.ConversationTypeDirect)
	_ = repo.CreateConversation(c)
	got, _ := repo.FindConversation(c.ID)
	got.UnreadCount["u_a"] = 999
	got.Participants[0] = "tampered"

	got2, _ := repo.FindConversation(c.ID)
	if got2.UnreadCount["u_a"] == 999 {
		t.Error("mutation of returned copy should not affect storage (deep copy)")
	}
	if got2.Participants[0] == "tampered" {
		t.Error("participants mutation leaked into storage")
	}
}

// ===== FindConversationByParticipants =====

func TestMemoryChatRepo_FindByParticipants_Found(t *testing.T) {
	repo := NewMemoryChatRepo()
	c := newTestConversation("u_a", "u_b", model.ConversationTypeDirect)
	_ = repo.CreateConversation(c)
	// 顺序无关
	got, err := repo.FindConversationByParticipants("u_b", "u_a", model.ConversationTypeDirect)
	if err != nil {
		t.Fatalf("find by participants failed: %v", err)
	}
	if got.ID != c.ID {
		t.Errorf("id=%s, want %s", got.ID, c.ID)
	}
}

func TestMemoryChatRepo_FindByParticipants_NotFound(t *testing.T) {
	repo := NewMemoryChatRepo()
	_, err := repo.FindConversationByParticipants("u_a", "u_b", model.ConversationTypeDirect)
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryChatRepo_FindByParticipants_TypeMismatch(t *testing.T) {
	repo := NewMemoryChatRepo()
	c := newTestConversation("u_a", "u_b", model.ConversationTypeDirect)
	_ = repo.CreateConversation(c)
	// 类型不同应找不到
	_, err := repo.FindConversationByParticipants("u_a", "u_b", model.ConversationTypeAvatarIcebreak)
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound for type mismatch, got %v", err)
	}
}

// ===== ListConversationsByUser (多租户隔离硬规则#12) =====

func TestMemoryChatRepo_ListConversationsByUser_OnlyOwn(t *testing.T) {
	repo := NewMemoryChatRepo()
	c1 := newTestConversation("u_a", "u_b", model.ConversationTypeDirect)
	c2 := newTestConversation("u_a", "u_c", model.ConversationTypeDirect)
	c3 := newTestConversation("u_x", "u_y", model.ConversationTypeDirect) // 不相关
	_ = repo.CreateConversation(c1)
	_ = repo.CreateConversation(c2)
	_ = repo.CreateConversation(c3)

	list, err := repo.ListConversationsByUser("u_a")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("list len=%d, want 2 (多租户隔离：只返回自己参与的会话)", len(list))
	}
}

func TestMemoryChatRepo_ListConversationsByUser_Empty(t *testing.T) {
	repo := NewMemoryChatRepo()
	list, err := repo.ListConversationsByUser("u_nobody")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(list) != 0 {
		t.Errorf("list len=%d, want 0", len(list))
	}
}

// ===== UpdateConversation =====

func TestMemoryChatRepo_UpdateConversation_Success(t *testing.T) {
	repo := NewMemoryChatRepo()
	c := newTestConversation("u_a", "u_b", model.ConversationTypeDirect)
	_ = repo.CreateConversation(c)
	c.Status = model.ConversationStatusClosed
	if err := repo.UpdateConversation(c); err != nil {
		t.Fatalf("update failed: %v", err)
	}
	got, _ := repo.FindConversation(c.ID)
	if got.Status != model.ConversationStatusClosed {
		t.Errorf("status=%s, want closed", got.Status)
	}
}

func TestMemoryChatRepo_UpdateConversation_NotFound(t *testing.T) {
	repo := NewMemoryChatRepo()
	c := newTestConversation("u_a", "u_b", model.ConversationTypeDirect)
	if err := repo.UpdateConversation(c); err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// ===== CreateMessage =====

func TestMemoryChatRepo_CreateMessage_Success(t *testing.T) {
	repo := NewMemoryChatRepo()
	c := newTestConversation("u_a", "u_b", model.ConversationTypeDirect)
	_ = repo.CreateConversation(c)
	m := newTestMessage(c.ID, "u_a", "hello")
	if err := repo.CreateMessage(m); err != nil {
		t.Fatalf("create message failed: %v", err)
	}
}

// ===== FindMessage =====

func TestMemoryChatRepo_FindMessage_Found(t *testing.T) {
	repo := NewMemoryChatRepo()
	m := newTestMessage("c_1", "u_a", "hello")
	_ = repo.CreateMessage(m)
	got, err := repo.FindMessage(m.ID)
	if err != nil {
		t.Fatalf("find message failed: %v", err)
	}
	if got.Content != "hello" {
		t.Errorf("content=%s, want hello", got.Content)
	}
}

func TestMemoryChatRepo_FindMessage_NotFound(t *testing.T) {
	repo := NewMemoryChatRepo()
	_, err := repo.FindMessage("m_nonexistent")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// ===== UpdateMessage (撤回) =====

func TestMemoryChatRepo_UpdateMessage_Recall(t *testing.T) {
	repo := NewMemoryChatRepo()
	m := newTestMessage("c_1", "u_a", "oops")
	_ = repo.CreateMessage(m)
	m.Recall()
	if err := repo.UpdateMessage(m); err != nil {
		t.Fatalf("update message failed: %v", err)
	}
	got, _ := repo.FindMessage(m.ID)
	if !got.Recalled {
		t.Error("recalled should be true after update")
	}
}

func TestMemoryChatRepo_UpdateMessage_NotFound(t *testing.T) {
	repo := NewMemoryChatRepo()
	m := newTestMessage("c_1", "u_a", "ghost")
	if err := repo.UpdateMessage(m); err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// ===== ListMessagesByConversation (分页) =====

func TestMemoryChatRepo_ListMessages_OrderByTimeDesc(t *testing.T) {
	repo := NewMemoryChatRepo()
	m1 := newTestMessage("c_1", "u_a", "first")
	m2 := newTestMessage("c_1", "u_b", "second")
	m3 := newTestMessage("c_1", "u_a", "third")
	_ = repo.CreateMessage(m1)
	_ = repo.CreateMessage(m2)
	_ = repo.CreateMessage(m3)
	list, err := repo.ListMessagesByConversation("c_1", 50, 0)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("list len=%d, want 3", len(list))
	}
	// 倒序：最新在前
	if list[0].Content != "third" {
		t.Errorf("first item=%s, want third (倒序)", list[0].Content)
	}
	if list[2].Content != "first" {
		t.Errorf("last item=%s, want first", list[2].Content)
	}
}

func TestMemoryChatRepo_ListMessages_Pagination(t *testing.T) {
	repo := NewMemoryChatRepo()
	for i := 0; i < 5; i++ {
		_ = repo.CreateMessage(newTestMessage("c_p", "u_a", "msg"))
	}
	// limit=2, offset=1 → 第2页
	list, err := repo.ListMessagesByConversation("c_p", 2, 1)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("list len=%d, want 2", len(list))
	}
}

func TestMemoryChatRepo_ListMessages_OffsetExceedsTotal(t *testing.T) {
	repo := NewMemoryChatRepo()
	_ = repo.CreateMessage(newTestMessage("c_e", "u_a", "only"))
	list, err := repo.ListMessagesByConversation("c_e", 50, 10)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(list) != 0 {
		t.Errorf("list len=%d, want 0 (offset exceeds total)", len(list))
	}
}

func TestMemoryChatRepo_ListMessages_EmptyConversation(t *testing.T) {
	repo := NewMemoryChatRepo()
	list, err := repo.ListMessagesByConversation("c_empty", 50, 0)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(list) != 0 {
		t.Errorf("list len=%d, want 0", len(list))
	}
}

// ===== 实例隔离 =====

func TestMemoryChatRepo_Isolation_BetweenInstances(t *testing.T) {
	repo1 := NewMemoryChatRepo()
	repo2 := NewMemoryChatRepo()
	c := newTestConversation("u_a", "u_b", model.ConversationTypeDirect)
	_ = repo1.CreateConversation(c)
	if _, err := repo2.FindConversation(c.ID); err != ErrNotFound {
		t.Error("repo instances should be isolated")
	}
}
