package service

import (
	"testing"
	"time"

	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/repository"
)

// newRelationshipService 创建测试用关系管家服务，返回 service 和 repo。
func newRelationshipService(t *testing.T) (*RelationshipService, *repository.MemoryRelationshipRepo) {
	t.Helper()
	repo := repository.NewMemoryRelationshipRepo()
	svc := NewRelationshipService(repo)
	return svc, repo
}

// ===== GetOrCreateGradient =====

func TestGetOrCreateGradient_CreateNew(t *testing.T) {
	svc, _ := newRelationshipService(t)
	g, err := svc.GetOrCreateGradient("u_a", "u_b")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if g.Level != model.LevelMatched {
		t.Errorf("level=%s, want matched (新匹配默认)", g.Level)
	}
	if g.Score != model.ScoreThresholdMatched {
		t.Errorf("score=%v, want %v", g.Score, model.ScoreThresholdMatched)
	}
}

func TestGetOrCreateGradient_ReturnsExisting(t *testing.T) {
	svc, _ := newRelationshipService(t)
	g1, _ := svc.GetOrCreateGradient("u_a", "u_b")
	g2, err := svc.GetOrCreateGradient("u_b", "u_a") // 反向查询
	if err != nil {
		t.Fatalf("get existing failed: %v", err)
	}
	if g1.ID != g2.ID {
		t.Errorf("should return same gradient (顺序无关), g1=%s g2=%s", g1.ID, g2.ID)
	}
}

// ===== GetGradient =====

func TestGetGradient_Success(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	g, err := svc.GetGradient("u_a", "u_b")
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if g.Level != model.LevelMatched {
		t.Errorf("level=%s, want matched", g.Level)
	}
}

func TestGetGradient_NotParticipant_ReturnsNotFound(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	// outsider 查询 (outsider, u_b) 关系：关系不存在，返回 NOT_FOUND
	// 多租户隔离：不泄漏 u_a-u_b 关系的存在性（硬规则#12）
	_, err := svc.GetGradient("u_outsider", "u_b")
	if err == nil {
		t.Fatal("expected error for outsider (多租户隔离硬规则#12)")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "NOT_FOUND" {
		t.Errorf("expected NOT_FOUND (不泄漏关系存在性), got %v", err)
	}
}

func TestGetGradient_GradientNotFound(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, err := svc.GetGradient("u_a", "u_nonexistent")
	if err == nil {
		t.Fatal("expected error for not found")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "NOT_FOUND" {
		t.Errorf("expected NOT_FOUND, got %v", err)
	}
}

// ===== AdjustGradient (手动调整) =====

func TestAdjustGradient_ManualOverride(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b") // matched
	g, err := svc.AdjustGradient("u_a", "u_b", model.LevelCloseFriend, 80)
	if err != nil {
		t.Fatalf("adjust failed: %v", err)
	}
	if g.Level != model.LevelCloseFriend {
		t.Errorf("level=%s, want close_friend", g.Level)
	}
	if g.Score != 80 {
		t.Errorf("score=%v, want 80", g.Score)
	}
	if !g.ManualOverride {
		t.Error("manual_override should be true")
	}
}

func TestAdjustGradient_AllowDowngrade(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	// 先升级
	_, _ = svc.AdjustGradient("u_a", "u_b", model.LevelCloseFriend, 80)
	// 手动降级
	g, err := svc.AdjustGradient("u_a", "u_b", model.LevelMatched, 25)
	if err != nil {
		t.Fatalf("downgrade failed: %v", err)
	}
	if g.Level != model.LevelMatched {
		t.Errorf("level=%s, want matched (手动降级)", g.Level)
	}
}

func TestAdjustGradient_NotParticipant_ReturnsNotFound(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	// outsider 调整 (outsider, u_b) 关系：关系不存在，返回 NOT_FOUND
	// 多租户隔离：不泄漏 u_a-u_b 关系的存在性（硬规则#12）
	_, err := svc.AdjustGradient("u_outsider", "u_b", model.LevelFriend, 50)
	if err == nil {
		t.Fatal("expected NOT_FOUND for outsider")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "NOT_FOUND" {
		t.Errorf("expected NOT_FOUND (不泄漏关系存在性), got %v", err)
	}
}

func TestAdjustGradient_InvalidLevel(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	_, err := svc.AdjustGradient("u_a", "u_b", "invalid_level", 50)
	if err == nil {
		t.Fatal("expected error for invalid level")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "VALIDATION_ERROR" {
		t.Errorf("expected VALIDATION_ERROR, got %v", err)
	}
}

func TestAdjustGradient_InvalidScore(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	_, err := svc.AdjustGradient("u_a", "u_b", model.LevelFriend, 150)
	if err == nil {
		t.Fatal("expected error for score > 100")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "VALIDATION_ERROR" {
		t.Errorf("expected VALIDATION_ERROR, got %v", err)
	}
}

// ===== GetAdvice (MVP模板) =====

func TestGetAdvice_Success(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	advice, err := svc.GetAdvice("u_a", "u_b")
	if err != nil {
		t.Fatalf("get advice failed: %v", err)
	}
	if advice.Source != "template" {
		t.Errorf("source=%s, want template (MVP)", advice.Source)
	}
	if len(advice.Topics) == 0 {
		t.Error("topics should not be empty")
	}
	if advice.Timing == "" {
		t.Error("timing should not be empty")
	}
	if advice.Path == "" {
		t.Error("path should not be empty")
	}
}

func TestGetAdvice_DifferentLevels(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	// matched level advice
	advice1, _ := svc.GetAdvice("u_a", "u_b")
	// upgrade to close_friend
	_, _ = svc.AdjustGradient("u_a", "u_b", model.LevelCloseFriend, 80)
	advice2, _ := svc.GetAdvice("u_a", "u_b")
	if advice1.Path == advice2.Path {
		t.Error("advice should differ by level")
	}
}

func TestGetAdvice_NotParticipant_Forbidden(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	_, err := svc.GetAdvice("u_outsider", "u_b")
	if err == nil {
		t.Fatal("expected FORBIDDEN for outsider")
	}
}

// ===== UpdateReminderSettings =====

func TestUpdateReminderSettings_CreateNew(t *testing.T) {
	svc, _ := newRelationshipService(t)
	settings := &model.ReminderSettings{
		UserID:          "u_a",
		Enabled:         true,
		CloseFriend3dOn: true,
		Friend7dOn:      false,
		Matched14dOn:    true,
	}
	got, err := svc.UpdateReminderSettings("u_a", settings)
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if got.Friend7dOn {
		t.Error("friend_7d should be false")
	}
}

func TestUpdateReminderSettings_UpdateExisting(t *testing.T) {
	svc, _ := newRelationshipService(t)
	settings1 := &model.ReminderSettings{UserID: "u_a", Enabled: true}
	_, _ = svc.UpdateReminderSettings("u_a", settings1)
	settings2 := &model.ReminderSettings{UserID: "u_a", Enabled: false}
	got, err := svc.UpdateReminderSettings("u_a", settings2)
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if got.Enabled {
		t.Error("enabled should be false after update")
	}
}

func TestUpdateReminderSettings_UserIDMismatch(t *testing.T) {
	svc, _ := newRelationshipService(t)
	settings := &model.ReminderSettings{UserID: "u_other"}
	_, err := svc.UpdateReminderSettings("u_a", settings)
	if err == nil {
		t.Fatal("expected error for user_id mismatch")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "FORBIDDEN" {
		t.Errorf("expected FORBIDDEN, got %v", err)
	}
}

// ===== RecalculateGradient (自动计算) =====

func TestRecalculateGradient_Upgrade(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b") // matched
	stats := model.InteractionStats{
		MessageCount30Days:        100,
		AvgRoundsPerConversation:  20,
		DaysSinceFirstInteraction: 30,
	}
	g, err := svc.RecalculateGradient("u_a", "u_b", stats)
	if err != nil {
		t.Fatalf("recalculate failed: %v", err)
	}
	// score = 100*0.3 + 100*0.3 + 0 + 100*0.15 = 75 → close_friend threshold
	// but 75 is in critical zone [75, 77] → no upgrade to close_friend
	// should upgrade to friend (40 <= 75 < 75... wait 75 >= 75 is close_friend)
	// Let's check: LevelFromScore(75) = close_friend
	// But upgrade from matched → friend (threshold 40, 75 > 42 → ok)
	// Then friend → close_friend (threshold 75, 75 <= 77 → critical zone, no upgrade)
	// Actually ApplyAutoGradient checks the immediate next threshold only
	// matched → friend: threshold 40, score 75 > 42 → upgrade to friend? No...
	// ApplyAutoGradient computes desired level = close_friend (rank 3)
	// current = matched (rank 1). desired > current → check threshold for matched (40)
	// 75 > 40 + 2 = 42 → upgrade to close_friend (desired)
	if g.Level != model.LevelCloseFriend {
		t.Errorf("level=%s, want close_friend (score=75, should upgrade)", g.Level)
	}
}

func TestRecalculateGradient_NoDowngrade(t *testing.T) {
	svc, _ := newRelationshipService(t)
	// Set to close_friend via manual override first
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	_, _ = svc.AdjustGradient("u_a", "u_b", model.LevelCloseFriend, 80)
	// Recalculate with low stats (should not downgrade, level locked by manual_override)
	stats := model.InteractionStats{
		MessageCount30Days:        0,
		AvgRoundsPerConversation:  0,
		DaysSinceFirstInteraction: 0,
	}
	g, err := svc.RecalculateGradient("u_a", "u_b", stats)
	if err != nil {
		t.Fatalf("recalculate failed: %v", err)
	}
	if g.Level != model.LevelCloseFriend {
		t.Errorf("level=%s, want close_friend (manual override locks level)", g.Level)
	}
}

func TestRecalculateGradient_NotParticipant_ReturnsNotFound(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	stats := model.InteractionStats{}
	// outsider 重计算 (outsider, u_b) 关系：关系不存在，返回 NOT_FOUND
	// 多租户隔离：不泄漏 u_a-u_b 关系的存在性（硬规则#12）
	_, err := svc.RecalculateGradient("u_outsider", "u_b", stats)
	if err == nil {
		t.Fatal("expected NOT_FOUND for outsider")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "NOT_FOUND" {
		t.Errorf("expected NOT_FOUND (不泄漏关系存在性), got %v", err)
	}
}

// ===== CheckAndCreateReminder (提醒调度+幂等) =====

func TestCheckAndCreateReminder_CloseFriend3Days(t *testing.T) {
	svc, repo := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	_, _ = svc.AdjustGradient("u_a", "u_b", model.LevelCloseFriend, 80)
	// 3天未互动 → 应创建提醒
	reminder, err := svc.CheckAndCreateReminder("u_a", "u_b", 4)
	if err != nil {
		t.Fatalf("check failed: %v", err)
	}
	if reminder == nil {
		t.Fatal("expected reminder for close_friend 3 days")
	}
	if reminder.Type != model.ReminderTypeCloseFriend3d {
		t.Errorf("type=%s, want close_friend_3d", reminder.Type)
	}
	// 验证已存储
	reminders, _ := repo.ListRemindersByRelation(reminder.RelationID)
	if len(reminders) != 1 {
		t.Errorf("stored reminders=%d, want 1", len(reminders))
	}
}

func TestCheckAndCreateReminder_Friend7Days(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	_, _ = svc.AdjustGradient("u_a", "u_b", model.LevelFriend, 50)
	reminder, err := svc.CheckAndCreateReminder("u_a", "u_b", 8)
	if err != nil {
		t.Fatalf("check failed: %v", err)
	}
	if reminder == nil {
		t.Fatal("expected reminder for friend 7 days")
	}
	if reminder.Type != model.ReminderTypeFriend7d {
		t.Errorf("type=%s, want friend_7d", reminder.Type)
	}
}

func TestCheckAndCreateReminder_Matched14Days(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b") // matched
	reminder, err := svc.CheckAndCreateReminder("u_a", "u_b", 15)
	if err != nil {
		t.Fatalf("check failed: %v", err)
	}
	if reminder == nil {
		t.Fatal("expected reminder for matched 14 days")
	}
	if reminder.Type != model.ReminderTypeMatched14d {
		t.Errorf("type=%s, want matched_14d", reminder.Type)
	}
}

func TestCheckAndCreateReminder_Stranger_NoReminder(t *testing.T) {
	svc, _ := newRelationshipService(t)
	// 不创建gradient，直接查询 → NOT_FOUND
	_, err := svc.CheckAndCreateReminder("u_a", "u_b", 100)
	if err == nil {
		t.Fatal("expected error for no gradient")
	}
}

func TestCheckAndCreateReminder_BelowThreshold_NoReminder(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	_, _ = svc.AdjustGradient("u_a", "u_b", model.LevelCloseFriend, 80)
	// 1天未互动 → 不够3天阈值，不提醒
	reminder, err := svc.CheckAndCreateReminder("u_a", "u_b", 1)
	if err != nil {
		t.Fatalf("check failed: %v", err)
	}
	if reminder != nil {
		t.Error("should not create reminder (1 day < 3 day threshold)")
	}
}

func TestCheckAndCreateReminder_Idempotent_Within3Days(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	_, _ = svc.AdjustGradient("u_a", "u_b", model.LevelCloseFriend, 80)
	// 第一次创建提醒
	r1, err := svc.CheckAndCreateReminder("u_a", "u_b", 4)
	if err != nil {
		t.Fatalf("first check failed: %v", err)
	}
	if r1 == nil {
		t.Fatal("expected first reminder")
	}
	// 第二次（3天内）应被幂等拦截，返回 nil
	r2, err := svc.CheckAndCreateReminder("u_a", "u_b", 5)
	if err != nil {
		t.Fatalf("second check failed: %v", err)
	}
	if r2 != nil {
		t.Error("should not create duplicate reminder within 3 days (幂等AC-33)")
	}
}

func TestCheckAndCreateReminder_Idempotent_After3Days(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	_, _ = svc.AdjustGradient("u_a", "u_b", model.LevelCloseFriend, 80)
	// 第一次创建
	r1, _ := svc.CheckAndCreateReminder("u_a", "u_b", 4)
	if r1 == nil {
		t.Fatal("expected first reminder")
	}
	// 推进时间4天，再次检查应创建新提醒
	svc.SetNowFunc(func() time.Time {
		return r1.CreatedAt.Add(4 * 24 * time.Hour)
	})
	r2, err := svc.CheckAndCreateReminder("u_a", "u_b", 8)
	if err != nil {
		t.Fatalf("check after 3 days failed: %v", err)
	}
	if r2 == nil {
		t.Error("should create new reminder after 3 days (幂等窗口外)")
	}
}

func TestCheckAndCreateReminder_DisabledInSettings(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	_, _ = svc.AdjustGradient("u_a", "u_b", model.LevelCloseFriend, 80)
	// 关闭提醒
	settings := &model.ReminderSettings{
		UserID:          "u_a",
		Enabled:         false,
		CloseFriend3dOn: true,
		Friend7dOn:      true,
		Matched14dOn:    true,
	}
	_, _ = svc.UpdateReminderSettings("u_a", settings)
	// 即使满足条件也不应创建
	reminder, err := svc.CheckAndCreateReminder("u_a", "u_b", 4)
	if err != nil {
		t.Fatalf("check failed: %v", err)
	}
	if reminder != nil {
		t.Error("should not create reminder when disabled in settings (AC-33.3)")
	}
}

func TestCheckAndCreateReminder_TypeDisabledInSettings(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	_, _ = svc.AdjustGradient("u_a", "u_b", model.LevelCloseFriend, 80)
	// 关闭 close_friend_3d 提醒类型
	settings := &model.ReminderSettings{
		UserID:          "u_a",
		Enabled:         true,
		CloseFriend3dOn: false,
		Friend7dOn:      true,
		Matched14dOn:    true,
	}
	_, _ = svc.UpdateReminderSettings("u_a", settings)
	reminder, err := svc.CheckAndCreateReminder("u_a", "u_b", 4)
	if err != nil {
		t.Fatalf("check failed: %v", err)
	}
	if reminder != nil {
		t.Error("should not create reminder when type disabled (AC-33.3)")
	}
}

func TestCheckAndCreateReminder_NotParticipant_ReturnsNotFound(t *testing.T) {
	svc, _ := newRelationshipService(t)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	// outsider 检查 (outsider, u_b) 关系：关系不存在，返回 NOT_FOUND
	// 多租户隔离：不泄漏 u_a-u_b 关系的存在性（硬规则#12）
	_, err := svc.CheckAndCreateReminder("u_outsider", "u_b", 10)
	if err == nil {
		t.Fatal("expected NOT_FOUND for outsider")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "NOT_FOUND" {
		t.Errorf("expected NOT_FOUND (不泄漏关系存在性), got %v", err)
	}
}

// ===== normalizeStats (归一化) =====

func TestNormalizeStats_FullScore(t *testing.T) {
	stats := model.InteractionStats{
		MessageCount30Days:        100,
		AvgRoundsPerConversation:  20,
		DaysSinceFirstInteraction: 30,
	}
	dims := normalizeStats(stats)
	if dims.InteractionFreq != 100 {
		t.Errorf("freq=%v, want 100", dims.InteractionFreq)
	}
	if dims.ConversationDepth != 100 {
		t.Errorf("depth=%v, want 100", dims.ConversationDepth)
	}
	if dims.InteractionDuration != 100 {
		t.Errorf("duration=%v, want 100", dims.InteractionDuration)
	}
	if dims.PersonalityFit != 0 {
		t.Errorf("fit=%v, want 0 (AI轨未填充)", dims.PersonalityFit)
	}
}

func TestNormalizeStats_Capped(t *testing.T) {
	stats := model.InteractionStats{
		MessageCount30Days:        200, // 超过100上限
		AvgRoundsPerConversation:  50,  // 超过20上限
		DaysSinceFirstInteraction: 60,  // 超过30上限
	}
	dims := normalizeStats(stats)
	if dims.InteractionFreq != 100 {
		t.Errorf("freq=%v, want 100 (capped)", dims.InteractionFreq)
	}
	if dims.ConversationDepth != 100 {
		t.Errorf("depth=%v, want 100 (capped)", dims.ConversationDepth)
	}
	if dims.InteractionDuration != 100 {
		t.Errorf("duration=%v, want 100 (capped)", dims.InteractionDuration)
	}
}

func TestNormalizeStats_Zero(t *testing.T) {
	stats := model.InteractionStats{}
	dims := normalizeStats(stats)
	if dims.InteractionFreq != 0 || dims.ConversationDepth != 0 || dims.InteractionDuration != 0 {
		t.Errorf("zero stats should give zero dims, got %+v", dims)
	}
}
