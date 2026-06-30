// Package service 实现业务逻辑层。AI原生产品：80%确定性代码（硬规则P6/P10）。
// 记忆回廊：互动时间线/高光回顾/分享/检索/里程碑触发。纯确定性，不调用LLM。
// 多租户隔离：所有查询强制校验 user_id 是互动参与方（硬规则#12，AC-29.4）。
package service

import (
	"errors"
	"strings"
	"time"

	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/repository"
)

// 默认搜索结果上限（REQ-1103：检索延迟<500ms，内存实现确保；限制结果集大小）
const (
	defaultSearchLimit = 20
)

// MemoryService 记忆回廊业务服务。确定性代码，不依赖LLM（硬规则P6/P10）。
// Summary/ReviewText 字段由 AI 轨后续填充，本任务用模板字符串。
type MemoryService struct {
	repo    repository.MemoryRepository
	nowFunc func() time.Time // 可注入时间，便于测试里程碑天数触发
}

// NewMemoryService 创建记忆回廊服务。
func NewMemoryService(repo repository.MemoryRepository) *MemoryService {
	return &MemoryService{
		repo:    repo,
		nowFunc: time.Now,
	}
}

// SetNowFunc 注入时间函数，用于测试里程碑天数触发（AC-30.1：7/30/100天）。
// 生产环境不应调用，使用默认 time.Now。
func (s *MemoryService) SetNowFunc(f func() time.Time) {
	s.nowFunc = f
}

// GetTimeline 获取与某用户的互动时间线（REQ-1101，AC-29）。
// 多租户隔离：viewerID 必须是互动参与方（硬规则#12，AC-29.4）。
// 返回 visible=true 的节点，按 OccurredAt 倒序。
func (s *MemoryService) GetTimeline(viewerID, peerID string) ([]*model.InteractionNode, error) {
	if err := s.checkPair(viewerID, peerID); err != nil {
		return nil, err
	}
	return s.repo.ListInteractionNodesByPair(viewerID, peerID)
}

// ListHighlights 获取高光回顾列表（REQ-1102，AC-30）。
// 多租户隔离：viewerID 必须是互动参与方（硬规则#12）。
// 返回该关系对的所有里程碑，按 TriggeredAt 倒序。
func (s *MemoryService) ListHighlights(viewerID, peerID string) ([]*model.Milestone, error) {
	if err := s.checkPair(viewerID, peerID); err != nil {
		return nil, err
	}
	relationID := model.RelationID(viewerID, peerID)
	return s.repo.ListMilestonesByRelation(relationID)
}

// ShareHighlight 分享高光回顾卡片（REQ-1102，AC-30.3）。
// 多租户隔离：viewerID 必须是里程碑所属关系对的参与方（硬规则#12）。
// 幂等：已分享的里程碑重复请求直接返回（硬规则#45）。
// 返回更新后的里程碑（含 shared=true）。
func (s *MemoryService) ShareHighlight(viewerID, peerID, milestoneID string) (*model.Milestone, error) {
	if err := s.checkPair(viewerID, peerID); err != nil {
		return nil, err
	}
	m, err := s.repo.FindMilestone(milestoneID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "高光回顾不存在",
				"里程碑ID无效", "请检查ID或刷新高光列表")
		}
		return nil, err
	}
	// 多租户隔离：里程碑必须属于该关系对（AC-29.4）
	expectedRelation := model.RelationID(viewerID, peerID)
	if m.RelationID != expectedRelation {
		return nil, apierrors.New("FORBIDDEN", "无权分享此高光回顾",
			"里程碑不属于该关系对（多租户隔离硬规则#12）",
			"请确认你与对方存在该高光回顾")
	}
	// 幂等：已分享直接返回（硬规则#45）
	if m.Shared {
		return m, nil
	}
	m.MarkShared()
	if err := s.repo.UpdateMilestone(m); err != nil {
		return nil, err
	}
	return m, nil
}

// SearchMemory 关系记忆检索（REQ-1103，AC-31）。
// MVP 用关键词匹配 Summary（不支持语义搜索，AI轨后续实现）。
// 多租户隔离：仅返回 viewerID 参与的互动节点（硬规则#12）。
// 大小写不敏感，限制结果集 defaultSearchLimit。
func (s *MemoryService) SearchMemory(viewerID, query string) ([]*model.InteractionNode, error) {
	if strings.TrimSpace(query) == "" {
		return nil, apierrors.New("VALIDATION_ERROR", "查询不能为空",
			"q 参数为空", "请输入检索关键词")
	}
	all, err := s.repo.ListInteractionNodesByUser(viewerID)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(query)
	var result []*model.InteractionNode
	for _, n := range all {
		if strings.Contains(strings.ToLower(n.Summary), q) {
			result = append(result, n)
			if len(result) >= defaultSearchLimit {
				break
			}
		}
	}
	if result == nil {
		result = []*model.InteractionNode{}
	}
	return result, nil
}

// HideInteractionNode 隐藏互动节点（AC-29.3：用户可删除/隐藏任意节点）。
// 多租户隔离：viewerID 必须是节点参与方（硬规则#12）。
func (s *MemoryService) HideInteractionNode(viewerID, nodeID string) error {
	n, err := s.repo.FindInteractionNode(nodeID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apierrors.New("NOT_FOUND", "互动节点不存在",
				"节点ID无效", "请检查ID或刷新时间线")
		}
		return err
	}
	if !n.InvolvesUser(viewerID) {
		return apierrors.New("FORBIDDEN", "无权隐藏此节点",
			"用户非该互动参与方（多租户隔离硬规则#12）",
			"只能隐藏自己参与的互动")
	}
	n.Hide()
	return s.repo.UpdateInteractionNode(n)
}

// RecordInteraction 记录互动并触发里程碑检查（REQ-1101/1102）。
// 每次有意义的互动（≥5轮）调用：创建互动节点 + 检查里程碑触发。
// 返回新触发的里程碑列表（可能为空，幂等：已触发的不再重复）。
// nodeType 由调用方决定（first_chat/common_topic/relationship_upgrade/highlight）。
func (s *MemoryService) RecordInteraction(userA, userB, nodeType string, roundCount int, occurredAt time.Time) (*model.InteractionNode, []*model.Milestone, error) {
	if err := s.checkPair(userA, userB); err != nil {
		return nil, nil, err
	}
	node, err := model.NewInteractionNode(userA, userB, nodeType, roundCount, occurredAt)
	if err != nil {
		return nil, nil, apierrors.New("VALIDATION_ERROR", "互动节点类型无效",
			err.Error(), "请检查互动类型")
	}
	if err := s.repo.CreateInteractionNode(node); err != nil {
		return nil, nil, err
	}
	// 触发里程碑检查（AC-30.1）
	triggered, err := s.triggerMilestones(userA, userB, roundCount, occurredAt)
	if err != nil {
		return node, nil, err
	}
	return node, triggered, nil
}

// triggerMilestones 里程碑触发引擎（AC-30.1：50/100/500轮，7/30/100天）。
// 幂等：检查该关系对是否已存在同类型里程碑，存在则不重复触发（硬规则#45）。
// daysKnown 从首个互动节点计算（含 hidden 节点，作为相识起点）。
func (s *MemoryService) triggerMilestones(userA, userB string, roundCount int, occurredAt time.Time) ([]*model.Milestone, error) {
	relationID := model.RelationID(userA, userB)
	now := s.nowFunc()

	// 计算相识天数（从首个互动节点起）
	var daysKnown int
	if firstAt, err := s.repo.FirstInteractionAt(userA, userB); err == nil {
		daysKnown = int(now.Sub(firstAt).Hours() / 24)
	}

	var triggered []*model.Milestone
	for _, mType := range model.AllMilestoneTypes() {
		shouldFire, threshold := s.shouldFireMilestone(mType, roundCount, daysKnown)
		if !shouldFire {
			continue
		}
		// 幂等检查：已存在则跳过（AC-30.1）
		if _, err := s.repo.FindMilestoneByRelation(relationID, mType); err == nil {
			continue // 已触发，跳过
		} else if !errors.Is(err, repository.ErrNotFound) {
			return triggered, err
		}
		m, err := model.NewMilestone(relationID, mType, now, roundCount, daysKnown)
		if err != nil {
			return triggered, err
		}
		// 使用 threshold 仅为日志/可读性，ReviewText 模板已用 roundCount/daysKnown
		_ = threshold
		if err := s.repo.CreateMilestone(m); err != nil {
			// 并发创建可能触发 ErrDuplicate，视为已触发，跳过
			if errors.Is(err, repository.ErrDuplicate) {
				continue
			}
			return triggered, err
		}
		triggered = append(triggered, m)
	}
	return triggered, nil
}

// shouldFireMilestone 判断里程碑类型是否应触发（AC-30.1）。
// rounds 类型：roundCount >= threshold；days 类型：daysKnown >= threshold。
func (s *MemoryService) shouldFireMilestone(mType string, roundCount, daysKnown int) (bool, int) {
	threshold := model.MilestoneThreshold(mType)
	category := model.MilestoneCategory(mType)
	switch category {
	case model.MilestoneCategoryRounds:
		return roundCount >= threshold, threshold
	case model.MilestoneCategoryDays:
		return daysKnown >= threshold, threshold
	}
	return false, 0
}

// TriggerMilestones 公开的里程碑触发入口（供外部调用，如定时任务/事件回调）。
// 多租户隔离：校验双方 user_id 非空。
func (s *MemoryService) TriggerMilestones(userA, userB string, roundCount int) ([]*model.Milestone, error) {
	if err := s.checkPair(userA, userB); err != nil {
		return nil, err
	}
	return s.triggerMilestones(userA, userB, roundCount, s.nowFunc())
}

// checkPair 校验双方 user_id 非空且不同（多租户隔离基础）。
func (s *MemoryService) checkPair(userA, userB string) error {
	if userA == "" || userB == "" {
		return apierrors.New("VALIDATION_ERROR", "用户ID不能为空",
			"user_a 或 user_b 为空", "请提供双方用户ID")
	}
	if userA == userB {
		return apierrors.New("VALIDATION_ERROR", "不能与自己互动",
			"双方用户ID相同", "请选择不同的对方")
	}
	return nil
}
