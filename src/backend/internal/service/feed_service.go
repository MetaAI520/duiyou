// Package service 实现业务逻辑层。AI原生产品：80%确定性代码（硬规则P6）。
// 动态系统：发布/列表/详情/删除/点赞/评论 + AI策展评分（MVP确定性，AI轨后续替换为人格向量推荐）。
// 多租户隔离：所有操作强制校验 user_id（硬规则#12）。幂等键校验在 service 层兜底（硬规则#45）。
package service

import (
	"errors"
	"math"
	"sort"
	"time"

	"duiyou/backend/internal/model"
	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/repository"
)

// 动态流排序方式（REQ-0701：支持 sort=ai/time，默认 ai 策展）
const (
	SortByAI   = "ai"   // AI策展（MVP用热度加权，AI轨后续替换为人格向量推荐）
	SortByTime = "time" // 时间序
	DefaultSort = SortByAI
)

// recencyWindowHours 近度衰减窗口（7天=168小时，超过7天 recencyScore=0）
const recencyWindowHours = 168.0

// 策展评分权重（MVP确定性，REQ-0701）
const (
	scoreWeightLike    = 0.5 // likeCount 权重
	scoreWeightComment = 0.3 // commentCount 权重
	scoreWeightRecency = 0.2 // recency 权重
)

// smallFeedPoolThreshold 动态池<10条时扩大范围（AC-24.5）。
// MVP repo 层 ListVisiblePosts 已返回全量可见动态（无范围限制），故无需额外扩大逻辑。
const smallFeedPoolThreshold = 10

// CreatePostInput 发布动态输入（handler 层绑定后传入）。
type CreatePostInput struct {
	UserID         string
	Content        string
	Images         []string
	IdempotencyKey string
}

// CreateCommentInput 评论输入。
type CreateCommentInput struct {
	UserID         string
	PostID         string
	Content        string
	IdempotencyKey string
}

// FeedService 动态系统业务服务。确定性代码，不依赖LLM（硬规则P6/P10）。
// AI策展（REQ-0701）MVP用时间序+热度加权，AI轨后续替换为人格向量推荐。
type FeedService struct {
	repo     repository.FeedRepository
	userRepo repository.UserRepository // 校验用户存在性（多租户隔离硬规则#12）
	nowFunc  func() time.Time           // 可注入时间，便于测试 CreatedAt/评分衰减
}

// NewFeedService 创建动态服务。
func NewFeedService(repo repository.FeedRepository, userRepo repository.UserRepository) *FeedService {
	return &FeedService{
		repo:     repo,
		userRepo: userRepo,
		nowFunc:  time.Now,
	}
}

// SetNowFunc 注入时间函数，用于测试。生产环境不应调用。
func (s *FeedService) SetNowFunc(f func() time.Time) {
	s.nowFunc = f
}

// now 返回当前时间（统一入口，便于测试注入）。
func (s *FeedService) now() time.Time {
	return s.nowFunc()
}

// ===== Post =====

// CreatePost 发布动态（T16.1）。图文动态+最多9张图片（AC-24.3）。
// 幂等（硬规则#45）：相同 idempotencyKey 返回原 Post，不重复创建。
// 多租户隔离（硬规则#12）：post.UserID = 创建者，仅本人可删除/编辑。
func (s *FeedService) CreatePost(in CreatePostInput) (*model.Post, error) {
	if in.IdempotencyKey == "" {
		return nil, apierrors.New("INVALID_IDEMPOTENCY_KEY", "缺少幂等键",
			"写操作必须携带 Idempotency-Key（硬规则#45）",
			"生成唯一幂等键后重试")
	}
	if in.UserID == "" {
		return nil, apierrors.New("VALIDATION_ERROR", "用户未登录",
			"user_id 不能为空", "请先登录")
	}
	if len(in.Content) > model.MaxPostContentLength {
		return nil, apierrors.New("VALIDATION_ERROR", "动态内容过长",
			"超过最大长度限制", "请精简后重试")
	}
	// AC-24.3：最多9张图片
	if len(in.Images) > model.MaxPostImages {
		return nil, apierrors.New("VALIDATION_ERROR", "图片数量超过限制",
			"动态最多包含9张图片", "请删除多余图片后重试")
	}
	// 校验用户存在（多租户隔离：动态归属用户）
	if _, err := s.userRepo.FindByID(in.UserID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "用户不存在",
				"用户ID无效", "请重新登录")
		}
		return nil, err
	}
	// 幂等：相同 key 已存在则返回原 Post
	if existing, err := s.repo.FindPostByIdempotencyKey(in.IdempotencyKey); err == nil {
		return existing, nil
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	post := model.NewPost(in.UserID, in.Content, in.Images, s.now())
	if err := s.repo.CreatePost(post, in.IdempotencyKey); err != nil {
		// 并发场景：相同 key 已被并发创建，重新查询返回原动态
		if errors.Is(err, repository.ErrDuplicate) {
			return s.repo.FindPostByIdempotencyKey(in.IdempotencyKey)
		}
		return nil, err
	}
	return post, nil
}

// GetPost 获取动态详情（GET /api/v1/feed/posts/:id）。
// 已删除动态返回 NOT_FOUND（不暴露给客户端）。
func (s *FeedService) GetPost(postID string) (*model.Post, error) {
	if postID == "" {
		return nil, apierrors.New("VALIDATION_ERROR", "参数错误",
			"post_id 不能为空", "请检查请求路径")
	}
	post, err := s.repo.FindPost(postID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "动态不存在",
				"动态ID无效或已被删除", "请检查动态ID")
		}
		return nil, err
	}
	if post.IsDeleted() {
		return nil, apierrors.New("NOT_FOUND", "动态不存在",
			"该动态已被删除", "请检查动态ID")
	}
	return post, nil
}

// ListFeed 获取动态流（GET /api/v1/feed）。
// sort=ai（默认）: 按 CalculateFeedScore 倒序（MVP确定性热度加权）
// sort=time: 按 CreatedAt 倒序
// 多租户隔离（硬规则#12）：排除当前用户自己的动态（动态流展示他人内容）。
// AC-24.5：动态池<10条扩大推荐范围——MVP repo 层已返回全量可见动态，无需额外扩大。
func (s *FeedService) ListFeed(viewerID, sortKey string, limit, offset int) ([]*model.Post, error) {
	if sortKey == "" {
		sortKey = DefaultSort
	}
	if sortKey != SortByAI && sortKey != SortByTime {
		return nil, apierrors.New("VALIDATION_ERROR", "排序参数非法",
			"sort 必须是 ai 或 time", "请使用合法的排序值")
	}
	if limit <= 0 {
		limit = model.DefaultFeedLimit
	}
	if limit > model.MaxFeedLimit {
		limit = model.MaxFeedLimit
	}
	if offset < 0 {
		offset = 0
	}
	posts, err := s.repo.ListVisiblePosts(viewerID)
	if err != nil {
		return nil, err
	}
	// AC-24.5：动态池<10条扩大推荐范围——MVP repo 已返回全量，此处仅注释标注，AI轨后续按人格向量扩大范围
	_ = smallFeedPoolThreshold
	if sortKey == SortByAI {
		now := s.now()
		sort.SliceStable(posts, func(i, j int) bool {
			return CalculateFeedScore(posts[i], now) > CalculateFeedScore(posts[j], now)
		})
	}
	// sort=time：repo 层已按 CreatedAt 倒序，无需重排
	// 分页
	if offset >= len(posts) {
		return []*model.Post{}, nil
	}
	end := offset + limit
	if end > len(posts) {
		end = len(posts)
	}
	return posts[offset:end], nil
}

// DeletePost 删除自己的动态（DELETE /api/v1/feed/posts/:id，软删除）。
// 多租户隔离（硬规则#12）：仅本人可删除自己的动态，他人删除返回 FORBIDDEN。
// 已删除动态视为 NOT_FOUND（幂等：重复删除返回 NOT_FOUND 而非报错）。
func (s *FeedService) DeletePost(userID, postID string) error {
	post, err := s.repo.FindPost(postID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apierrors.New("NOT_FOUND", "动态不存在",
				"动态ID无效或已被删除", "请检查动态ID")
		}
		return err
	}
	if post.IsDeleted() {
		// 已删除：幂等返回 NOT_FOUND（避免泄露存在性，且符合"已删除不可操作"约束）
		return apierrors.New("NOT_FOUND", "动态不存在",
			"该动态已被删除", "请检查动态ID")
	}
	// 多租户隔离：仅本人可删除（硬规则#12）
	if !post.IsOwnedBy(userID) {
		return apierrors.New("FORBIDDEN", "无权操作",
			"只能删除自己的动态", "请检查动态归属")
	}
	post.SoftDelete(s.now())
	if err := s.repo.UpdatePost(post); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apierrors.New("NOT_FOUND", "动态不存在",
				"动态已被删除", "请刷新动态列表")
		}
		return err
	}
	return nil
}

// ===== Like =====

// LikePost 点赞动态（POST /api/v1/feed/posts/:id/like，AC-24.4 幂等）。
// 重复点赞不报错、不重复计数（AC-24.4）。
// 已删除动态不可点赞（约束#6）。
// 返回更新后的 Post（含最新 LikeCount）。
func (s *FeedService) LikePost(userID, postID string) (*model.Post, error) {
	post, err := s.assertPostAlive(postID)
	if err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, apierrors.New("VALIDATION_ERROR", "用户未登录",
			"user_id 不能为空", "请先登录")
	}
	// 幂等检查：已点赞则直接返回当前 post（AC-24.4：重复点赞不报错）
	if _, err := s.repo.FindLike(postID, userID); err == nil {
		return post, nil
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	like := model.NewLike(postID, userID, s.now())
	if err := s.repo.CreateLike(like); err != nil {
		// 并发场景：已被并发点赞，幂等返回当前 post
		if errors.Is(err, repository.ErrDuplicate) {
			return post, nil
		}
		return nil, err
	}
	// 同步冗余计数
	post.LikeCount++
	if err := s.repo.UpdatePost(post); err != nil {
		return nil, err
	}
	// T16.5 通知触发点：点赞通知（通知服务集成后在此触发，MVP 留空，遵循 P10 硬解耦）
	s.notifyLike(post.UserID, userID, postID)
	return post, nil
}

// UnlikePost 取消点赞（DELETE /api/v1/feed/posts/:id/like，幂等）。
// 未点赞则直接返回当前 post（幂等 no-op）。
func (s *FeedService) UnlikePost(userID, postID string) (*model.Post, error) {
	post, err := s.assertPostAlive(postID)
	if err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, apierrors.New("VALIDATION_ERROR", "用户未登录",
			"user_id 不能为空", "请先登录")
	}
	// 幂等：未点赞则 no-op 返回
	if _, err := s.repo.FindLike(postID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return post, nil
		}
		return nil, err
	}
	if err := s.repo.DeleteLike(postID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			// 并发已删除，幂等返回
			return post, nil
		}
		return nil, err
	}
	// 同步冗余计数（钳制到 0，避免负数）
	if post.LikeCount > 0 {
		post.LikeCount--
	}
	if err := s.repo.UpdatePost(post); err != nil {
		return nil, err
	}
	return post, nil
}

// ===== Comment =====

// CreateComment 评论动态（POST /api/v1/feed/posts/:id/comments）。
// 幂等（硬规则#45）：相同 idempotencyKey 返回原 Comment。
// 已删除动态不可评论（约束#6）。
func (s *FeedService) CreateComment(in CreateCommentInput) (*model.Comment, error) {
	if in.IdempotencyKey == "" {
		return nil, apierrors.New("INVALID_IDEMPOTENCY_KEY", "缺少幂等键",
			"写操作必须携带 Idempotency-Key（硬规则#45）",
			"生成唯一幂等键后重试")
	}
	if in.UserID == "" {
		return nil, apierrors.New("VALIDATION_ERROR", "用户未登录",
			"user_id 不能为空", "请先登录")
	}
	if in.Content == "" {
		return nil, apierrors.New("VALIDATION_ERROR", "评论内容不能为空",
			"content 不能为空", "请输入评论内容")
	}
	if len(in.Content) > model.MaxCommentLength {
		return nil, apierrors.New("VALIDATION_ERROR", "评论内容过长",
			"超过最大长度限制", "请精简后重试")
	}
	// 校验动态存在且未删除（约束#6：已删除不可评论）
	if _, err := s.assertPostAlive(in.PostID); err != nil {
		return nil, err
	}
	// 幂等：相同 key 已存在则返回原 Comment
	if existing, err := s.repo.FindCommentByIdempotencyKey(in.IdempotencyKey); err == nil {
		return existing, nil
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	comment := model.NewComment(in.PostID, in.UserID, in.Content, s.now())
	if err := s.repo.CreateComment(comment, in.IdempotencyKey); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return s.repo.FindCommentByIdempotencyKey(in.IdempotencyKey)
		}
		return nil, err
	}
	// 同步冗余计数
	if post, err := s.repo.FindPost(in.PostID); err == nil && !post.IsDeleted() {
		post.CommentCount++
		_ = s.repo.UpdatePost(post)
	}
	// T16.5 通知触发点：评论通知（通知服务集成后在此触发，MVP 留空，遵循 P10 硬解耦）
	s.notifyComment(comment.PostID, comment.UserID, comment.ID)
	return comment, nil
}

// ListComments 获取评论列表（GET /api/v1/feed/posts/:id/comments，分页）。
// 排除已删除评论，按 CreatedAt 倒序。
func (s *FeedService) ListComments(postID string, limit, offset int) ([]*model.Comment, error) {
	if postID == "" {
		return nil, apierrors.New("VALIDATION_ERROR", "参数错误",
			"post_id 不能为空", "请检查请求路径")
	}
	if limit <= 0 {
		limit = model.DefaultFeedLimit
	}
	if limit > model.MaxFeedLimit {
		limit = model.MaxFeedLimit
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.ListCommentsByPost(postID, limit, offset)
}

// ===== AI策展评分（MVP确定性，REQ-0701）=====

// CalculateFeedScore 计算动态策展评分（MVP确定性热度加权）。
// Score = likeCount*0.5 + commentCount*0.3 + recencyScore*0.2
// recencyScore = 1 - (hoursSinceCreated / 168)，钳制到 [0,1]，7天后为0。
// AI轨后续替换为人格向量推荐（P8 研发/运行时模型分离）。
func CalculateFeedScore(post *model.Post, now time.Time) float64 {
	if post == nil {
		return 0
	}
	hoursSince := now.Sub(post.CreatedAt).Hours()
	if hoursSince < 0 {
		hoursSince = 0
	}
	recencyScore := 1.0 - hoursSince/recencyWindowHours
	recencyScore = math.Max(0, math.Min(1, recencyScore))
	return float64(post.LikeCount)*scoreWeightLike +
		float64(post.CommentCount)*scoreWeightComment +
		recencyScore*scoreWeightRecency
}

// ===== 内部辅助 =====

// assertPostAlive 校验动态存在且未删除（约束#6：已删除动态不可点赞/评论）。
// 返回动态拷贝供后续操作。
func (s *FeedService) assertPostAlive(postID string) (*model.Post, error) {
	if postID == "" {
		return nil, apierrors.New("VALIDATION_ERROR", "参数错误",
			"post_id 不能为空", "请检查请求路径")
	}
	post, err := s.repo.FindPost(postID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "动态不存在",
				"动态ID无效或已被删除", "请检查动态ID")
		}
		return nil, err
	}
	if post.IsDeleted() {
		return nil, apierrors.New("NOT_FOUND", "动态不存在",
			"该动态已被删除", "请检查动态ID")
	}
	return post, nil
}

// notifyLike 点赞通知触发点（T16.5）。
// MVP 留空，通知服务集成后在此触发（遵循 P10 硬解耦：动态服务不直接依赖通知服务）。
// postOwnerID: 动态作者；likerID: 点赞者；postID: 动态ID。
func (s *FeedService) notifyLike(postOwnerID, likerID, postID string) {
	// TODO(T16.5): 通知服务集成后触发"XX点赞了你的动态"通知
	// 当前 no-op，避免耦合未完成的通知系统
	_ = postOwnerID
	_ = likerID
	_ = postID
}

// notifyComment 评论通知触发点（T16.5）。
// MVP 留空，通知服务集成后在此触发。
func (s *FeedService) notifyComment(postID, commenterID, commentID string) {
	// TODO(T16.5): 通知服务集成后触发"XX评论了你的动态"通知
	_ = postID
	_ = commenterID
	_ = commentID
}
