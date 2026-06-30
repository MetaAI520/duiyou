package service

import (
	"testing"
	"time"

	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/repository"
)

// newMemoryService 创建测试用记忆回廊服务。
func newMemoryService(t *testing.T) (*MemoryService, *repository.MemoryMemoryRepo) {
	t.Helper()
	repo := repository.NewMemoryMemoryRepo()
	svc := NewMemoryService(repo)
	return svc, repo
}

// findMilestoneType 在触发结果中查找指定类型
func hasMilestoneType(list []*model.Milestone, mType string) bool {
	for _, m := range list {
		if m.Type == mType {
			return true
		}
	}
	return false
}

// seedFirstInteraction 直接通过 repo 创建首个互动节点（绕过 RecordInteraction 的触发逻辑，
// 便于单独测试 TriggerMilestones 的天数触发）。
func seedFirstInteraction(t *testing.T, repo *repository.MemoryMemoryRepo, userA, userB string, at time.Time) {
	t.Helper()
	node, err := model.NewInteractionNode(userA, userB, model.InteractionTypeFirstChat, 5, at)
	if err != nil {
		t.Fatalf("seed node: %v", err)
	}
	if err := repo.CreateInteractionNode(node); err != nil {
		t.Fatalf("save seed node: %v", err)
	}
}

// ===== GetTimeline (REQ-1101, AC-29) =====

func TestGetTimeline_Success(t *testing.T) {
	svc, _ := newMemoryService(t)
	now := time.Now()
	_, _, _ = svc.RecordInteraction("u_a", "u_b", model.InteractionTypeFirstChat, 5, now)
	_, _, _ = svc.RecordInteraction("u_a", "u_b", model.InteractionTypeCommonTopic, 10, now.Add(time.Hour))
	got, err := svc.GetTimeline("u_a", "u_b")
	if err != nil {
		t.Fatalf("timeline failed: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len=%d, want 2", len(got))
	}
	// 倒序：后发生的在前
	if got[0].RoundCount != 10 {
		t.Errorf("first round=%d, want 10 (倒序)", got[0].RoundCount)
	}
}

func TestGetTimeline_OnlyVisible(t *testing.T) {
	svc, _ := newMemoryService(t)
	node, _, _ := svc.RecordInteraction("u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	_ = svc.HideInteractionNode("u_a", node.ID)
	got, _ := svc.GetTimeline("u_a", "u_b")
	if len(got) != 0 {
		t.Errorf("len=%d, want 0 (隐藏后不返回 AC-29.3)", len(got))
	}
}

func TestGetTimeline_MultiTenantIsolation(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, _, _ = svc.RecordInteraction("u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	// u_outsider 查询 u_a/u_b 的时间线
	got, _ := svc.GetTimeline("u_outsider", "u_a")
	if len(got) != 0 {
		t.Errorf("outsider got %d nodes, want 0 (AC-29.4 仅双方可见)", len(got))
	}
}

func TestGetTimeline_SameUser_ValidationError(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, err := svc.GetTimeline("u_a", "u_a")
	if err == nil {
		t.Fatal("expected error for same user")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "VALIDATION_ERROR" {
		t.Errorf("err=%v, want VALIDATION_ERROR", err)
	}
}

// ===== ListHighlights (REQ-1102, AC-30) =====

func TestListHighlights_Success(t *testing.T) {
	svc, _ := newMemoryService(t)
	// 50轮 → 触发 rounds_50
	_, triggered, _ := svc.RecordInteraction("u_a", "u_b", model.InteractionTypeCommonTopic, 50, time.Now())
	if !hasMilestoneType(triggered, model.MilestoneTypeRounds50) {
		t.Errorf("triggered=%v, want rounds_50", triggered)
	}
	got, err := svc.ListHighlights("u_a", "u_b")
	if err != nil {
		t.Fatalf("highlights failed: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("len=%d, want 1", len(got))
	}
}

func TestListHighlights_Empty(t *testing.T) {
	svc, _ := newMemoryService(t)
	got, _ := svc.ListHighlights("u_a", "u_b")
	if len(got) != 0 {
		t.Errorf("len=%d, want 0", len(got))
	}
}

func TestListHighlights_MultiTenantIsolation(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, _, _ = svc.RecordInteraction("u_a", "u_b", model.InteractionTypeCommonTopic, 50, time.Now())
	// u_outsider 查询 u_a/u_b 的高光
	got, _ := svc.ListHighlights("u_outsider", "u_a")
	if len(got) != 0 {
		t.Errorf("outsider got %d milestones, want 0 (AC-29.4)", len(got))
	}
}

// ===== ShareHighlight (REQ-1102, AC-30.3, 幂等硬规则#45) =====

func TestShareHighlight_Success(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, _, _ = svc.RecordInteraction("u_a", "u_b", model.InteractionTypeCommonTopic, 50, time.Now())
	ms, _ := svc.ListHighlights("u_a", "u_b")
	m, err := svc.ShareHighlight("u_a", "u_b", ms[0].ID)
	if err != nil {
		t.Fatalf("share failed: %v", err)
	}
	if !m.Shared {
		t.Error("shared should be true (AC-30.3)")
	}
}

func TestShareHighlight_Idempotent(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, _, _ = svc.RecordInteraction("u_a", "u_b", model.InteractionTypeCommonTopic, 50, time.Now())
	ms, _ := svc.ListHighlights("u_a", "u_b")
	// 第一次分享
	_, _ = svc.ShareHighlight("u_a", "u_b", ms[0].ID)
	// 重复分享应幂等返回，不报错
	m2, err := svc.ShareHighlight("u_a", "u_b", ms[0].ID)
	if err != nil {
		t.Fatalf("idempotent share failed: %v", err)
	}
	if !m2.Shared {
		t.Error("should remain shared (幂等硬规则#45)")
	}
}

func TestShareHighlight_NotFound(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, err := svc.ShareHighlight("u_a", "u_b", "ms_nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent milestone")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "NOT_FOUND" {
		t.Errorf("err=%v, want NOT_FOUND", err)
	}
}

func TestShareHighlight_NotInRelation_Forbidden(t *testing.T) {
	svc, _ := newMemoryService(t)
	// u_a/u_b 触发里程碑
	_, _, _ = svc.RecordInteraction("u_a", "u_b", model.InteractionTypeCommonTopic, 50, time.Now())
	ms, _ := svc.ListHighlights("u_a", "u_b")
	// u_a/u_c 试图分享 u_a/u_b 的里程碑（relation_id 不匹配）
	_, err := svc.ShareHighlight("u_a", "u_c", ms[0].ID)
	if err == nil {
		t.Fatal("expected forbidden for mismatched relation")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "FORBIDDEN" {
		t.Errorf("err=%v, want FORBIDDEN (多租户隔离 AC-29.4)", err)
	}
}

// ===== SearchMemory (REQ-1103, AC-31) =====

func TestSearchMemory_KeywordMatch(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, _, _ = svc.RecordInteraction("u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	_, _, _ = svc.RecordInteraction("u_a", "u_c", model.InteractionTypeCommonTopic, 5, time.Now())
	// 搜索"首次"应只匹配 first_chat 节点
	got, err := svc.SearchMemory("u_a", "首次")
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("len=%d, want 1 (匹配首次对话)", len(got))
	}
	if got[0].Summary != "首次对话" {
		t.Errorf("summary=%s, want 首次对话", got[0].Summary)
	}
}

func TestSearchMemory_NoMatch(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, _, _ = svc.RecordInteraction("u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	got, _ := svc.SearchMemory("u_a", "不存在的关键词")
	if len(got) != 0 {
		t.Errorf("len=%d, want 0 (无匹配)", len(got))
	}
}

func TestSearchMemory_EmptyQuery_ValidationError(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, err := svc.SearchMemory("u_a", "")
	if err == nil {
		t.Fatal("expected error for empty query")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "VALIDATION_ERROR" {
		t.Errorf("err=%v, want VALIDATION_ERROR", err)
	}
}

func TestSearchMemory_MultiTenantIsolation(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, _, _ = svc.RecordInteraction("u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	// u_outsider 搜索不应返回 u_a 的节点
	got, _ := svc.SearchMemory("u_outsider", "首次")
	if len(got) != 0 {
		t.Errorf("outsider got %d, want 0 (多租户隔离)", len(got))
	}
}

// ===== HideInteractionNode (AC-29.3) =====

func TestHideInteractionNode_Success(t *testing.T) {
	svc, _ := newMemoryService(t)
	node, _, _ := svc.RecordInteraction("u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	if err := svc.HideInteractionNode("u_a", node.ID); err != nil {
		t.Fatalf("hide failed: %v", err)
	}
	got, _ := svc.GetTimeline("u_a", "u_b")
	if len(got) != 0 {
		t.Errorf("len=%d, want 0 after hide (AC-29.3)", len(got))
	}
}

func TestHideInteractionNode_NotParticipant_Forbidden(t *testing.T) {
	svc, _ := newMemoryService(t)
	node, _, _ := svc.RecordInteraction("u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	err := svc.HideInteractionNode("u_outsider", node.ID)
	if err == nil {
		t.Fatal("expected forbidden for outsider")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "FORBIDDEN" {
		t.Errorf("err=%v, want FORBIDDEN (多租户隔离)", err)
	}
}

func TestHideInteractionNode_NotFound(t *testing.T) {
	svc, _ := newMemoryService(t)
	err := svc.HideInteractionNode("u_a", "in_nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent node")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "NOT_FOUND" {
		t.Errorf("err=%v, want NOT_FOUND", err)
	}
}

// ===== RecordInteraction + 里程碑触发引擎 (AC-30.1) =====

func TestRecordInteraction_CreatesNodeAndTriggersMilestone(t *testing.T) {
	svc, _ := newMemoryService(t)
	node, triggered, err := svc.RecordInteraction("u_a", "u_b", model.InteractionTypeCommonTopic, 50, time.Now())
	if err != nil {
		t.Fatalf("record failed: %v", err)
	}
	if node == nil {
		t.Fatal("node should not be nil")
	}
	if node.Summary != "发现共同话题" {
		t.Errorf("summary=%s, want 发现共同话题 (模板)", node.Summary)
	}
	if !hasMilestoneType(triggered, model.MilestoneTypeRounds50) {
		t.Errorf("triggered=%v, want rounds_50 (AC-30.1)", triggered)
	}
}

func TestRecordInteraction_Below50_NoMilestone(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, triggered, _ := svc.RecordInteraction("u_a", "u_b", model.InteractionTypeCommonTopic, 49, time.Now())
	if len(triggered) != 0 {
		t.Errorf("triggered=%d, want 0 (49轮<50阈值)", len(triggered))
	}
}

func TestRecordInteraction_InvalidType_ValidationError(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, _, err := svc.RecordInteraction("u_a", "u_b", "bogus", 5, time.Now())
	if err == nil {
		t.Fatal("expected error for invalid type")
	}
	apiErr, ok := err.(*apierrors.APIError)
	if !ok || apiErr.Code != "VALIDATION_ERROR" {
		t.Errorf("err=%v, want VALIDATION_ERROR (硬规则#44)", err)
	}
}

// ===== 里程碑触发：轮次 50/100/500 (AC-30.1) =====

func TestMilestoneTrigger_Rounds50(t *testing.T) {
	svc, _ := newMemoryService(t)
	triggered, err := svc.TriggerMilestones("u_a", "u_b", 50)
	if err != nil {
		t.Fatalf("trigger failed: %v", err)
	}
	if !hasMilestoneType(triggered, model.MilestoneTypeRounds50) {
		t.Errorf("triggered=%v, want rounds_50", triggered)
	}
	if hasMilestoneType(triggered, model.MilestoneTypeRounds100) {
		t.Error("rounds_100 should NOT trigger at 50 rounds")
	}
}

func TestMilestoneTrigger_Rounds100_OnlyRounds100(t *testing.T) {
	// 100轮：仅触发 rounds_100（rounds_50 应已在之前触发，此处首次调用幂等检查）
	svc, _ := newMemoryService(t)
	// 先触发 rounds_50
	_, _ = svc.TriggerMilestones("u_a", "u_b", 50)
	// 再到 100 轮
	triggered, _ := svc.TriggerMilestones("u_a", "u_b", 100)
	if !hasMilestoneType(triggered, model.MilestoneTypeRounds100) {
		t.Errorf("triggered=%v, want rounds_100", triggered)
	}
	if hasMilestoneType(triggered, model.MilestoneTypeRounds50) {
		t.Error("rounds_50 should NOT re-trigger (幂等 AC-30.1)")
	}
}

func TestMilestoneTrigger_Rounds500_AllRoundsMilestones(t *testing.T) {
	// 500轮：首次触发应一次性产生 rounds_50/100/500 三个里程碑
	svc, _ := newMemoryService(t)
	triggered, _ := svc.TriggerMilestones("u_a", "u_b", 500)
	if !hasMilestoneType(triggered, model.MilestoneTypeRounds50) {
		t.Error("rounds_50 should trigger at 500 (首次)")
	}
	if !hasMilestoneType(triggered, model.MilestoneTypeRounds100) {
		t.Error("rounds_100 should trigger at 500 (首次)")
	}
	if !hasMilestoneType(triggered, model.MilestoneTypeRounds500) {
		t.Error("rounds_500 should trigger at 500")
	}
}

// ===== 里程碑触发：天数 7/30/100 (AC-30.1) =====
// 天数里程碑测试通过 repo 直接种子首个互动节点，绕过 RecordInteraction 内部触发，
// 以便独立验证 TriggerMilestones 的天数触发逻辑。

func TestMilestoneTrigger_Days7(t *testing.T) {
	svc, repo := newMemoryService(t)
	// 首个互动在 8 天前 → daysKnown=8 >= 7
	seedFirstInteraction(t, repo, "u_a", "u_b", time.Now().Add(-8*24*time.Hour))
	// roundCount=5 < 50（不触发轮次里程碑），仅检查天数
	triggered, _ := svc.TriggerMilestones("u_a", "u_b", 5)
	if !hasMilestoneType(triggered, model.MilestoneTypeDays7) {
		t.Errorf("triggered=%v, want days_7 (8天相识)", triggered)
	}
}

func TestMilestoneTrigger_Days30(t *testing.T) {
	svc, repo := newMemoryService(t)
	// 首个互动在 31 天前 → daysKnown=31 >= 7 且 >= 30
	seedFirstInteraction(t, repo, "u_a", "u_b", time.Now().Add(-31*24*time.Hour))
	triggered, _ := svc.TriggerMilestones("u_a", "u_b", 5)
	if !hasMilestoneType(triggered, model.MilestoneTypeDays30) {
		t.Errorf("triggered=%v, want days_30 (31天相识)", triggered)
	}
	if !hasMilestoneType(triggered, model.MilestoneTypeDays7) {
		t.Error("days_7 should also trigger (首次, 31天>=7)")
	}
}

func TestMilestoneTrigger_Days100(t *testing.T) {
	svc, repo := newMemoryService(t)
	// 首个互动在 101 天前 → daysKnown=101 >= 7/30/100
	seedFirstInteraction(t, repo, "u_a", "u_b", time.Now().Add(-101*24*time.Hour))
	triggered, _ := svc.TriggerMilestones("u_a", "u_b", 5)
	if !hasMilestoneType(triggered, model.MilestoneTypeDays100) {
		t.Errorf("triggered=%v, want days_100 (101天相识)", triggered)
	}
	if !hasMilestoneType(triggered, model.MilestoneTypeDays7) {
		t.Error("days_7 should also trigger (首次, 101天>=7)")
	}
	if !hasMilestoneType(triggered, model.MilestoneTypeDays30) {
		t.Error("days_30 should also trigger (首次, 101天>=30)")
	}
}

func TestMilestoneTrigger_Days_Below7_NoDayMilestone(t *testing.T) {
	svc, repo := newMemoryService(t)
	// 首个互动在 3 天前 → daysKnown=3 < 7，不触发任何天数里程碑
	seedFirstInteraction(t, repo, "u_a", "u_b", time.Now().Add(-3*24*time.Hour))
	triggered, _ := svc.TriggerMilestones("u_a", "u_b", 5)
	for _, m := range triggered {
		if model.MilestoneCategory(m.Type) == model.MilestoneCategoryDays {
			t.Errorf("day milestone %s should NOT trigger at 3 days", m.Type)
		}
	}
}

// ===== 里程碑幂等 (AC-30.1) =====

func TestMilestoneTrigger_Idempotent_NotDuplicated(t *testing.T) {
	svc, _ := newMemoryService(t)
	// 第一次触发 rounds_50
	t1, _ := svc.TriggerMilestones("u_a", "u_b", 50)
	if len(t1) != 1 {
		t.Fatalf("first trigger len=%d, want 1", len(t1))
	}
	// 再次触发 50 轮 → 不应重复创建
	t2, _ := svc.TriggerMilestones("u_a", "u_b", 50)
	if hasMilestoneType(t2, model.MilestoneTypeRounds50) {
		t.Error("rounds_50 should NOT re-trigger (幂等 AC-30.1)")
	}
	// 仓储中应只有1个里程碑
	ms, _ := svc.repo.(*repository.MemoryMemoryRepo).ListMilestonesByRelation(model.RelationID("u_a", "u_b"))
	if len(ms) != 1 {
		t.Errorf("milestones in repo=%d, want 1 (幂等)", len(ms))
	}
}

func TestMilestoneTrigger_RoundsAndDays_IndependentIdempotency(t *testing.T) {
	svc, repo := newMemoryService(t)
	// 首个互动 100 天前（通过 repo 种子，绕过 RecordInteraction 内部触发）
	seedFirstInteraction(t, repo, "u_a", "u_b", time.Now().Add(-100*24*time.Hour))
	// 500轮 + 100天 → 首次触发应一次性产生全部6个里程碑
	t1, _ := svc.TriggerMilestones("u_a", "u_b", 500)
	if len(t1) != 6 {
		t.Errorf("first trigger len=%d, want 6 (3 rounds + 3 days)", len(t1))
	}
	// 再次触发 → 全部幂等，不重复
	t2, _ := svc.TriggerMilestones("u_a", "u_b", 500)
	if len(t2) != 0 {
		t.Errorf("second trigger len=%d, want 0 (全部幂等)", len(t2))
	}
}

// ===== shouldFireMilestone (内部逻辑边界) =====

func TestShouldFireMilestone_RoundsBoundary(t *testing.T) {
	svc, _ := newMemoryService(t)
	// 正好 50 → 触发
	fire, _ := svc.shouldFireMilestone(model.MilestoneTypeRounds50, 50, 0)
	if !fire {
		t.Error("50 rounds should fire rounds_50 (边界含等号)")
	}
	// 49 → 不触发
	fire, _ = svc.shouldFireMilestone(model.MilestoneTypeRounds50, 49, 0)
	if fire {
		t.Error("49 rounds should NOT fire rounds_50")
	}
}

func TestShouldFireMilestone_DaysBoundary(t *testing.T) {
	svc, _ := newMemoryService(t)
	// 正好 7 天 → 触发
	fire, _ := svc.shouldFireMilestone(model.MilestoneTypeDays7, 0, 7)
	if !fire {
		t.Error("7 days should fire days_7 (边界含等号)")
	}
	// 6 天 → 不触发
	fire, _ = svc.shouldFireMilestone(model.MilestoneTypeDays7, 0, 6)
	if fire {
		t.Error("6 days should NOT fire days_7")
	}
}

// ===== checkPair 校验 =====

func TestCheckPair_EmptyUser(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, err := svc.GetTimeline("", "u_b")
	if err == nil {
		t.Fatal("expected error for empty user")
	}
}

func TestCheckPair_SameUser(t *testing.T) {
	svc, _ := newMemoryService(t)
	_, _, err := svc.RecordInteraction("u_a", "u_a", model.InteractionTypeFirstChat, 5, time.Now())
	if err == nil {
		t.Fatal("expected error for same user")
	}
}

// ===== SetNowFunc 注入时间测试 =====

func TestSetNowFunc_AffectsDayCalculation(t *testing.T) {
	svc, _ := newMemoryService(t)
	// 首个互动在 5 天前
	firstAt := time.Now().Add(-5 * 24 * time.Hour)
	_, _, _ = svc.RecordInteraction("u_a", "u_b", model.InteractionTypeFirstChat, 5, firstAt)
	// 注入未来时间：now 推进到 8 天后（总 13 天相识）
	futureNow := time.Now().Add(8 * 24 * time.Hour)
	svc.SetNowFunc(func() time.Time { return futureNow })
	// 触发：13天 >= 7 → days_7
	triggered, _ := svc.TriggerMilestones("u_a", "u_b", 5)
	if !hasMilestoneType(triggered, model.MilestoneTypeDays7) {
		t.Errorf("triggered=%v, want days_7 (注入时间后13天相识)", triggered)
	}
}
