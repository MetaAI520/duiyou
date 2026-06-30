package model

import (
	"testing"
)

// ===== NewMessage =====

func TestNewMessage_Success(t *testing.T) {
	m := NewMessage("c_1", "u_a", SenderTypeHuman, "hello", ContentTypeText)
	if m.ID == "" {
		t.Error("id should be set")
	}
	if m.ConversationID != "c_1" {
		t.Errorf("conversation_id=%s, want c_1", m.ConversationID)
	}
	if m.SenderID != "u_a" {
		t.Errorf("sender_id=%s, want u_a", m.SenderID)
	}
	if m.SenderType != SenderTypeHuman {
		t.Errorf("sender_type=%s, want human", m.SenderType)
	}
	if m.Content != "hello" {
		t.Errorf("content=%s, want hello", m.Content)
	}
	if m.ContentType != ContentTypeText {
		t.Errorf("content_type=%s, want text", m.ContentType)
	}
	if m.Recalled {
		t.Error("recalled should be false on new message")
	}
	if m.RecalledAt != nil {
		t.Error("recalled_at should be nil on new message")
	}
	if len(m.ReadBy) != 0 {
		t.Errorf("read_by len=%d, want 0", len(m.ReadBy))
	}
}

// ===== MarkReadBy / IsReadBy =====

func TestMarkReadBy_FirstRead(t *testing.T) {
	m := NewMessage("c_1", "u_a", SenderTypeHuman, "hi", ContentTypeText)
	m.MarkReadBy("u_b")
	if !m.IsReadBy("u_b") {
		t.Error("u_b should have read the message")
	}
}

func TestMarkReadBy_Idempotent(t *testing.T) {
	m := NewMessage("c_1", "u_a", SenderTypeHuman, "hi", ContentTypeText)
	m.MarkReadBy("u_b")
	m.MarkReadBy("u_b") // 重复标记
	if len(m.ReadBy) != 1 {
		t.Errorf("read_by len=%d, want 1 (idempotent)", len(m.ReadBy))
	}
}

func TestIsReadBy_NotRead(t *testing.T) {
	m := NewMessage("c_1", "u_a", SenderTypeHuman, "hi", ContentTypeText)
	if m.IsReadBy("u_b") {
		t.Error("u_b should not have read")
	}
}

func TestMarkReadBy_MultipleUsers(t *testing.T) {
	m := NewMessage("c_1", "u_a", SenderTypeHuman, "hi", ContentTypeText)
	m.MarkReadBy("u_b")
	m.MarkReadBy("u_a") // 发送者也可标记已读
	if !m.IsReadBy("u_a") || !m.IsReadBy("u_b") {
		t.Error("both users should have read")
	}
}

// ===== Recall / IsRecalled =====

func TestRecall_Success(t *testing.T) {
	m := NewMessage("c_1", "u_a", SenderTypeHuman, "oops", ContentTypeText)
	if m.IsRecalled() {
		t.Error("should not be recalled initially")
	}
	m.Recall()
	if !m.IsRecalled() {
		t.Error("should be recalled after Recall()")
	}
	if m.RecalledAt == nil {
		t.Error("recalled_at should be set after Recall()")
	}
}

// ===== IsSentBy =====

func TestIsSentBy_True(t *testing.T) {
	m := NewMessage("c_1", "u_a", SenderTypeHuman, "hi", ContentTypeText)
	if !m.IsSentBy("u_a") {
		t.Error("u_a should be sender")
	}
}

func TestIsSentBy_False(t *testing.T) {
	m := NewMessage("c_1", "u_a", SenderTypeHuman, "hi", ContentTypeText)
	if m.IsSentBy("u_b") {
		t.Error("u_b should not be sender")
	}
}
