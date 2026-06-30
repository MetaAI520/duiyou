package service

import (
	"testing"
	"time"

	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/repository"
)

// newChatService 创建测试用聊天服务，返回 service 和 repo 便于直接操作数据。
func newChatService(t *testing.T) (*ChatService, *repository.MemoryChatRepo) {
	t.Helper()
	repo := repository.NewMemoryChatRepo()
	svc := NewChatService(repo)
	return svc, repo
}

// seedConv 直接通过 repo 创建会话，绕过 service（用于测试前置数据）。
func seedConv(t *testing.T, repo repository.ChatRepository, userA, userB, convType string) *model.Conversation {
	t.Helper()
	c := model.NewConversation(userA, userB, convType)
	if err := repo.CreateConversation(c); err != nil {
		t.Fatalf("seed conv failed: %v", err)
	}
	return c
}

// ===== GetOrCreateConversation =====

func TestGetOrCreateConversation_CreateNew(t *testing.T) {
	svc, _ := newChatService(t)
	conv, err := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if conv.ID == "" {
		t.Error("id should be set")
	}
	if conv.Status != model.ConversationStatusActive {
		t.Errorf("status=%s, want active", conv.Status)
	}
}

func TestGetOrCreateConversation_ReturnsExisting(t *testing.T) {
	svc, _ := newChatService(t)
	conv1, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	// 再次获取应返回同一会话（顺序无关）
	conv2, err := svc.GetOrCreateConversation("u_b", "u_a", model.ConversationTypeDirect)
	if err != nil {
		t.Fatalf("get existing failed: %v", err)
	}
	if conv1.ID != conv2.ID {
		t.Errorf("conv1=%s, conv2=%s, should be same (顺序无关)", conv1.ID, conv2.ID)
	}
}

func TestGetOrCreateConversation_DifferentTypes(t *testing.T) {
	svc, _ := newChatService(t)
	conv1, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	conv2, err := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeAvatarIcebreak)
	if err != nil {
		t.Fatalf("create avatar icebreak failed: %v", err)
	}
	if conv1.ID == conv2.ID {
		t.Error("different types should be different conversations")
	}
}

// ===== SendMessage =====

func TestSendMessage_Success(t *testing.T) {
	svc, _ := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	msg, err := svc.SendMessage("u_a", conv.ID, "hello", model.ContentTypeText)
	if err != nil {
		t.Fatalf("send failed: %v", err)
	}
	if msg.Content != "hello" {
		t.Errorf("content=%s, want hello", msg.Content)
	}
	if msg.SenderID != "u_a" {
		t.Errorf("sender_id=%s, want u_a", msg.SenderID)
	}
}

func TestSendMessage_EmptyContent(t *testing.T) {
	svc, _ := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	_, err := svc.SendMessage("u_a", conv.ID, "", model.ContentTypeText)
	if err == nil {
		t.Fatal("expected error for empty content")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "VALIDATION_ERROR" {
		t.Errorf("expected VALIDATION_ERROR, got %v", err)
	}
}

func TestSendMessage_NotParticipant_MultiTenantIsolation(t *testing.T) {
	svc, _ := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	// u_outsider 不参与会话（多租户隔离硬规则#12）
	_, err := svc.SendMessage("u_outsider", conv.ID, "hack", model.ContentTypeText)
	if err == nil {
		t.Fatal("expected error for non-participant (多租户隔离)")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "FORBIDDEN" {
		t.Errorf("expected FORBIDDEN, got %v", err)
	}
}

func TestSendMessage_ConversationNotFound(t *testing.T) {
	svc, _ := newChatService(t)
	_, err := svc.SendMessage("u_a", "c_nonexistent", "hello", model.ContentTypeText)
	if err == nil {
		t.Fatal("expected error for not found")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "NOT_FOUND" {
		t.Errorf("expected NOT_FOUND, got %v", err)
	}
}

func TestSendMessage_ClosedConversation_Forbidden(t *testing.T) {
	svc, repo := newChatService(t)
	conv := seedConv(t, repo, "u_a", "u_b", model.ConversationTypeDirect)
	_ = conv.TransitionTo(model.ConversationStatusClosed)
	_ = repo.UpdateConversation(conv)

	_, err := svc.SendMessage("u_a", conv.ID, "hi", model.ContentTypeText)
	if err == nil {
		t.Fatal("expected error for closed conversation")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "FORBIDDEN" {
		t.Errorf("expected FORBIDDEN for closed conversation, got %v", err)
	}
}

func TestSendMessage_IncrementsRecipientUnread(t *testing.T) {
	svc, repo := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	_, _ = svc.SendMessage("u_a", conv.ID, "hi", model.ContentTypeText)
	// u_b 未读数应为 1
	got, _ := repo.FindConversation(conv.ID)
	if got.GetUnreadCount("u_b") != 1 {
		t.Errorf("u_b unread=%d, want 1 (AC-17.2)", got.GetUnreadCount("u_b"))
	}
	if got.GetUnreadCount("u_a") != 0 {
		t.Errorf("u_a unread=%d, want 0 (发送者不计未读)", got.GetUnreadCount("u_a"))
	}
	// 最后消息应更新
	if got.LastMessageID == "" {
		t.Error("last_message_id should be set")
	}
}

// ===== ListMessages =====

func TestListMessages_Success(t *testing.T) {
	svc, _ := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	_, _ = svc.SendMessage("u_a", conv.ID, "msg1", model.ContentTypeText)
	_, _ = svc.SendMessage("u_b", conv.ID, "msg2", model.ContentTypeText)
	list, err := svc.ListMessages("u_a", conv.ID, 50, 0)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("list len=%d, want 2", len(list))
	}
	// 倒序：msg2 在前
	if list[0].Content != "msg2" {
		t.Errorf("first=%s, want msg2 (倒序)", list[0].Content)
	}
}

func TestListMessages_NotParticipant_MultiTenantIsolation(t *testing.T) {
	svc, _ := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	_, _ = svc.SendMessage("u_a", conv.ID, "secret", model.ContentTypeText)
	// u_outsider 不能读取（多租户隔离硬规则#12）
	_, err := svc.ListMessages("u_outsider", conv.ID, 50, 0)
	if err == nil {
		t.Fatal("expected error for non-participant (多租户隔离)")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "FORBIDDEN" {
		t.Errorf("expected FORBIDDEN, got %v", err)
	}
}

func TestListMessages_Pagination(t *testing.T) {
	svc, _ := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	for i := 0; i < 5; i++ {
		_, _ = svc.SendMessage("u_a", conv.ID, "msg", model.ContentTypeText)
	}
	list, err := svc.ListMessages("u_a", conv.ID, 2, 1)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("list len=%d, want 2", len(list))
	}
}

// ===== ListConversations =====

func TestListConversations_OnlyOwn(t *testing.T) {
	svc, _ := newChatService(t)
	_, _ = svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	_, _ = svc.GetOrCreateConversation("u_a", "u_c", model.ConversationTypeDirect)
	_, _ = svc.GetOrCreateConversation("u_x", "u_y", model.ConversationTypeDirect)
	list, err := svc.ListConversations("u_a")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("list len=%d, want 2 (只返回自己参与的会话)", len(list))
	}
}

// ===== RecallMessage (AC-17.3：2分钟内可撤回) =====

func TestRecallMessage_Success(t *testing.T) {
	svc, _ := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	msg, _ := svc.SendMessage("u_a", conv.ID, "oops", model.ContentTypeText)
	if err := svc.RecallMessage("u_a", msg.ID); err != nil {
		t.Fatalf("recall failed: %v", err)
	}
}

func TestRecallMessage_NotSender_Forbidden(t *testing.T) {
	svc, _ := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	msg, _ := svc.SendMessage("u_a", conv.ID, "secret", model.ContentTypeText)
	// u_b 不是发送者，无权撤回
	err := svc.RecallMessage("u_b", msg.ID)
	if err == nil {
		t.Fatal("expected error for non-sender recall")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "FORBIDDEN" {
		t.Errorf("expected FORBIDDEN, got %v", err)
	}
}

func TestRecallMessage_After2Minutes_Forbidden(t *testing.T) {
	svc, _ := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	msg, _ := svc.SendMessage("u_a", conv.ID, "old", model.ContentTypeText)
	// 模拟超过2分钟（AC-17.3）
	svc.nowFunc = func() time.Time { return msg.CreatedAt.Add(3 * time.Minute) }
	err := svc.RecallMessage("u_a", msg.ID)
	if err == nil {
		t.Fatal("expected error for recall after 2 minutes (AC-17.3)")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "FORBIDDEN" {
		t.Errorf("expected FORBIDDEN for timeout recall, got %v", err)
	}
}

func TestRecallMessage_JustBefore2Minutes_Success(t *testing.T) {
	svc, _ := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	msg, _ := svc.SendMessage("u_a", conv.ID, "edge", model.ContentTypeText)
	// 刚好2分钟边界（<=2分钟可撤回）
	svc.nowFunc = func() time.Time { return msg.CreatedAt.Add(2 * time.Minute) }
	if err := svc.RecallMessage("u_a", msg.ID); err != nil {
		t.Fatalf("recall at exactly 2min should succeed (boundary): %v", err)
	}
}

func TestRecallMessage_AlreadyRecalled_Conflict(t *testing.T) {
	svc, _ := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	msg, _ := svc.SendMessage("u_a", conv.ID, "double", model.ContentTypeText)
	_ = svc.RecallMessage("u_a", msg.ID)
	err := svc.RecallMessage("u_a", msg.ID)
	if err == nil {
		t.Fatal("expected error for double recall")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "CONFLICT" {
		t.Errorf("expected CONFLICT for double recall, got %v", err)
	}
}

func TestRecallMessage_MessageNotFound(t *testing.T) {
	svc, _ := newChatService(t)
	err := svc.RecallMessage("u_a", "m_nonexistent")
	if err == nil {
		t.Fatal("expected error for not found")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "NOT_FOUND" {
		t.Errorf("expected NOT_FOUND, got %v", err)
	}
}

// ===== MarkRead (AC-17.2：已读/未读状态) =====

func TestMarkRead_Success(t *testing.T) {
	svc, repo := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	_, _ = svc.SendMessage("u_a", conv.ID, "hi u_b", model.ContentTypeText)
	_, _ = svc.SendMessage("u_a", conv.ID, "again", model.ContentTypeText)
	// u_b 未读 2
	got, _ := repo.FindConversation(conv.ID)
	if got.GetUnreadCount("u_b") != 2 {
		t.Errorf("u_b unread=%d before markread, want 2", got.GetUnreadCount("u_b"))
	}
	// u_b 标记已读
	if err := svc.MarkRead("u_b", conv.ID); err != nil {
		t.Fatalf("mark read failed: %v", err)
	}
	got, _ = repo.FindConversation(conv.ID)
	if got.GetUnreadCount("u_b") != 0 {
		t.Errorf("u_b unread=%d after markread, want 0 (AC-17.2)", got.GetUnreadCount("u_b"))
	}
}

func TestMarkRead_NotParticipant_MultiTenantIsolation(t *testing.T) {
	svc, _ := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	err := svc.MarkRead("u_outsider", conv.ID)
	if err == nil {
		t.Fatal("expected error for non-participant (多租户隔离)")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "FORBIDDEN" {
		t.Errorf("expected FORBIDDEN, got %v", err)
	}
}

func TestMarkRead_MarksMessagesReadBy(t *testing.T) {
	svc, repo := newChatService(t)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	msg, _ := svc.SendMessage("u_a", conv.ID, "read me", model.ContentTypeText)
	_ = svc.MarkRead("u_b", conv.ID)
	// 消息应被标记为 u_b 已读
	got, _ := repo.FindMessage(msg.ID)
	if !got.IsReadBy("u_b") {
		t.Error("message should be marked read by u_b after MarkRead")
	}
}
