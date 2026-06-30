// Package service 实现业务逻辑层。AI原生产品：80%确定性代码（硬规则P6）。
// 关系管家：梯度计算/互动提醒/关系建议。纯确定性，不调用LLM（AI轨后续替换）。
package service

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"duiyou/backend/internal/model"
	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/repository"
)

// 归一化上限常量（将原始统计值映射到 0-100 维度）
const (
	maxMessages30Days = 100.0 // 100条消息/30天 = 满分
	maxAvgRounds      = 20.0  // 平均20轮 = 满分
	maxDurationDays   = 30.0  // 30天互动时长 = 满分
)

// validLevels 合法等级集合（校验用）
var validLevels = map[string]bool{
	model.LevelStranger:    true,
	model.LevelMatched:     true,
	model.LevelFriend:      true,
	model.LevelCloseFriend: true,
}

// RelationshipAdvice 关系建议（MVP模板，AI轨后续替换）
type RelationshipAdvice struct {
	Topics []string `json:"topics"` // 话题推荐
	Timing string  `json:"timing"`  // 互动时机建议
	Path   string  `json:"path"`    // 关系深化路径
	Source string  `json:"source"`  // template | ai
}

// adviceTemplates 各等级建议模板（MVP，AI轨后续替换）
var adviceTemplates = map[string]*RelationshipAdvice{
	model.LevelStranger: {
		Topics: []string{"试着打个招呼吧", "从简单的自我介绍开始"},
		Timing: "随时都可以",
		Path:   "从陌生人到匹配者",
		Source: "template",
	},
	model.LevelMatched: {
		Topics: []string{"聊聊你们共同的兴趣", "分享最近的生活趣事", "问问对方周末喜欢做什么"},
		Timing: "对方活跃时更容易收到回复",
		Path:   "从匹配者到好友",
		Source: "template",
	},
	model.LevelFriend: {
		Topics: []string{"尝试更深入的话题", "分享彼此的故事和想法", "聊聊最近的工作或学习"},
		Timing: "周末是聊天的好时机",
		Path:   "从好友到密友",
		Source: "template",
	},
	model.LevelCloseFriend: {
		Topics: []string{"保持定期互动", "可以约线下见面", "分享更深层的想法"},
		Timing: "随时都合适",
		Path:   "保持密友关系",
		Source: "template",
	},
}

// reminderContentTemplates 提醒内容模板（MVP，AI轨后续替换为个性化内容）
var reminderContentTemplates = map[string]string{
	model.ReminderTypeCloseFriend3d: "你们已经3天没聊天了，给TA发个消息吧",
	model.ReminderTypeFriend7d:      "已经一周没和TA聊天了，最近怎么样？",
	model.ReminderTypeMatched14d:    "和TA匹配14天了还没聊起来，试着打个招呼吧",
}

// RelationshipService 关系管家业务服务。确定性代码，不依赖LLM（硬规则P6/P10）。
// 多租户隔离：所有操作强制校验 user_id（硬规则#12）。
type RelationshipService struct {
	repo    repository.RelationshipRepository
	nowFunc func() time.Time // 可注入时间，便于测试提醒幂等窗口
}

// NewRelationshipService 创建关系管家服务。
func NewRelationshipService(repo repository.RelationshipRepository) *RelationshipService {
	return &RelationshipService{
		repo:    repo,
		nowFunc: time.Now,
	}
}

// SetNowFunc 注入时间函数，用于测试提醒幂等窗口等时间相关逻辑。
func (s *RelationshipService) SetNowFunc(f func() time.Time) {
	s.nowFunc = f
}

// GetOrCreateGradient 获取或创建关系梯度。不存在则创建默认 matched 梯度。
// 多租户隔离：userID 必须是关系参与者（硬规则#12）。
func (s *RelationshipService) GetOrCreateGradient(userID, targetUserID string) (*model.RelationshipGradient, error) {
	g, err := s.repo.FindGradientByUsers(userID, targetUserID)
	if err == nil {
		if !g.IsUserInRelationship(userID) {
			return nil, apierrors.New("FORBIDDEN", "无权访问此关系",
				"用户非该关系参与者（多租户隔离硬规则#12）", "请确认关系归属")
		}
		return g, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	// 不存在则创建默认 matched 梯度（REQ-1201 AI行为规格-边界）
	g = model.NewRelationshipGradientMatched(userID, targetUserID)
	if err := s.repo.CreateGradient(g); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return s.repo.FindGradientByUsers(userID, targetUserID)
		}
		return nil, err
	}
	return g, nil
}

// GetGradient 获取关系梯度。多租户隔离校验（硬规则#12）。
func (s *RelationshipService) GetGradient(userID, targetUserID string) (*model.RelationshipGradient, error) {
	g, err := s.repo.FindGradientByUsers(userID, targetUserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "关系不存在",
				"未找到与该用户的关系梯度", "请先与对方匹配或互动")
		}
		return nil, err
	}
	if !g.IsUserInRelationship(userID) {
		return nil, apierrors.New("FORBIDDEN", "无权访问此关系",
			"用户非该关系参与者（多租户隔离硬规则#12）", "请确认关系归属")
	}
	return g, nil
}

// AdjustGradient 手动调整关系梯度（manual_override=true，允许任意调整）。
// 多租户隔离：userID 必须是关系参与者（硬规则#12）。
// 校验：level 合法 + score 在 0-100 范围内。
// 要求关系已存在（不存在返回 NOT_FOUND，不自动创建——手动调整语义）。
func (s *RelationshipService) AdjustGradient(userID, targetUserID, level string, score float64) (*model.RelationshipGradient, error) {
	if !validLevels[level] {
		return nil, apierrors.New("VALIDATION_ERROR", "无效的关系等级",
			"level 必须是 stranger/matched/friend/close_friend 之一", "请检查请求参数")
	}
	if score < 0 || score > 100 {
		return nil, apierrors.New("VALIDATION_ERROR", "分数超出范围",
			"score 必须在 0-100 之间", "请检查请求参数")
	}
	// 用 GetGradient 而非 GetOrCreateGradient：手动调整要求关系已存在。
	// 非参与者查询不存在的 (outsider, target) 关系返回 NOT_FOUND，不泄漏关系存在性（多租户隔离硬规则#12）。
	g, err := s.GetGradient(userID, targetUserID)
	if err != nil {
		return nil, err
	}
	g.ApplyManualGradient(level, score, g.Dimensions)
	if err := s.repo.UpdateGradient(g); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "关系不存在",
				"梯度不存在或已删除", "请刷新重试")
		}
		return nil, err
	}
	return g, nil
}

// GetAdvice 获取关系建议（MVP模板，AI轨后续替换）。
// 多租户隔离：userID 必须是关系参与者（硬规则#12）。
func (s *RelationshipService) GetAdvice(userID, targetUserID string) (*RelationshipAdvice, error) {
	g, err := s.GetGradient(userID, targetUserID)
	if err != nil {
		return nil, err
	}
	advice, ok := adviceTemplates[g.Level]
	if !ok {
		advice = adviceTemplates[model.LevelStranger]
	}
	// 返回拷贝避免修改模板
	return &RelationshipAdvice{
		Topics: append([]string{}, advice.Topics...),
		Timing: advice.Timing,
		Path:   advice.Path,
		Source: advice.Source,
	}, nil
}

// UpdateReminderSettings 更新互动提醒偏好。不存在则创建。
// 多租户隔离：settings.UserID 必须与 userID 一致（硬规则#12）。
func (s *RelationshipService) UpdateReminderSettings(userID string, settings *model.ReminderSettings) (*model.ReminderSettings, error) {
	if settings.UserID != userID {
		return nil, apierrors.New("FORBIDDEN", "无权修改他人提醒设置",
			"settings.user_id 与请求者不匹配（多租户隔离硬规则#12）", "只能修改自己的提醒设置")
	}
	existing, err := s.repo.FindReminderSettings(userID)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
		// 不存在则创建（生成唯一 ID）
		settings.ID = "rs_" + uuid.NewString()
		settings.UpdatedAt = s.nowFunc()
		if err := s.repo.CreateReminderSettings(settings); err != nil {
			if errors.Is(err, repository.ErrDuplicate) {
				// 并发创建，走更新
				return s.updateExistingSettings(settings)
			}
			return nil, err
		}
		return settings, nil
	}
	// 存在则更新（保留 ID）
	settings.ID = existing.ID
	settings.UpdatedAt = s.nowFunc()
	return s.updateExistingSettings(settings)
}

// updateExistingSettings 更新已存在的提醒设置。
func (s *RelationshipService) updateExistingSettings(settings *model.ReminderSettings) (*model.ReminderSettings, error) {
	if err := s.repo.UpdateReminderSettings(settings); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "提醒设置不存在",
				"设置不存在或已被删除", "请重试")
		}
		return nil, err
	}
	return settings, nil
}

// GetReminderSettings 获取互动提醒偏好。不存在则创建默认设置。
func (s *RelationshipService) GetReminderSettings(userID string) (*model.ReminderSettings, error) {
	settings, err := s.repo.FindReminderSettings(userID)
	if err == nil {
		return settings, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	// 不存在则创建默认设置
	settings = model.NewReminderSettings(userID)
	if err := s.repo.CreateReminderSettings(settings); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return s.repo.FindReminderSettings(userID)
		}
		return nil, err
	}
	return settings, nil
}

// RecalculateGradient 根据互动统计重新计算关系梯度（状态机硬规则#44）。
// 多租户隔离：userID 必须是关系参与者（硬规则#12）。
// 要求关系已存在（不存在返回 NOT_FOUND——重计算语义要求关系已建立）。
func (s *RelationshipService) RecalculateGradient(userID, targetUserID string, stats model.InteractionStats) (*model.RelationshipGradient, error) {
	// 用 GetGradient 而非 GetOrCreateGradient：重计算要求关系已存在。
	// 非参与者查询不存在的 (outsider, target) 关系返回 NOT_FOUND，不泄漏关系存在性（多租户隔离硬规则#12）。
	g, err := s.GetGradient(userID, targetUserID)
	if err != nil {
		return nil, err
	}
	dims := normalizeStats(stats)
	score := model.CalculateScore(dims)
	g.ApplyAutoGradient(score, dims)
	if err := s.repo.UpdateGradient(g); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "关系不存在",
				"梯度不存在或已删除", "请刷新重试")
		}
		return nil, err
	}
	return g, nil
}

// CheckAndCreateReminder 检查并创建互动提醒（AC-33.1）。
// 根据关系等级判断未互动天数是否超阈值，满足条件则创建提醒。
// 幂等：同一关系同类型3天内不重复发送（AC-33）。
// 返回创建的提醒，或 nil（无需创建/被幂等拦截）。
func (s *RelationshipService) CheckAndCreateReminder(userID, targetUserID string, daysSinceLastInteraction int) (*model.InteractionReminder, error) {
	g, err := s.GetGradient(userID, targetUserID)
	if err != nil {
		return nil, err
	}
	// stranger 无提醒
	threshold := model.ReminderThresholdDays(g.Level)
	if threshold == 0 {
		return nil, nil
	}
	// 未达阈值不提醒
	if daysSinceLastInteraction < threshold {
		return nil, nil
	}
	reminderType := model.ReminderTypeForLevel(g.Level)
	if reminderType == "" {
		return nil, nil
	}
	// 检查提醒设置
	settings, err := s.GetReminderSettings(userID)
	if err != nil {
		return nil, err
	}
	if !settings.IsTypeEnabled(reminderType) {
		return nil, nil // 用户关闭了该类型提醒
	}
	// 幂等检查：3天内不重复
	since := s.nowFunc().Add(-model.ReminderIdempotencyWindow)
	if _, err := s.repo.FindRecentReminder(g.ID, reminderType, since); err == nil {
		return nil, nil // 3天内已发送，幂等拦截
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	// 创建提醒（MVP用模板内容，AI轨后续替换为个性化内容）
	content := reminderContentTemplates[reminderType]
	reminder := model.NewInteractionReminder(g.ID, reminderType, content)
	if err := s.repo.CreateReminder(reminder); err != nil {
		return nil, err
	}
	return reminder, nil
}

// normalizeStats 将互动统计归一化为 0-100 的梯度维度。
// PersonalityFit 默认 0（AI轨填充，本任务默认0）。
func normalizeStats(stats model.InteractionStats) model.GradientDimensions {
	return model.GradientDimensions{
		InteractionFreq:     clampScore(float64(stats.MessageCount30Days) / maxMessages30Days * 100),
		ConversationDepth:   clampScore(stats.AvgRoundsPerConversation / maxAvgRounds * 100),
		PersonalityFit:      0, // AI轨填充，本任务默认0
		InteractionDuration: clampScore(float64(stats.DaysSinceFirstInteraction) / maxDurationDays * 100),
	}
}

// clampScore 限制分数在 0-100 范围内。
func clampScore(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
