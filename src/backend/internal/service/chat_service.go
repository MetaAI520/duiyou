// Package service 实现业务逻辑层。AI原生产品：80%确定性代码（硬规则P6）。
// 聊天系统：消息发送/会话列表/消息列表/撤回/已读/获取会话。纯确定性，不调用LLM。
package service

import (
	"errors"
	"time"

	"duiyou/backend/internal/model"
	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/repository"
)

const (
	// recallWindow 消息撤回时间窗口（AC-17.3：2分钟内可撤回）
	recallWindow = 2 * time.Minute
	// defaultMessageLimit 默认消息列表分页大小
	defaultMessageLimit = 50
	// maxMessageLimit 最大消息列表分页大小
	maxMessageLimit = 100
)

// ChatService 聊天业务服务。确定性代码，不依赖LLM（硬规则P6/P10）。
// 多租户隔离：所有操作强制校验 user_id 是会话参与者（硬规则#12）。
type ChatService struct {
	chatRepo repository.ChatRepository
	nowFunc  func() time.Time // 可注入时间，便于测试撤回2分钟限制（AC-17.3）
}

// NewChatService 创建聊天服务。
func NewChatService(repo repository.ChatRepository) *ChatService {
	return &ChatService{
		chatRepo: repo,
		nowFunc:  time.Now,
	}
}

// SetNowFunc 注入时间函数，用于测试撤回2分钟限制（AC-17.3）等时间相关逻辑。
// 生产环境不应调用，使用默认 time.Now。
func (s *ChatService) SetNowFunc(f func() time.Time) {
	s.nowFunc = f
}

// GetOrCreateConversation 获取或创建会话。已存在则返回，不存在则创建。
// 参与者顺序无关（userA+userB 等价于 userB+userA）。
func (s *ChatService) GetOrCreateConversation(userA, userB, convType string) (*model.Conversation, error) {
	// 先查找是否已存在
	conv, err := s.chatRepo.FindConversationByParticipants(userA, userB, convType)
	if err == nil {
		return conv, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	// 不存在则创建
	conv = model.NewConversation(userA, userB, convType)
	if err := s.chatRepo.CreateConversation(conv); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			// 并发创建，重新查找
			return s.chatRepo.FindConversationByParticipants(userA, userB, convType)
		}
		return nil, err
	}
	return conv, nil
}

// SendMessage 发送消息（AC-17.1：延迟<500ms，内存实现确保）。
// 多租户隔离：senderID 必须是会话参与者（硬规则#12）。
// closed 状态的会话不允许发送消息。
func (s *ChatService) SendMessage(senderID, convID, content, contentType string) (*model.Message, error) {
	if content == "" {
		return nil, apierrors.New("VALIDATION_ERROR", "消息内容不能为空",
			"content 为空", "请输入消息内容")
	}
	conv, err := s.findConvAndCheckParticipant(convID, senderID)
	if err != nil {
		return nil, err
	}
	if conv.Status == model.ConversationStatusClosed {
		return nil, apierrors.New("FORBIDDEN", "会话已关闭",
			"无法向已关闭的会话发送消息", "请新建会话或重新匹配")
	}
	msg := model.NewMessage(convID, senderID, model.SenderTypeHuman, content, contentType)
	if err := s.chatRepo.CreateMessage(msg); err != nil {
		return nil, err
	}
	// 更新会话最后消息 + 增加对方未读数
	conv.UpdateLastMessage(msg.ID, msg.CreatedAt)
	for _, p := range conv.Participants {
		if p != senderID {
			conv.IncrementUnread(p)
		}
	}
	if err := s.chatRepo.UpdateConversation(conv); err != nil {
		return nil, err
	}
	return msg, nil
}

// ListMessages 分页查询会话消息（AC-17.1，最新在前）。
// 多租户隔离：userID 必须是会话参与者（硬规则#12）。
func (s *ChatService) ListMessages(userID, convID string, limit, offset int) ([]*model.Message, error) {
	if _, err := s.findConvAndCheckParticipant(convID, userID); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = defaultMessageLimit
	}
	if limit > maxMessageLimit {
		limit = maxMessageLimit
	}
	return s.chatRepo.ListMessagesByConversation(convID, limit, offset)
}

// ListConversations 查询用户会话列表（按最后消息时间倒序）。
func (s *ChatService) ListConversations(userID string) ([]*model.Conversation, error) {
	return s.chatRepo.ListConversationsByUser(userID)
}

// RecallMessage 撤回消息（AC-17.3：2分钟内可撤回）。
// 校验：发送者本人 + 2分钟内。超时或非本人返回错误。
func (s *ChatService) RecallMessage(userID, messageID string) error {
	msg, err := s.chatRepo.FindMessage(messageID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apierrors.New("NOT_FOUND", "消息不存在",
				"消息ID无效或已删除", "请检查消息ID")
		}
		return err
	}
	// 校验发送者本人（多租户隔离硬规则#12）
	if !msg.IsSentBy(userID) {
		return apierrors.New("FORBIDDEN", "无权撤回此消息",
			"仅发送者本人可撤回消息", "只能撤回自己发送的消息")
	}
	if msg.IsRecalled() {
		return apierrors.New("CONFLICT", "消息已撤回",
			"该消息已处于撤回状态", "无需重复撤回")
	}
	// 校验2分钟内（AC-17.3）
	elapsed := s.nowFunc().Sub(msg.CreatedAt)
	if elapsed > recallWindow {
		return apierrors.New("FORBIDDEN", "撤回超时",
			"消息发送已超过2分钟，无法撤回（AC-17.3）",
			"撤回窗口为2分钟，超时无法撤回")
	}
	msg.Recall()
	return s.chatRepo.UpdateMessage(msg)
}

// MarkRead 标记会话已读（AC-17.2：已读/未读状态）。
// 重置该用户的未读计数 + 标记对方发送的未读消息为已读。
// 多租户隔离：userID 必须是会话参与者（硬规则#12）。
func (s *ChatService) MarkRead(userID, convID string) error {
	conv, err := s.findConvAndCheckParticipant(convID, userID)
	if err != nil {
		return err
	}
	conv.ResetUnread(userID)
	if err := s.chatRepo.UpdateConversation(conv); err != nil {
		return err
	}
	// 标记对方发送的未读消息为已读（取最近100条）
	msgs, err := s.chatRepo.ListMessagesByConversation(convID, maxMessageLimit, 0)
	if err != nil {
		return err
	}
	for _, m := range msgs {
		if m.SenderID == userID {
			continue // 跳过自己发的
		}
		if !m.IsReadBy(userID) {
			m.MarkReadBy(userID)
			if err := s.chatRepo.UpdateMessage(m); err != nil {
				return err
			}
		}
	}
	return nil
}

// GetConversation 获取会话（多租户隔离校验：userID 必须是参与者，硬规则#12）。
// 供 WebSocket handler 获取会话参与者用于消息推送。
func (s *ChatService) GetConversation(userID, convID string) (*model.Conversation, error) {
	return s.findConvAndCheckParticipant(convID, userID)
}

// findConvAndCheckParticipant 查找会话并校验参与者（多租户隔离硬规则#12）。
func (s *ChatService) findConvAndCheckParticipant(convID, userID string) (*model.Conversation, error) {
	conv, err := s.chatRepo.FindConversation(convID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "会话不存在",
				"会话ID无效", "请检查会话ID或刷新会话列表")
		}
		return nil, err
	}
	if !conv.IsParticipant(userID) {
		// 多租户隔离：不泄露会话是否存在，统一返回无权访问
		return nil, apierrors.New("FORBIDDEN", "无权访问此会话",
			"用户非该会话参与者（多租户隔离硬规则#12）",
			"请确认你参与了该会话")
	}
	return conv, nil
}
