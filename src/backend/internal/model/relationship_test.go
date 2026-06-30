package model

import (
	"testing"
)

// ===== NewRelationshipGradient =====

func TestNewRelationshipGradient_Success(t *testing.T) {
	g := NewRelationshipGradient("u_a", "u_b")
	if g.ID == "" {
		t.Error("id should be set")
	}
	if g.UserAID != "u_a" || g.UserBID != "u_b" {
		t.Errorf("users=%s/%s, want u_a/u_b", g.UserAID, g.UserBID)
	}
	if g.Level != LevelStranger {
		t.Errorf("level=%s, want stranger (initial)", g.Level)
	}
	if g.Score != 0 {
		t.Errorf("score=%v, want 0 (initial)", g.Score)
	}
	if g.ManualOverride {
		t.Error("manual_override should be false initially")
	}
}

func TestNewRelationshipGradient_Matched(t *testing.T) {
	// 新匹配暂无互动数据，梯度为"匹配者"（REQ-1201 AI行为规格-边界）
	g := NewRelationshipGradientMatched("u_a", "u_b")
	if g.Level != LevelMatched {
		t.Errorf("level=%s, want matched (新匹配)", g.Level)
	}
	if g.Score != ScoreThresholdMatched {
		t.Errorf("score=%v, want %v (matched threshold)", g.Score, ScoreThresholdMatched)
	}
}

// ===== LevelFromScore (AC-32.1: 4个阈值) =====

func TestLevelFromScore_Stranger(t *testing.T) {
	// score < 20 → stranger
	if got := LevelFromScore(0); got != LevelStranger {
		t.Errorf("score=0, level=%s, want stranger", got)
	}
	if got := LevelFromScore(19.9); got != LevelStranger {
		t.Errorf("score=19.9, level=%s, want stranger", got)
	}
}

func TestLevelFromScore_Matched(t *testing.T) {
	// 20 <= score < 40 → matched
	if got := LevelFromScore(20); got != LevelMatched {
		t.Errorf("score=20, level=%s, want matched", got)
	}
	if got := LevelFromScore(39.9); got != LevelMatched {
		t.Errorf("score=39.9, level=%s, want matched", got)
	}
}

func TestLevelFromScore_Friend(t *testing.T) {
	// 40 <= score < 75 → friend
	if got := LevelFromScore(40); got != LevelFriend {
		t.Errorf("score=40, level=%s, want friend", got)
	}
	if got := LevelFromScore(74.9); got != LevelFriend {
		t.Errorf("score=74.9, level=%s, want friend", got)
	}
}

func TestLevelFromScore_CloseFriend(t *testing.T) {
	// score >= 75 → close_friend
	if got := LevelFromScore(75); got != LevelCloseFriend {
		t.Errorf("score=75, level=%s, want close_friend", got)
	}
	if got := LevelFromScore(100); got != LevelCloseFriend {
		t.Errorf("score=100, level=%s, want close_friend", got)
	}
}

// ===== CalculateScore (AC-32.1: 梯度计算公式) =====

func TestCalculateScore_Formula(t *testing.T) {
	// Score = InteractionFreq*0.3 + ConversationDepth*0.3 + PersonalityFit*0.25 + InteractionDuration*0.15
	dims := GradientDimensions{
		InteractionFreq:      100,
		ConversationDepth:    100,
		PersonalityFit:       100,
		InteractionDuration:  100,
	}
	score := CalculateScore(dims)
	if score != 100 {
		t.Errorf("all 100 → score=%v, want 100 (AC-32.1)", score)
	}
}

func TestCalculateScore_PersonalityFitDefault(t *testing.T) {
	// PersonalityFit 默认0（AI轨填充，本任务默认0）
	// Max without AI = 100*0.3 + 100*0.3 + 0 + 100*0.15 = 75
	dims := GradientDimensions{
		InteractionFreq:      100,
		ConversationDepth:    100,
		PersonalityFit:       0, // AI轨未填充
		InteractionDuration:  100,
	}
	score := CalculateScore(dims)
	if score != 75 {
		t.Errorf("no AI → score=%v, want 75 (PersonalityFit默认0)", score)
	}
}

func TestCalculateScore_Weights(t *testing.T) {
	// 验证权重：30%+30%+25%+15%
	dims := GradientDimensions{
		InteractionFreq:      100,
		ConversationDepth:    0,
		PersonalityFit:       0,
		InteractionDuration:  0,
	}
	if got := CalculateScore(dims); got != 30 {
		t.Errorf("freq only → score=%v, want 30 (30%%)", got)
	}
	dims = GradientDimensions{
		InteractionFreq:      0,
		ConversationDepth:    100,
		PersonalityFit:       0,
		InteractionDuration:  0,
	}
	if got := CalculateScore(dims); got != 30 {
		t.Errorf("depth only → score=%v, want 30 (30%%)", got)
	}
	dims = GradientDimensions{
		InteractionFreq:      0,
		ConversationDepth:    0,
		PersonalityFit:       100,
		InteractionDuration:  0,
	}
	if got := CalculateScore(dims); got != 25 {
		t.Errorf("fit only → score=%v, want 25 (25%%)", got)
	}
	dims = GradientDimensions{
		InteractionFreq:      0,
		ConversationDepth:    0,
		PersonalityFit:       0,
		InteractionDuration:  100,
	}
	if got := CalculateScore(dims); got != 15 {
		t.Errorf("duration only → score=%v, want 15 (15%%)", got)
	}
}

// ===== ApplyAutoGradient 状态机 (硬规则#44) =====

func TestApplyAutoGradient_Upgrade_Success(t *testing.T) {
	// stranger → matched (score 远超阈值+临界，安全升级)
	g := NewRelationshipGradient("u_a", "u_b")
	dims := GradientDimensions{InteractionFreq: 50, ConversationDepth: 50, PersonalityFit: 0, InteractionDuration: 50}
	score := CalculateScore(dims) // 50*0.3+50*0.3+0+50*0.15 = 37.5 → matched
	g.ApplyAutoGradient(score, dims)
	if g.Level != LevelMatched {
		t.Errorf("level=%s, want matched (score=%v)", g.Level, score)
	}
	if g.ManualOverride {
		t.Error("manual_override should stay false after auto update")
	}
}

func TestApplyAutoGradient_CriticalZone_NoUpgrade(t *testing.T) {
	// AC-32.4: score处于阈值±2时，不升级
	// stranger → matched threshold=20, critical zone=[20, 22]
	g := NewRelationshipGradient("u_a", "u_b")
	dims := GradientDimensions{InteractionFreq: 22, ConversationDepth: 22, PersonalityFit: 0, InteractionDuration: 0}
	score := CalculateScore(dims) // 22*0.3+22*0.3+0+0 = 13.2 → stranger, not enough

	// 直接构造 score=21 (在 [20,22] 临界区)
	score = 21
	g.ApplyAutoGradient(score, GradientDimensions{})
	if g.Level != LevelStranger {
		t.Errorf("score=21 (critical zone), level=%s, want stranger (AC-32.4 不升级)", g.Level)
	}
	if g.Score != 21 {
		t.Errorf("score should still update to 21, got %v", g.Score)
	}
}

func TestApplyAutoGradient_JustAboveCritical_Upgrade(t *testing.T) {
	// score=23 (> 20+2=22), 超过临界区，应升级
	g := NewRelationshipGradient("u_a", "u_b")
	g.ApplyAutoGradient(23, GradientDimensions{})
	if g.Level != LevelMatched {
		t.Errorf("score=23 (>critical), level=%s, want matched", g.Level)
	}
}

func TestApplyAutoGradient_MatchedToFriend_CriticalZone(t *testing.T) {
	// matched → friend threshold=40, critical zone=[40, 42]
	g := NewRelationshipGradientMatched("u_a", "u_b")
	g.ApplyAutoGradient(41, GradientDimensions{}) // in critical zone
	if g.Level != LevelMatched {
		t.Errorf("score=41 (critical), level=%s, want matched (AC-32.4)", g.Level)
	}
	g.ApplyAutoGradient(43, GradientDimensions{}) // above critical
	if g.Level != LevelFriend {
		t.Errorf("score=43 (>critical), level=%s, want friend", g.Level)
	}
}

func TestApplyAutoGradient_FriendToCloseFriend_CriticalZone(t *testing.T) {
	// friend → close_friend threshold=75, critical zone=[75, 77]
	g := NewRelationshipGradientMatched("u_a", "u_b")
	g.ApplyAutoGradient(50, GradientDimensions{}) // → friend
	g.ApplyAutoGradient(76, GradientDimensions{}) // in critical zone [75,77]
	if g.Level != LevelFriend {
		t.Errorf("score=76 (critical), level=%s, want friend (AC-32.4)", g.Level)
	}
	g.ApplyAutoGradient(78, GradientDimensions{}) // above critical
	if g.Level != LevelCloseFriend {
		t.Errorf("score=78 (>critical), level=%s, want close_friend", g.Level)
	}
}

func TestApplyAutoGradient_NoDowngrade(t *testing.T) {
	// manual_override=false 时，只能升级不能降级（关系不倒退）
	g := NewRelationshipGradientMatched("u_a", "u_b")
	g.ApplyAutoGradient(50, GradientDimensions{}) // upgrade to friend
	if g.Level != LevelFriend {
		t.Fatalf("setup failed: level=%s, want friend", g.Level)
	}
	g.ApplyAutoGradient(10, GradientDimensions{}) // try downgrade
	if g.Level != LevelFriend {
		t.Errorf("downgrade blocked, level=%s, want friend (关系不倒退)", g.Level)
	}
	if g.Score != 10 {
		t.Errorf("score should still update to 10, got %v", g.Score)
	}
}

func TestApplyAutoGradient_ManualOverride_LocksLevel(t *testing.T) {
	// manual_override=true 时，auto-calc 不改变 level
	g := NewRelationshipGradientMatched("u_a", "u_b")
	g.ApplyManualGradient(LevelCloseFriend, 80, GradientDimensions{})
	if !g.ManualOverride {
		t.Fatal("manual_override should be true after manual set")
	}
	// auto-calc should not change level (locked)
	g.ApplyAutoGradient(10, GradientDimensions{})
	if g.Level != LevelCloseFriend {
		t.Errorf("manual override locks level, level=%s, want close_friend", g.Level)
	}
	if g.Score != 10 {
		t.Errorf("score should still update, got %v", g.Score)
	}
}

// ===== ApplyManualGradient (manual_override=true 允许任意调整) =====

func TestApplyManualGradient_AllowDowngrade(t *testing.T) {
	g := NewRelationshipGradientMatched("u_a", "u_b")
	g.ApplyAutoGradient(50, GradientDimensions{}) // → friend
	// manual downgrade to matched
	g.ApplyManualGradient(LevelMatched, 25, GradientDimensions{})
	if g.Level != LevelMatched {
		t.Errorf("manual downgrade, level=%s, want matched", g.Level)
	}
	if !g.ManualOverride {
		t.Error("manual_override should be true after manual update")
	}
}

func TestApplyManualGradient_AllowAnyLevel(t *testing.T) {
	g := NewRelationshipGradient("u_a", "u_b")
	// 直接设为 close_friend（跳级）
	g.ApplyManualGradient(LevelCloseFriend, 90, GradientDimensions{})
	if g.Level != LevelCloseFriend {
		t.Errorf("manual set close_friend, got %s", g.Level)
	}
	if g.Score != 90 {
		t.Errorf("score=%v, want 90", g.Score)
	}
	if !g.ManualOverride {
		t.Error("manual_override should be true")
	}
}

// ===== IsUserInRelationship (多租户隔离硬规则#12) =====

func TestIsUserInRelationship(t *testing.T) {
	g := NewRelationshipGradient("u_a", "u_b")
	if !g.IsUserInRelationship("u_a") {
		t.Error("u_a should be in relationship")
	}
	if !g.IsUserInRelationship("u_b") {
		t.Error("u_b should be in relationship")
	}
	if g.IsUserInRelationship("u_outsider") {
		t.Error("outsider should not be in relationship (多租户隔离硬规则#12)")
	}
}

// ===== NewInteractionReminder =====

func TestNewInteractionReminder_Success(t *testing.T) {
	r := NewInteractionReminder("rel_1", ReminderTypeCloseFriend3d, "该联系TA了")
	if r.ID == "" {
		t.Error("id should be set")
	}
	if r.RelationID != "rel_1" {
		t.Errorf("relation_id=%s, want rel_1", r.RelationID)
	}
	if r.Type != ReminderTypeCloseFriend3d {
		t.Errorf("type=%s, want close_friend_3d", r.Type)
	}
	if r.Content == "" {
		t.Error("content should not be empty")
	}
	if r.Clicked {
		t.Error("clicked should be false initially")
	}
}

// ===== ReminderTypeForLevel =====

func TestReminderTypeForLevel(t *testing.T) {
	cases := []struct {
		level string
		want  string
	}{
		{LevelCloseFriend, ReminderTypeCloseFriend3d},
		{LevelFriend, ReminderTypeFriend7d},
		{LevelMatched, ReminderTypeMatched14d},
		{LevelStranger, ""}, // stranger 无提醒
	}
	for _, c := range cases {
		got := ReminderTypeForLevel(c.level)
		if got != c.want {
			t.Errorf("level=%s → type=%s, want %s", c.level, got, c.want)
		}
	}
}

// ===== ReminderThresholdDays =====

func TestReminderThresholdDays(t *testing.T) {
	cases := []struct {
		level string
		want  int
	}{
		{LevelCloseFriend, 3},
		{LevelFriend, 7},
		{LevelMatched, 14},
		{LevelStranger, 0},
	}
	for _, c := range cases {
		got := ReminderThresholdDays(c.level)
		if got != c.want {
			t.Errorf("level=%s → days=%d, want %d", c.level, got, c.want)
		}
	}
}
