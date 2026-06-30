package repository

import (
	"sort"
	"sync"

	"duiyou/backend/internal/model"
)

// FeedRepository 动态系统仓储接口（多租户隔离硬规则#12：查询均带 user_id 维度）。
// MVP 内存实现，生产环境替换为 PostgreSQL 实现（保持接口不变）。
// 幂等：CreatePost/CreateComment 接收 idempotencyKey（硬规则#45），相同键返回原记录。
type FeedRepository interface {
	// ===== Post =====
	// CreatePost 创建动态并绑定幂等键（硬规则#45）。idempotencyKey 已用返回 ErrDuplicate。
	CreatePost(p *model.Post, idempotencyKey string) error
	// FindPost 按 ID 查询动态（含已删除）。不存在返回 ErrNotFound。
	FindPost(id string) (*model.Post, error)
	// FindPostByIdempotencyKey 按幂等键查询动态（幂等返回原结果，硬规则#45）。不存在返回 ErrNotFound。
	FindPostByIdempotencyKey(key string) (*model.Post, error)
	// UpdatePost 更新动态（LikeCount/CommentCount 同步、软删除）。不存在返回 ErrNotFound。
	UpdatePost(p *model.Post) error
	// ListVisiblePosts 查询动态流池：排除指定用户的动态 + 已删除动态（多租户隔离硬规则#12）。
	// AC-24.5：动态池<10条时由 service 层扩大范围，repo 层仅返回全量可见动态供 service 排序分页。
	ListVisiblePosts(excludeUserID string) ([]*model.Post, error)
	// ListPostsByUser 查询指定用户的动态（含已删除，用于"我的动态"管理）。按 CreatedAt 倒序。
	ListPostsByUser(userID string) ([]*model.Post, error)

	// ===== Like =====
	// CreateLike 创建点赞。(postID, userID) 联合唯一，重复返回 ErrDuplicate（AC-24.4 幂等由 service 处理）。
	CreateLike(l *model.Like) error
	// FindLike 按 (postID, userID) 查询点赞。不存在返回 ErrNotFound。
	FindLike(postID, userID string) (*model.Like, error)
	// DeleteLike 按 (postID, userID) 删除点赞。不存在返回 ErrNotFound。
	DeleteLike(postID, userID string) error

	// ===== Comment =====
	// CreateComment 创建评论并绑定幂等键（硬规则#45）。idempotencyKey 已用返回 ErrDuplicate。
	CreateComment(c *model.Comment, idempotencyKey string) error
	// FindComment 按 ID 查询评论（含已删除）。不存在返回 ErrNotFound。
	FindComment(id string) (*model.Comment, error)
	// FindCommentByIdempotencyKey 按幂等键查询评论（幂等返回原结果）。不存在返回 ErrNotFound。
	FindCommentByIdempotencyKey(key string) (*model.Comment, error)
	// UpdateComment 更新评论（软删除用）。不存在返回 ErrNotFound。
	UpdateComment(c *model.Comment) error
	// ListCommentsByPost 分页查询动态评论（排除已删除，按 CreatedAt 倒序）。limit<=0 默认 50。
	ListCommentsByPost(postID string, limit, offset int) ([]*model.Comment, error)
}

// MemoryFeedRepo 内存动态仓储实现，线程安全。MVP 阶段使用。
// 内部维护幂等键索引（posts/comments 各一）+ 点赞联合索引 (postID,userID)→Like。
type MemoryFeedRepo struct {
	mu sync.RWMutex

	posts    map[string]*model.Post    // postID → post
	byIdempP map[string]*model.Post    // idempotencyKey → post

	likes   map[string]*model.Like    // likeID → like
	likeIdx map[string]*model.Like    // "postID|userID" → like（联合唯一索引）

	comments map[string]*model.Comment // commentID → comment
	byIdempC map[string]*model.Comment // idempotencyKey → comment
	cmtByPost map[string][]*model.Comment // postID → comments（按 CreatedAt 升序）
}

// NewMemoryFeedRepo 创建内存动态仓储。
func NewMemoryFeedRepo() *MemoryFeedRepo {
	return &MemoryFeedRepo{
		posts:     map[string]*model.Post{},
		byIdempP:  map[string]*model.Post{},
		likes:     map[string]*model.Like{},
		likeIdx:   map[string]*model.Like{},
		comments:  map[string]*model.Comment{},
		byIdempC:  map[string]*model.Comment{},
		cmtByPost: map[string][]*model.Comment{},
	}
}

// ===== Post =====

// CreatePost 创建动态并绑定幂等键（硬规则#45）。重复 ID 或幂等键返回 ErrDuplicate。
func (r *MemoryFeedRepo) CreatePost(p *model.Post, idempotencyKey string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if idempotencyKey != "" {
		if _, exists := r.byIdempP[idempotencyKey]; exists {
			return ErrDuplicate
		}
	}
	if _, exists := r.posts[p.ID]; exists {
		return ErrDuplicate
	}
	stored := clonePost(p)
	r.posts[p.ID] = stored
	if idempotencyKey != "" {
		r.byIdempP[idempotencyKey] = stored
	}
	return nil
}

// FindPost 按 ID 查询动态。返回拷贝避免外部修改存储。
func (r *MemoryFeedRepo) FindPost(id string) (*model.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.posts[id]
	if !ok {
		return nil, ErrNotFound
	}
	return clonePost(p), nil
}

// FindPostByIdempotencyKey 按幂等键查询动态（幂等返回原结果，硬规则#45）。
func (r *MemoryFeedRepo) FindPostByIdempotencyKey(key string) (*model.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.byIdempP[key]
	if !ok {
		return nil, ErrNotFound
	}
	return clonePost(p), nil
}

// UpdatePost 更新动态（计数同步/软删除）。不存在返回 ErrNotFound。
func (r *MemoryFeedRepo) UpdatePost(p *model.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.posts[p.ID]; !exists {
		return ErrNotFound
	}
	r.posts[p.ID] = clonePost(p)
	return nil
}

// ListVisiblePosts 查询动态流池：排除 excludeUserID 自己的动态 + 已删除动态。
// 返回全量可见动态，service 层负责排序与分页。
func (r *MemoryFeedRepo) ListVisiblePosts(excludeUserID string) ([]*model.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*model.Post, 0)
	for _, p := range r.posts {
		if p.IsDeleted() {
			continue
		}
		if excludeUserID != "" && p.UserID == excludeUserID {
			continue
		}
		result = append(result, clonePost(p))
	}
	// 按 CreatedAt 倒序（最新在前），service 层可按 sort 参数重排
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	return result, nil
}

// ListPostsByUser 查询指定用户的动态（含已删除，用于"我的动态"管理）。按 CreatedAt 倒序。
func (r *MemoryFeedRepo) ListPostsByUser(userID string) ([]*model.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*model.Post, 0)
	for _, p := range r.posts {
		if p.UserID == userID {
			result = append(result, clonePost(p))
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	return result, nil
}

// ===== Like =====

// likeKey 生成点赞联合索引键。
func likeKey(postID, userID string) string {
	return postID + "|" + userID
}

// CreateLike 创建点赞。(postID, userID) 联合唯一，重复返回 ErrDuplicate。
func (r *MemoryFeedRepo) CreateLike(l *model.Like) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := likeKey(l.PostID, l.UserID)
	if _, exists := r.likeIdx[k]; exists {
		return ErrDuplicate
	}
	if _, exists := r.likes[l.ID]; exists {
		return ErrDuplicate
	}
	stored := cloneLike(l)
	r.likes[l.ID] = stored
	r.likeIdx[k] = stored
	return nil
}

// FindLike 按 (postID, userID) 查询点赞。不存在返回 ErrNotFound。
func (r *MemoryFeedRepo) FindLike(postID, userID string) (*model.Like, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	l, ok := r.likeIdx[likeKey(postID, userID)]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneLike(l), nil
}

// DeleteLike 按 (postID, userID) 删除点赞。不存在返回 ErrNotFound。
func (r *MemoryFeedRepo) DeleteLike(postID, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := likeKey(postID, userID)
	l, ok := r.likeIdx[k]
	if !ok {
		return ErrNotFound
	}
	delete(r.likes, l.ID)
	delete(r.likeIdx, k)
	return nil
}

// ===== Comment =====

// CreateComment 创建评论并绑定幂等键（硬规则#45）。重复 ID 或幂等键返回 ErrDuplicate。
func (r *MemoryFeedRepo) CreateComment(c *model.Comment, idempotencyKey string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if idempotencyKey != "" {
		if _, exists := r.byIdempC[idempotencyKey]; exists {
			return ErrDuplicate
		}
	}
	if _, exists := r.comments[c.ID]; exists {
		return ErrDuplicate
	}
	stored := cloneComment(c)
	r.comments[c.ID] = stored
	r.cmtByPost[c.PostID] = append(r.cmtByPost[c.PostID], stored)
	if idempotencyKey != "" {
		r.byIdempC[idempotencyKey] = stored
	}
	return nil
}

// FindComment 按 ID 查询评论。返回拷贝。
func (r *MemoryFeedRepo) FindComment(id string) (*model.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.comments[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneComment(c), nil
}

// FindCommentByIdempotencyKey 按幂等键查询评论（幂等返回原结果，硬规则#45）。
func (r *MemoryFeedRepo) FindCommentByIdempotencyKey(key string) (*model.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.byIdempC[key]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneComment(c), nil
}

// UpdateComment 更新评论（软删除用）。不存在返回 ErrNotFound。
// 同步更新 cmtByPost 中的引用，确保列表查询反映软删除状态。
func (r *MemoryFeedRepo) UpdateComment(c *model.Comment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.comments[c.ID]; !exists {
		return ErrNotFound
	}
	stored := cloneComment(c)
	r.comments[c.ID] = stored
	for i, item := range r.cmtByPost[c.PostID] {
		if item.ID == c.ID {
			r.cmtByPost[c.PostID][i] = stored
			break
		}
	}
	return nil
}

// ListCommentsByPost 分页查询动态评论（排除已删除，按 CreatedAt 倒序）。limit<=0 默认 50。
func (r *MemoryFeedRepo) ListCommentsByPost(postID string, limit, offset int) ([]*model.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	all := r.cmtByPost[postID]
	// 过滤已删除 + 倒序（最新在前）
	total := len(all)
	reversed := make([]*model.Comment, 0, total)
	for i := total - 1; i >= 0; i-- {
		if all[i].IsDeleted() {
			continue
		}
		reversed = append(reversed, cloneComment(all[i]))
	}
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	if offset >= len(reversed) {
		return []*model.Comment{}, nil
	}
	end := offset + limit
	if end > len(reversed) {
		end = len(reversed)
	}
	return reversed[offset:end], nil
}

// ===== 深拷贝辅助 =====

// clonePost 深拷贝 Post（Images slice + DeletedAt 指针需深拷贝）。
func clonePost(p *model.Post) *model.Post {
	if p == nil {
		return nil
	}
	cp := *p
	if p.Images != nil {
		cp.Images = append([]string(nil), p.Images...)
	}
	if p.DeletedAt != nil {
		t := *p.DeletedAt
		cp.DeletedAt = &t
	}
	return &cp
}

// cloneLike 深拷贝 Like（当前无切片/指针字段，值拷贝即可）。
func cloneLike(l *model.Like) *model.Like {
	if l == nil {
		return nil
	}
	cp := *l
	return &cp
}

// cloneComment 深拷贝 Comment（DeletedAt 指针需深拷贝）。
func cloneComment(c *model.Comment) *model.Comment {
	if c == nil {
		return nil
	}
	cp := *c
	if c.DeletedAt != nil {
		t := *c.DeletedAt
		cp.DeletedAt = &t
	}
	return &cp
}
