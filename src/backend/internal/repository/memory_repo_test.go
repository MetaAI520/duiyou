package repository

import (
	"errors"
	"testing"
	"time"

	"duiyou/backend/internal/model"
)

// newRepo 创建测试用仓储。
func newRepo() *MemoryMemoryRepo {
	return NewMemoryMemoryRepo()
}

func mustNode(t *testing.T, repo *MemoryMemoryRepo, userA, userB, nodeType string, roundCount int, at time.Time) *model.InteractionNode {
	t.Helper()
	n, err := model.NewInteractionNode(userA, userB, nodeType, roundCount, at)
	if err != nil {
		t.Fatalf("create node: %v", err)
	}
	if err := repo.CreateInteractionNode(n); err != nil {
		t.Fatalf("save node: %v", err)
	}
	return n
}

func mustMilestone(t *testing.T, repo *MemoryMemoryRepo, relationID, mType string, at time.Time) *model.Milestone {
	t.Helper()
	m, err := model.NewMilestone(relationID, mType, at, 50, 7)
	if err != nil {
		t.Fatalf("create milestone: %v", err)
	}
	if err := repo.CreateMilestone(m); err != nil {
		t.Fatalf("save milestone: %v", err)
	}
	return m
}

// ===== CreateInteractionNode =====

func TestCreateInteractionNode_Success(t *testing.T) {
	repo := newRepo()
	n := mustNode(t, repo, "u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	got, err := repo.FindInteractionNode(n.ID)
	if err != nil {
		t.Fatalf("find failed: %v", err)
	}
	if got.ID != n.ID {
		t.Errorf("id=%s, want %s", got.ID, n.ID)
	}
}

func TestCreateInteractionNode_Duplicate(t *testing.T) {
	repo := newRepo()
	n := mustNode(t, repo, "u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	if err := repo.CreateInteractionNode(n); err != ErrDuplicate {
		t.Errorf("err=%v, want ErrDuplicate", err)
	}
}

func TestFindInteractionNode_NotFound(t *testing.T) {
	repo := newRepo()
	_, err := repo.FindInteractionNode("in_nonexistent")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err=%v, want ErrNotFound", err)
	}
}

// ===== ListInteractionNodesByPair (多租户隔离 AC-29.4) =====

func TestListInteractionNodesByPair_OrderAgnostic(t *testing.T) {
	repo := newRepo()
	t1 := time.Now().Add(-2 * time.Hour)
	t2 := time.Now()
	mustNode(t, repo, "u_a", "u_b", model.InteractionTypeFirstChat, 5, t1)
	mustNode(t, repo, "u_a", "u_b", model.InteractionTypeCommonTopic, 10, t2)
	// 顺序无关：(u_a,u_b) 与 (u_b,u_a) 返回相同结果
	got, err := repo.ListInteractionNodesByPair("u_b", "u_a")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len=%d, want 2", len(got))
	}
	// 倒序：t2 在前
	if !got[0].OccurredAt.Equal(t2) {
		t.Errorf("first occurred_at=%v, want %v (倒序)", got[0].OccurredAt, t2)
	}
}

func TestListInteractionNodesByPair_ExcludesOtherPairs(t *testing.T) {
	repo := newRepo()
	mustNode(t, repo, "u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	mustNode(t, repo, "u_a", "u_c", model.InteractionTypeFirstChat, 5, time.Now())
	got, _ := repo.ListInteractionNodesByPair("u_a", "u_b")
	if len(got) != 1 {
		t.Errorf("len=%d, want 1 (仅双方可见 AC-29.4)", len(got))
	}
}

func TestListInteractionNodesByPair_ExcludesHidden(t *testing.T) {
	repo := newRepo()
	n := mustNode(t, repo, "u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	n.Hide()
	_ = repo.UpdateInteractionNode(n)
	got, _ := repo.ListInteractionNodesByPair("u_a", "u_b")
	if len(got) != 0 {
		t.Errorf("len=%d, want 0 (隐藏节点不返回 AC-29.3)", len(got))
	}
}

// ===== ListInteractionNodesByUser (检索用 REQ-1103) =====

func TestListInteractionNodesByUser_MultiplePeers(t *testing.T) {
	repo := newRepo()
	mustNode(t, repo, "u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	mustNode(t, repo, "u_a", "u_c", model.InteractionTypeCommonTopic, 10, time.Now())
	mustNode(t, repo, "u_b", "u_c", model.InteractionTypeFirstChat, 5, time.Now())
	got, _ := repo.ListInteractionNodesByUser("u_a")
	if len(got) != 2 {
		t.Errorf("u_a nodes=%d, want 2 (跨peer)", len(got))
	}
	// u_outsider 不应出现在结果中
	for _, n := range got {
		if !n.InvolvesUser("u_a") {
			t.Errorf("node %s not involving u_a (多租户隔离)", n.ID)
		}
	}
}

// ===== FirstInteractionAt =====

func TestFirstInteractionAt_Earliest(t *testing.T) {
	repo := newRepo()
	early := time.Now().Add(-48 * time.Hour)
	late := time.Now()
	mustNode(t, repo, "u_a", "u_b", model.InteractionTypeCommonTopic, 10, late)
	mustNode(t, repo, "u_a", "u_b", model.InteractionTypeFirstChat, 5, early)
	got, err := repo.FirstInteractionAt("u_a", "u_b")
	if err != nil {
		t.Fatalf("first at failed: %v", err)
	}
	if !got.Equal(early) {
		t.Errorf("first=%v, want %v (earliest)", got, early)
	}
}

func TestFirstInteractionAt_NotFound(t *testing.T) {
	repo := newRepo()
	_, err := repo.FirstInteractionAt("u_a", "u_b")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err=%v, want ErrNotFound", err)
	}
}

func TestFirstInteractionAt_IncludesHidden(t *testing.T) {
	// 天数计算需包含隐藏节点（首个互动即使被隐藏仍作为相识起点）
	repo := newRepo()
	early := time.Now().Add(-48 * time.Hour)
	n := mustNode(t, repo, "u_a", "u_b", model.InteractionTypeFirstChat, 5, early)
	n.Hide()
	_ = repo.UpdateInteractionNode(n)
	got, err := repo.FirstInteractionAt("u_a", "u_b")
	if err != nil {
		t.Fatalf("first at failed: %v", err)
	}
	if !got.Equal(early) {
		t.Errorf("first=%v, want %v (hidden 仍计入相识起点)", got, early)
	}
}

// ===== UpdateInteractionNode =====

func TestUpdateInteractionNode_NotFound(t *testing.T) {
	repo := newRepo()
	n, _ := model.NewInteractionNode("u_a", "u_b", model.InteractionTypeFirstChat, 5, time.Now())
	if err := repo.UpdateInteractionNode(n); err != ErrNotFound {
		t.Errorf("err=%v, want ErrNotFound", err)
	}
}

// ===== CreateMilestone / FindMilestone =====

func TestCreateMilestone_Success(t *testing.T) {
	repo := newRepo()
	m := mustMilestone(t, repo, "u_a:u_b", model.MilestoneTypeRounds50, time.Now())
	got, err := repo.FindMilestone(m.ID)
	if err != nil {
		t.Fatalf("find failed: %v", err)
	}
	if got.ID != m.ID {
		t.Errorf("id=%s, want %s", got.ID, m.ID)
	}
}

func TestCreateMilestone_Duplicate(t *testing.T) {
	repo := newRepo()
	m := mustMilestone(t, repo, "u_a:u_b", model.MilestoneTypeRounds50, time.Now())
	if err := repo.CreateMilestone(m); err != ErrDuplicate {
		t.Errorf("err=%v, want ErrDuplicate", err)
	}
}

func TestFindMilestone_NotFound(t *testing.T) {
	repo := newRepo()
	_, err := repo.FindMilestone("ms_nonexistent")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err=%v, want ErrNotFound", err)
	}
}

// ===== FindMilestoneByRelation (幂等检查 AC-30.1) =====

func TestFindMilestoneByRelation_Found(t *testing.T) {
	repo := newRepo()
	mustMilestone(t, repo, "u_a:u_b", model.MilestoneTypeRounds50, time.Now())
	got, err := repo.FindMilestoneByRelation("u_a:u_b", model.MilestoneTypeRounds50)
	if err != nil {
		t.Fatalf("find by relation failed: %v", err)
	}
	if got.Type != model.MilestoneTypeRounds50 {
		t.Errorf("type=%s, want rounds_50", got.Type)
	}
}

func TestFindMilestoneByRelation_NotFound_IdempotencyCheck(t *testing.T) {
	repo := newRepo()
	// 未触发过 → 返回 ErrNotFound，表示可以触发（幂等检查通过）
	_, err := repo.FindMilestoneByRelation("u_a:u_b", model.MilestoneTypeDays30)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err=%v, want ErrNotFound (未触发可创建)", err)
	}
}

func TestFindMilestoneByRelation_DifferentTypes(t *testing.T) {
	repo := newRepo()
	mustMilestone(t, repo, "u_a:u_b", model.MilestoneTypeRounds50, time.Now())
	// rounds_50 已存在，rounds_100 不存在
	if _, err := repo.FindMilestoneByRelation("u_a:u_b", model.MilestoneTypeRounds100); !errors.Is(err, ErrNotFound) {
		t.Errorf("rounds_100 should not exist yet, err=%v", err)
	}
}

// ===== ListMilestonesByRelation =====

func TestListMilestonesByRelation_DescByTriggeredAt(t *testing.T) {
	repo := newRepo()
	t1 := time.Now().Add(-48 * time.Hour)
	t2 := time.Now()
	mustMilestone(t, repo, "u_a:u_b", model.MilestoneTypeDays7, t1)
	mustMilestone(t, repo, "u_a:u_b", model.MilestoneTypeRounds50, t2)
	got, _ := repo.ListMilestonesByRelation("u_a:u_b")
	if len(got) != 2 {
		t.Fatalf("len=%d, want 2", len(got))
	}
	// 倒序：t2 在前
	if !got[0].TriggeredAt.Equal(t2) {
		t.Errorf("first triggered_at=%v, want %v (倒序)", got[0].TriggeredAt, t2)
	}
}

func TestListMilestonesByRelation_ExcludesOtherRelations(t *testing.T) {
	repo := newRepo()
	mustMilestone(t, repo, "u_a:u_b", model.MilestoneTypeRounds50, time.Now())
	mustMilestone(t, repo, "u_a:u_c", model.MilestoneTypeRounds50, time.Now())
	got, _ := repo.ListMilestonesByRelation("u_a:u_b")
	if len(got) != 1 {
		t.Errorf("len=%d, want 1 (仅该关系对)", len(got))
	}
}

// ===== UpdateMilestone =====

func TestUpdateMilestone_Share(t *testing.T) {
	repo := newRepo()
	m := mustMilestone(t, repo, "u_a:u_b", model.MilestoneTypeRounds50, time.Now())
	m.MarkShared()
	if err := repo.UpdateMilestone(m); err != nil {
		t.Fatalf("update failed: %v", err)
	}
	got, _ := repo.FindMilestone(m.ID)
	if !got.Shared {
		t.Error("shared should be true after update (AC-30.3)")
	}
}

func TestUpdateMilestone_NotFound(t *testing.T) {
	repo := newRepo()
	m, _ := model.NewMilestone("u_a:u_b", model.MilestoneTypeRounds50, time.Now(), 50, 7)
	if err := repo.UpdateMilestone(m); err != ErrNotFound {
		t.Errorf("err=%v, want ErrNotFound", err)
	}
}

// ===== summaryContainsKeyword (REQ-1103 关键词匹配辅助) =====

func TestSummaryContainsKeyword(t *testing.T) {
	if !summaryContainsKeyword("首次对话", "首次") {
		t.Error("首次 should match in 首次对话")
	}
	if !summaryContainsKeyword("发现共同话题", "共同") {
		t.Error("共同 should match in 发现共同话题")
	}
	if summaryContainsKeyword("高光时刻", "不存在") {
		t.Error("不存在 should not match")
	}
	if summaryContainsKeyword("任意", "") {
		t.Error("empty query should not match")
	}
}
