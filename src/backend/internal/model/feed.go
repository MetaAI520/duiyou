// Package model 定义数据模型（对应 specs/20-design.md 四、数据模型）。
// 动态系统实体（REQ-0701）：Post/Like/Comment。多租户隔离：所有查询强制带 user_id 维度（硬规则#12）。
package model

import (
	"time"

	"github.com/google/uuid"
)

// 动态系统约束常量（AC-24.x）
const (
	// MaxPostImages 单条动态最多图片数（AC-24.3：最多9张）
	MaxPostImages = 9
	// MaxPostContentLength 动态文字内容最大长度
	MaxPostContentLength = 5000
	// MaxCommentLength 评论内容最大长度
	MaxCommentLength = 500
	// DefaultFeedLimit 动态流默认分页大小
	DefaultFeedLimit = 20
	// MaxFeedLimit 动态流最大分页大小
	MaxFeedLimit = 100
)

// Post 动态实体（对应任务T16数据模型）。
// LikeCount/CommentCount 为冗余计数字段，由 service 层在点赞/评论时同步更新（80/20确定性托底，硬规则P6）。
// 软删除（硬规则#39）：DeletedAt 非 nil 表示已删除，已删除动态不可点赞/评论/列表展示。
type Post struct {
	ID           string     `json:"id"`
	UserID       string     `json:"user_id"` // FK
	Content      string     `json:"content"`
	Images       []string   `json:"images"`        // 图片URL列表（最多9张，AC-24.3）
	LikeCount    int        `json:"like_count"`    // 冗余计数，service 层维护一致性
	CommentCount int        `json:"comment_count"` // 冗余计数
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"` // 软删除标记
}

// NewPost 创建新动态。images 为 nil 时初始化为空切片（JSON 一致性）。
// ID 前缀 p_ 区分实体类型。计数初始为 0，调用方负责校验图片数量上限（AC-24.3）。
func NewPost(userID, content string, images []string, now time.Time) *Post {
	if images == nil {
		images = []string{}
	}
	return &Post{
		ID:        "p_" + uuid.NewString(),
		UserID:    userID,
		Content:   content,
		Images:    append([]string{}, images...),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// SoftDelete 软删除（硬规则#39/硬规则#60：用户主动删除允许，仅标记不物理删除）。
// now 由 service 层注入便于测试。已删除再次调用幂等无副作用（更新 DeletedAt 为最新时间，不影响判定）。
func (p *Post) SoftDelete(now time.Time) {
	t := now
	p.DeletedAt = &t
	p.UpdatedAt = now
}

// IsDeleted 是否已软删除。
func (p *Post) IsDeleted() bool {
	return p.DeletedAt != nil
}

// IsOwnedBy 是否属于指定用户（多租户隔离：删除/编辑只能操作自己的动态，硬规则#12）。
func (p *Post) IsOwnedBy(userID string) bool {
	return p.UserID == userID
}

// Like 点赞实体（AC-24.4：重复点赞幂等不报错）。
// (postID, userID) 联合唯一，repo 层强制（ErrDuplicate）。
type Like struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"` // FK
	UserID    string    `json:"user_id"` // FK
	CreatedAt time.Time `json:"created_at"`
}

// NewLike 创建点赞记录。ID 前缀 lk_ 区分实体类型。
func NewLike(postID, userID string, now time.Time) *Like {
	return &Like{
		ID:        "lk_" + uuid.NewString(),
		PostID:    postID,
		UserID:    userID,
		CreatedAt: now,
	}
}

// Comment 评论实体（支持软删除，已删除评论不展示在列表）。
type Comment struct {
	ID        string     `json:"id"`
	PostID    string     `json:"post_id"` // FK
	UserID    string     `json:"user_id"` // FK
	Content   string     `json:"content"`
	CreatedAt time.Time  `json:"created_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"` // 软删除标记
}

// NewComment 创建评论。ID 前缀 cmt_ 区分实体类型。
func NewComment(postID, userID, content string, now time.Time) *Comment {
	return &Comment{
		ID:        "cmt_" + uuid.NewString(),
		PostID:    postID,
		UserID:    userID,
		Content:   content,
		CreatedAt:  now,
	}
}

// SoftDelete 软删除评论。
func (c *Comment) SoftDelete(now time.Time) {
	t := now
	c.DeletedAt = &t
}

// IsDeleted 是否已软删除。
func (c *Comment) IsDeleted() bool {
	return c.DeletedAt != nil
}

// IsOwnedBy 是否属于指定用户（多租户隔离，硬规则#12）。
func (c *Comment) IsOwnedBy(userID string) bool {
	return c.UserID == userID
}
