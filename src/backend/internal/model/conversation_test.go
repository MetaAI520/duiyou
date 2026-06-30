package model

import (
	"testing"
)

// ===== NewConversation =====

func TestNewConversation_Success(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	if c.ID == "" {
		t.Error("id should be set")
	}
	if len(c.Participants) != 2 {
		t.Errorf("participants len=%d, want 2", len(c.Participants))
	}
	if c.Type != ConversationTypeDirect {
		t.Errorf("type=%s, want direct", c.Type)
	}
	if c.Status != ConversationStatusActive {
		t.Errorf("status=%s, want active", c.Status)
	}
	if c.UnreadCount["u_a"] != 0 || c.UnreadCount["u_b"] != 0 {
		t.Error("unread count should init to 0")
	}
}

// ===== IsParticipant =====

func TestIsParticipant_True(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	if !c.IsParticipant("u_a") {
		t.Error("u_a should be participant")
	}
	if !c.IsParticipant("u_b") {
		t.Error("u_b should be participant")
	}
}

func TestIsParticipant_False(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	if c.IsParticipant("u_outsider") {
		t.Error("u_outsider should not be participant (多租户隔离硬规则#12)")
	}
}

// ===== UnreadCount =====

func TestIncrementUnread_Participant(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	c.IncrementUnread("u_b")
	if c.GetUnreadCount("u_b") != 1 {
		t.Errorf("unread=%d, want 1", c.GetUnreadCount("u_b"))
	}
	c.IncrementUnread("u_b")
	if c.GetUnreadCount("u_b") != 2 {
		t.Errorf("unread=%d, want 2", c.GetUnreadCount("u_b"))
	}
}

func TestIncrementUnread_NonParticipant_NoEffect(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	c.IncrementUnread("u_outsider")
	if c.GetUnreadCount("u_a") != 0 || c.GetUnreadCount("u_b") != 0 {
		t.Error("outsider increment should have no effect")
	}
}

func TestResetUnread_Participant(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	c.IncrementUnread("u_b")
	c.IncrementUnread("u_b")
	c.ResetUnread("u_b")
	if c.GetUnreadCount("u_b") != 0 {
		t.Errorf("unread=%d after reset, want 0", c.GetUnreadCount("u_b"))
	}
}

// ===== 状态机 CanTransition / TransitionTo (硬规则#44) =====

func TestCanTransition_Direct_ActiveToClosed(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	if !c.CanTransition(ConversationStatusClosed) {
		t.Error("direct: active→closed should be allowed")
	}
}

func TestCanTransition_Direct_ActiveToTakeoverNeeded_Forbidden(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	// direct 类型不允许直接到 takeover_needed
	if c.CanTransition(ConversationStatusTakeoverNeeded) {
		t.Error("direct: active→takeover_needed should be FORBIDDEN (硬规则#44)")
	}
}

func TestTransitionTo_Direct_ActiveToClosed_Success(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	if err := c.TransitionTo(ConversationStatusClosed); err != nil {
		t.Fatalf("transition failed: %v", err)
	}
	if c.Status != ConversationStatusClosed {
		t.Errorf("status=%s, want closed", c.Status)
	}
}

func TestTransitionTo_Direct_ActiveToTakeoverNeeded_Illegal(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	err := c.TransitionTo(ConversationStatusTakeoverNeeded)
	if err != ErrInvalidTransition {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestTransitionTo_Direct_ClosedToActive_Success(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	_ = c.TransitionTo(ConversationStatusClosed)
	if err := c.TransitionTo(ConversationStatusActive); err != nil {
		t.Fatalf("closed→active failed: %v", err)
	}
}

func TestTransitionTo_AvatarIcebreak_ActiveToTakeoverNeeded_Success(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeAvatarIcebreak)
	if err := c.TransitionTo(ConversationStatusTakeoverNeeded); err != nil {
		t.Fatalf("avatar_icebreak: active→takeover_needed failed: %v", err)
	}
}

func TestTransitionTo_AvatarIcebreak_TakeoverNeededToClosed_Success(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeAvatarIcebreak)
	_ = c.TransitionTo(ConversationStatusTakeoverNeeded)
	if err := c.TransitionTo(ConversationStatusClosed); err != nil {
		t.Fatalf("avatar_icebreak: takeover_needed→closed failed: %v", err)
	}
}

func TestTransitionTo_AvatarIcebreak_ActiveToClosed_Illegal(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeAvatarIcebreak)
	// avatar_icebreak 不允许 active 直接到 closed，必须先到 takeover_needed
	err := c.TransitionTo(ConversationStatusClosed)
	if err != ErrInvalidTransition {
		t.Errorf("avatar_icebreak: active→closed should be illegal, got %v", err)
	}
}

// ===== IncrementAvatarRound (REQ-0302) =====

func TestIncrementAvatarRound_Normal(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeAvatarIcebreak)
	if err := c.IncrementAvatarRound(); err != nil {
		t.Fatalf("increment failed: %v", err)
	}
	if c.AvatarRoundCount != 1 {
		t.Errorf("round=%d, want 1", c.AvatarRoundCount)
	}
	if c.Status != ConversationStatusActive {
		t.Errorf("status=%s, want active (not yet 3 rounds)", c.Status)
	}
}

func TestIncrementAvatarRound_ReachesMax_TriggersTakeover(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeAvatarIcebreak)
	_ = c.IncrementAvatarRound() // 1
	_ = c.IncrementAvatarRound() // 2
	if err := c.IncrementAvatarRound(); err != nil { // 3 → 触发接管
		t.Fatalf("3rd increment failed: %v", err)
	}
	if c.AvatarRoundCount != AvatarMaxRounds {
		t.Errorf("round=%d, want %d", c.AvatarRoundCount, AvatarMaxRounds)
	}
	if c.Status != ConversationStatusTakeoverNeeded {
		t.Errorf("status=%s, want takeover_needed (REQ-0302: 第3轮自动触发接管)", c.Status)
	}
}

func TestIncrementAvatarRound_DirectType_Error(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	err := c.IncrementAvatarRound()
	if err != ErrNotAvatarConversation {
		t.Errorf("expected ErrNotAvatarConversation, got %v", err)
	}
}

// ===== UpdateLastMessage =====

func TestUpdateLastMessage_Success(t *testing.T) {
	c := NewConversation("u_a", "u_b", ConversationTypeDirect)
	msg := NewMessage(c.ID, "u_a", SenderTypeHuman, "hello", ContentTypeText)
	c.UpdateLastMessage(msg.ID, msg.CreatedAt)
	if c.LastMessageID != msg.ID {
		t.Errorf("last_message_id=%s, want %s", c.LastMessageID, msg.ID)
	}
}
