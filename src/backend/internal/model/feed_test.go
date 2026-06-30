package model

import (
	"testing"
	"time"
)

// now 固定时间便于断言
var feedNow = time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)

func TestNewPost_Defaults(t *testing.T) {
	p := NewPost("u_alice", "今天天气真好", nil, feedNow)
	if p.ID == "" || p.ID[:2] != "p_" {
		t.Errorf("ID should have p_ prefix, got %q", p.ID)
	}
	if p.UserID != "u_alice" {
		t.Errorf("UserID=%q, want u_alice", p.UserID)
	}
	if p.Content != "今天天气真好" {
		t.Errorf("Content=%q", p.Content)
	}
	if p.Images == nil {
		t.Error("Images should be non-nil empty slice when input nil (JSON consistency)")
	}
	if len(p.Images) != 0 {
		t.Errorf("Images len=%d, want 0", len(p.Images))
	}
	if p.LikeCount != 0 || p.CommentCount != 0 {
		t.Errorf("counts should start at 0, got like=%d cmt=%d", p.LikeCount, p.CommentCount)
	}
	if !p.CreatedAt.Equal(feedNow) || !p.UpdatedAt.Equal(feedNow) {
		t.Errorf("CreatedAt/UpdatedAt should be injected now, got c=%v u=%v", p.CreatedAt, p.UpdatedAt)
	}
	if p.IsDeleted() {
		t.Error("new post should not be deleted")
	}
}

func TestNewPost_ImagesCopied(t *testing.T) {
	imgs := []string{"https://cdn/a.jpg", "https://cdn/b.jpg"}
	p := NewPost("u_alice", "x", imgs, feedNow)
	// 修改原切片不应影响 Post
	imgs[0] = "tampered"
	if p.Images[0] == "tampered" {
		t.Error("Post.Images should be a defensive copy")
	}
}

func TestPost_SoftDelete_Idempotent(t *testing.T) {
	p := NewPost("u_alice", "x", nil, feedNow)
	if p.IsDeleted() {
		t.Fatal("new post should not be deleted")
	}
	p.SoftDelete(feedNow)
	if !p.IsDeleted() {
		t.Error("post should be deleted after SoftDelete")
	}
	if p.DeletedAt == nil || !p.DeletedAt.Equal(feedNow) {
		t.Errorf("DeletedAt=%v, want %v", p.DeletedAt, feedNow)
	}
	if !p.UpdatedAt.Equal(feedNow) {
		t.Errorf("UpdatedAt should be refreshed to %v, got %v", feedNow, p.UpdatedAt)
	}
	// 再次软删除不panic且仍判定为已删除
	later := feedNow.Add(time.Hour)
	p.SoftDelete(later)
	if !p.IsDeleted() {
		t.Error("post should still be deleted after re-delete")
	}
}

func TestPost_IsOwnedBy(t *testing.T) {
	p := NewPost("u_alice", "x", nil, feedNow)
	if !p.IsOwnedBy("u_alice") {
		t.Error("alice should own her post")
	}
	if p.IsOwnedBy("u_bob") {
		t.Error("bob should not own alice's post")
	}
}

func TestNewLike(t *testing.T) {
	l := NewLike("p_123", "u_bob", feedNow)
	if l.ID == "" || l.ID[:3] != "lk_" {
		t.Errorf("ID should have lk_ prefix, got %q", l.ID)
	}
	if l.PostID != "p_123" || l.UserID != "u_bob" {
		t.Errorf("PostID/UserID mismatch: %q/%q", l.PostID, l.UserID)
	}
	if !l.CreatedAt.Equal(feedNow) {
		t.Errorf("CreatedAt=%v, want %v", l.CreatedAt, feedNow)
	}
}

func TestNewComment(t *testing.T) {
	c := NewComment("p_123", "u_bob", "好赞", feedNow)
	if c.ID == "" || c.ID[:4] != "cmt_" {
		t.Errorf("ID should have cmt_ prefix, got %q", c.ID)
	}
	if c.PostID != "p_123" || c.UserID != "u_bob" {
		t.Errorf("PostID/UserID mismatch: %q/%q", c.PostID, c.UserID)
	}
	if c.Content != "好赞" {
		t.Errorf("Content=%q", c.Content)
	}
	if c.IsDeleted() {
		t.Error("new comment should not be deleted")
	}
	if !c.IsOwnedBy("u_bob") {
		t.Error("bob should own his comment")
	}
}

func TestComment_SoftDelete(t *testing.T) {
	c := NewComment("p_1", "u_bob", "x", feedNow)
	c.SoftDelete(feedNow)
	if !c.IsDeleted() {
		t.Error("comment should be deleted after SoftDelete")
	}
	if c.DeletedAt == nil || !c.DeletedAt.Equal(feedNow) {
		t.Errorf("DeletedAt=%v, want %v", c.DeletedAt, feedNow)
	}
}

func TestConstants_AC24_3(t *testing.T) {
	// AC-24.3：最多9张图片
	if MaxPostImages != 9 {
		t.Errorf("MaxPostImages=%d, want 9 (AC-24.3)", MaxPostImages)
	}
}
