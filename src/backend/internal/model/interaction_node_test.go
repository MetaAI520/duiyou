package model

import (
	"strings"
	"testing"
	"time"
)

// ===== NewInteractionNode =====

func TestNewInteractionNode_Success(t *testing.T) {
	now := time.Now()
	n, err := NewInteractionNode("u_a", "u_b", InteractionTypeFirstChat, 5, now)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if !strings.HasPrefix(n.ID, "in_") {
		t.Errorf("id=%s, want in_ prefix", n.ID)
	}
	if n.UserAID != "u_a" || n.UserBID != "u_b" {
		t.Errorf("users=%s/%s, want u_a/u_b", n.UserAID, n.UserBID)
	}
	if n.Type != InteractionTypeFirstChat {
		t.Errorf("type=%s, want first_chat", n.Type)
	}
	if n.Summary != "首次对话" {
		t.Errorf("summary=%s, want 首次对话 (模板)", n.Summary)
	}
	if n.RoundCount != 5 {
		t.Errorf("round_count=%d, want 5", n.RoundCount)
	}
	if !n.Visible {
		t.Error("visible should default true")
	}
	if !n.OccurredAt.Equal(now) {
		t.Errorf("occurred_at=%v, want %v", n.OccurredAt, now)
	}
}

func TestNewInteractionNode_InvalidType_ReturnsError(t *testing.T) {
	_, err := NewInteractionNode("u_a", "u_b", "bogus_type", 1, time.Now())
	if err != ErrInvalidInteractionType {
		t.Errorf("err=%v, want ErrInvalidInteractionType (硬规则#44)", err)
	}
}

func TestNewInteractionNode_ZeroOccurredAt_DefaultsNow(t *testing.T) {
	before := time.Now()
	n, _ := NewInteractionNode("u_a", "u_b", InteractionTypeCommonTopic, 10, time.Time{})
	if n.OccurredAt.Before(before) {
		t.Error("zero occurred_at should default to now")
	}
}

func TestTemplateSummary_AllTypes(t *testing.T) {
	cases := map[string]string{
		InteractionTypeFirstChat:           "首次对话",
		InteractionTypeRelationshipUpgrade: "关系升级",
		InteractionTypeCommonTopic:         "发现共同话题",
		InteractionTypeHighlight:          "高光时刻",
	}
	for typ, want := range cases {
		n, _ := NewInteractionNode("u_a", "u_b", typ, 1, time.Now())
		if n.Summary != want {
			t.Errorf("type=%s summary=%s, want %s", typ, n.Summary, want)
		}
	}
}

// ===== IsValidInteractionType / IsValidMilestoneType (硬规则#44) =====

func TestIsValidInteractionType(t *testing.T) {
	valid := []string{InteractionTypeFirstChat, InteractionTypeRelationshipUpgrade, InteractionTypeCommonTopic, InteractionTypeHighlight}
	for _, v := range valid {
		if !IsValidInteractionType(v) {
			t.Errorf("%s should be valid", v)
		}
	}
	if IsValidInteractionType("unknown") {
		t.Error("unknown should be invalid")
	}
}

func TestIsValidMilestoneType(t *testing.T) {
	valid := []string{MilestoneTypeRounds50, MilestoneTypeRounds100, MilestoneTypeRounds500, MilestoneTypeDays7, MilestoneTypeDays30, MilestoneTypeDays100}
	for _, v := range valid {
		if !IsValidMilestoneType(v) {
			t.Errorf("%s should be valid", v)
		}
	}
	if IsValidMilestoneType("rounds_999") {
		t.Error("rounds_999 should be invalid")
	}
}

// ===== InvolvesUser / IsVisibleTo / Hide (多租户隔离 AC-29.4) =====

func TestInteractionNode_InvolvesUser_BothDirections(t *testing.T) {
	n, _ := NewInteractionNode("u_a", "u_b", InteractionTypeCommonTopic, 5, time.Now())
	if !n.InvolvesUser("u_a") {
		t.Error("u_a should be involved")
	}
	if !n.InvolvesUser("u_b") {
		t.Error("u_b should be involved")
	}
	if n.InvolvesUser("u_outsider") {
		t.Error("u_outsider should NOT be involved (AC-29.4)")
	}
}

func TestInteractionNode_IsVisibleTo(t *testing.T) {
	n, _ := NewInteractionNode("u_a", "u_b", InteractionTypeHighlight, 5, time.Now())
	if !n.IsVisibleTo("u_a") {
		t.Error("u_a should see visible node")
	}
	n.Hide()
	if n.IsVisibleTo("u_a") {
		t.Error("u_a should NOT see hidden node (AC-29.3)")
	}
}

func TestInteractionNode_Hide(t *testing.T) {
	n, _ := NewInteractionNode("u_a", "u_b", InteractionTypeCommonTopic, 5, time.Now())
	n.Hide()
	if n.Visible {
		t.Error("Visible should be false after Hide (AC-29.3)")
	}
}

// ===== NewMilestone =====

func TestNewMilestone_Success(t *testing.T) {
	now := time.Now()
	m, err := NewMilestone("u_a:u_b", MilestoneTypeRounds50, now, 50, 7)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if !strings.HasPrefix(m.ID, "ms_") {
		t.Errorf("id=%s, want ms_ prefix", m.ID)
	}
	if m.RelationID != "u_a:u_b" {
		t.Errorf("relation_id=%s, want u_a:u_b", m.RelationID)
	}
	if m.Type != MilestoneTypeRounds50 {
		t.Errorf("type=%s, want rounds_50", m.Type)
	}
	if !m.TriggeredAt.Equal(now) {
		t.Errorf("triggered_at=%v, want %v", m.TriggeredAt, now)
	}
	if m.Shared {
		t.Error("shared should default false")
	}
}

func TestNewMilestone_InvalidType_ReturnsError(t *testing.T) {
	_, err := NewMilestone("u_a:u_b", "bogus", time.Now(), 1, 1)
	if err != ErrInvalidMilestoneType {
		t.Errorf("err=%v, want ErrInvalidMilestoneType (硬规则#44)", err)
	}
}

func TestNewMilestone_TemplateReviewText_Rounds(t *testing.T) {
	m, _ := NewMilestone("rel", MilestoneTypeRounds100, time.Now(), 100, 30)
	if !strings.Contains(m.ReviewText, "100轮") {
		t.Errorf("review_text=%s, should contain 100轮 (roundCount)", m.ReviewText)
	}
}

func TestNewMilestone_TemplateReviewText_Days(t *testing.T) {
	m, _ := NewMilestone("rel", MilestoneTypeDays30, time.Now(), 100, 30)
	if !strings.Contains(m.ReviewText, "30天") {
		t.Errorf("review_text=%s, should contain 30天 (daysKnown)", m.ReviewText)
	}
}

func TestMilestone_MarkShared_Idempotent(t *testing.T) {
	m, _ := NewMilestone("rel", MilestoneTypeRounds50, time.Now(), 50, 7)
	m.MarkShared()
	if !m.Shared {
		t.Error("should be shared after MarkShared")
	}
	m.MarkShared() // 幂等：重复标记无副作用
	if !m.Shared {
		t.Error("should remain shared after repeated MarkShared")
	}
}

// ===== MilestoneCategory / MilestoneThreshold =====

func TestMilestoneCategory(t *testing.T) {
	if MilestoneCategory(MilestoneTypeRounds50) != MilestoneCategoryRounds {
		t.Error("rounds_50 should be rounds category")
	}
	if MilestoneCategory(MilestoneTypeDays7) != MilestoneCategoryDays {
		t.Error("days_7 should be days category")
	}
	if MilestoneCategory("unknown") != "" {
		t.Error("unknown category should be empty")
	}
}

func TestMilestoneThreshold(t *testing.T) {
	cases := map[string]int{
		MilestoneTypeRounds50:  MilestoneRoundThreshold50,
		MilestoneTypeRounds100: MilestoneRoundThreshold100,
		MilestoneTypeRounds500: MilestoneRoundThreshold500,
		MilestoneTypeDays7:     MilestoneDayThreshold7,
		MilestoneTypeDays30:    MilestoneDayThreshold30,
		MilestoneTypeDays100:   MilestoneDayThreshold100,
	}
	for mType, want := range cases {
		if got := MilestoneThreshold(mType); got != want {
			t.Errorf("%s threshold=%d, want %d", mType, got, want)
		}
	}
	if MilestoneThreshold("unknown") != 0 {
		t.Error("unknown threshold should be 0")
	}
}

func TestAllMilestoneTypes_Count(t *testing.T) {
	types := AllMilestoneTypes()
	if len(types) != 6 {
		t.Errorf("milestone types len=%d, want 6 (AC-30.1)", len(types))
	}
}

// ===== RelationID (canonical 双向唯一) =====

func TestRelationID_Canonical_BothDirections(t *testing.T) {
	// 顺序无关，同一对用户产生相同 relation_id（幂等检查基础 AC-30.1）
	rid1 := RelationID("u_a", "u_b")
	rid2 := RelationID("u_b", "u_a")
	if rid1 != rid2 {
		t.Errorf("relation_id order-dependent: %s != %s", rid1, rid2)
	}
	// canonical 形式：小ID在前
	if rid1 != "u_a:u_b" {
		t.Errorf("relation_id=%s, want u_a:u_b (canonical)", rid1)
	}
}

func TestRelationID_DifferentPairs_Different(t *testing.T) {
	if RelationID("u_a", "u_b") == RelationID("u_a", "u_c") {
		t.Error("different pairs should have different relation_id")
	}
}
