package repository

import (
	"errors"
	"testing"
	"time"

	"duiyou/backend/internal/model"
)

var repoNow = time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)

// newPost 构建测试用动态（简化构造，固定时间）。
func newPost(userID, content string, images []string) *model.Post {
	return model.NewPost(userID, content, images, repoNow)
}

// ===== Post =====

func TestCreatePost_Success(t *testing.T) {
	r := NewMemoryFeedRepo()
	p := newPost("u_alice", "hello", []string{"a.jpg"})
	if err := r.CreatePost(p, "idem-1"); err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}
	got, err := r.FindPost(p.ID)
	if err != nil {
		t.Fatalf("FindPost failed: %v", err)
	}
	if got.Content != "hello" || got.UserID != "u_alice" {
		t.Errorf("post mismatch: %+v", got)
	}
}

func TestCreatePost_IdempotentKey_DuplicateReturnsErrDuplicate(t *testing.T) {
	r := NewMemoryFeedRepo()
	p1 := newPost("u_alice", "first", nil)
	if err := r.CreatePost(p1, "idem-key"); err != nil {
		t.Fatalf("first CreatePost failed: %v", err)
	}
	// 相同幂等键 → ErrDuplicate
	p2 := newPost("u_alice", "second", nil)
	if err := r.CreatePost(p2, "idem-key"); !errors.Is(err, ErrDuplicate) {
		t.Errorf("expected ErrDuplicate, got %v", err)
	}
	// 验证 FindPostByIdempotencyKey 返回原 post
	got, err := r.FindPostByIdempotencyKey("idem-key")
	if err != nil {
		t.Fatalf("FindPostByIdempotencyKey failed: %v", err)
	}
	if got.ID != p1.ID || got.Content != "first" {
		t.Errorf("idempotent should return original post, got %+v", got)
	}
}

func TestCreatePost_DuplicateID(t *testing.T) {
	r := NewMemoryFeedRepo()
	p := newPost("u_alice", "x", nil)
	_ = r.CreatePost(p, "k1")
	// 强制相同 ID 再次创建
	if err := r.CreatePost(p, "k2"); !errors.Is(err, ErrDuplicate) {
		t.Errorf("expected ErrDuplicate for dup ID, got %v", err)
	}
}

func TestFindPost_NotFound(t *testing.T) {
	r := NewMemoryFeedRepo()
	if _, err := r.FindPost("p_nonexistent"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestFindPostByIdempotencyKey_NotFound(t *testing.T) {
	r := NewMemoryFeedRepo()
	if _, err := r.FindPostByIdempotencyKey("nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUpdatePost_Success(t *testing.T) {
	r := NewMemoryFeedRepo()
	p := newPost("u_alice", "x", nil)
	_ = r.CreatePost(p, "k1")
	p.LikeCount = 5
	p.CommentCount = 2
	if err := r.UpdatePost(p); err != nil {
		t.Fatalf("UpdatePost failed: %v", err)
	}
	got, _ := r.FindPost(p.ID)
	if got.LikeCount != 5 || got.CommentCount != 2 {
		t.Errorf("counts not updated: like=%d cmt=%d", got.LikeCount, got.CommentCount)
	}
}

func TestUpdatePost_SoftDelete(t *testing.T) {
	r := NewMemoryFeedRepo()
	p := newPost("u_alice", "x", nil)
	_ = r.CreatePost(p, "k1")
	p.SoftDelete(repoNow.Add(time.Hour))
	if err := r.UpdatePost(p); err != nil {
		t.Fatalf("UpdatePost failed: %v", err)
	}
	got, _ := r.FindPost(p.ID)
	if !got.IsDeleted() {
		t.Error("post should be deleted after UpdatePost with SoftDelete")
	}
}

func TestUpdatePost_NotFound(t *testing.T) {
	r := NewMemoryFeedRepo()
	p := newPost("u_alice", "x", nil)
	if err := r.UpdatePost(p); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestListVisiblePosts_ExcludesOwnAndDeleted(t *testing.T) {
	r := NewMemoryFeedRepo()
	// alice 的动态、bob 的动态、carol 的动态
	pa := newPost("u_alice", "alice's", nil)
	pb := newPost("u_bob", "bob's", nil)
	pc := newPost("u_carol", "carol's", nil)
	// 让 bob 的动态已删除
	pb.SoftDelete(repoNow)
	_ = r.CreatePost(pa, "k1")
	_ = r.CreatePost(pb, "k2")
	_ = r.CreatePost(pc, "k3")

	// alice 视角：排除自己 + 排除已删除 → 仅剩 carol
	got, err := r.ListVisiblePosts("u_alice")
	if err != nil {
		t.Fatalf("ListVisiblePosts failed: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 visible post (only carol), got %d: %+v", len(got), got)
	}
	if got[0].UserID != "u_carol" {
		t.Errorf("expected carol's post, got %q", got[0].UserID)
	}
}

func TestListVisiblePosts_EmptyExcludeShowsAll(t *testing.T) {
	r := NewMemoryFeedRepo()
	_ = r.CreatePost(newPost("u_a", "a", nil), "k1")
	_ = r.CreatePost(newPost("u_b", "b", nil), "k2")
	got, err := r.ListVisiblePosts("")
	if err != nil {
		t.Fatalf("ListVisiblePosts failed: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 posts with empty exclude, got %d", len(got))
	}
}

func TestListVisiblePosts_OrderedByCreatedAtDesc(t *testing.T) {
	r := NewMemoryFeedRepo()
	earlier := model.NewPost("u_a", "earlier", nil, repoNow)
	later := model.NewPost("u_b", "later", nil, repoNow.Add(2*time.Hour))
	_ = r.CreatePost(earlier, "k1")
	_ = r.CreatePost(later, "k2")
	got, _ := r.ListVisiblePosts("")
	if len(got) != 2 {
		t.Fatalf("expected 2, got %d", len(got))
	}
	if got[0].Content != "later" {
		t.Errorf("expected newest first, got[0]=%+v", got[0])
	}
}

func TestListPostsByUser_IncludesDeleted(t *testing.T) {
	r := NewMemoryFeedRepo()
	p1 := newPost("u_alice", "alive", nil)
	p2 := newPost("u_alice", "deleted", nil)
	p2.SoftDelete(repoNow)
	_ = r.CreatePost(p1, "k1")
	_ = r.CreatePost(p2, "k2")
	// bob 的动态不应出现
	_ = r.CreatePost(newPost("u_bob", "bob's", nil), "k3")

	got, _ := r.ListPostsByUser("u_alice")
	if len(got) != 2 {
		t.Fatalf("expected 2 (incl deleted), got %d", len(got))
	}
}

// ===== Like =====

func TestCreateLike_Success(t *testing.T) {
	r := NewMemoryFeedRepo()
	l := model.NewLike("p_1", "u_bob", repoNow)
	if err := r.CreateLike(l); err != nil {
		t.Fatalf("CreateLike failed: %v", err)
	}
	got, err := r.FindLike("p_1", "u_bob")
	if err != nil {
		t.Fatalf("FindLike failed: %v", err)
	}
	if got.PostID != "p_1" || got.UserID != "u_bob" {
		t.Errorf("like mismatch: %+v", got)
	}
}

func TestCreateLike_DuplicateReturnsErrDuplicate(t *testing.T) {
	r := NewMemoryFeedRepo()
	l1 := model.NewLike("p_1", "u_bob", repoNow)
	if err := r.CreateLike(l1); err != nil {
		t.Fatalf("first CreateLike failed: %v", err)
	}
	// 相同 (postID, userID) 联合唯一 → ErrDuplicate
	l2 := model.NewLike("p_1", "u_bob", repoNow)
	if err := r.CreateLike(l2); !errors.Is(err, ErrDuplicate) {
		t.Errorf("expected ErrDuplicate, got %v", err)
	}
}

func TestFindLike_NotFound(t *testing.T) {
	r := NewMemoryFeedRepo()
	if _, err := r.FindLike("p_x", "u_y"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestDeleteLike_Success(t *testing.T) {
	r := NewMemoryFeedRepo()
	_ = r.CreateLike(model.NewLike("p_1", "u_bob", repoNow))
	if err := r.DeleteLike("p_1", "u_bob"); err != nil {
		t.Fatalf("DeleteLike failed: %v", err)
	}
	// 删除后查不到
	if _, err := r.FindLike("p_1", "u_bob"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestDeleteLike_NotFound(t *testing.T) {
	r := NewMemoryFeedRepo()
	if err := r.DeleteLike("p_x", "u_y"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// ===== Comment =====

func TestCreateComment_Success(t *testing.T) {
	r := NewMemoryFeedRepo()
	c := model.NewComment("p_1", "u_bob", "好赞", repoNow)
	if err := r.CreateComment(c, "idem-c1"); err != nil {
		t.Fatalf("CreateComment failed: %v", err)
	}
	got, err := r.FindComment(c.ID)
	if err != nil {
		t.Fatalf("FindComment failed: %v", err)
	}
	if got.Content != "好赞" {
		t.Errorf("content=%q", got.Content)
	}
}

func TestCreateComment_IdempotentKey_DuplicateReturnsErrDuplicate(t *testing.T) {
	r := NewMemoryFeedRepo()
	c1 := model.NewComment("p_1", "u_bob", "first", repoNow)
	if err := r.CreateComment(c1, "idem-c"); err != nil {
		t.Fatalf("first CreateComment failed: %v", err)
	}
	c2 := model.NewComment("p_1", "u_bob", "second", repoNow)
	if err := r.CreateComment(c2, "idem-c"); !errors.Is(err, ErrDuplicate) {
		t.Errorf("expected ErrDuplicate, got %v", err)
	}
	got, err := r.FindCommentByIdempotencyKey("idem-c")
	if err != nil {
		t.Fatalf("FindCommentByIdempotencyKey failed: %v", err)
	}
	if got.Content != "first" {
		t.Errorf("idempotent should return original comment, got %q", got.Content)
	}
}

func TestFindComment_NotFound(t *testing.T) {
	r := NewMemoryFeedRepo()
	if _, err := r.FindComment("cmt_nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUpdateComment_SoftDelete(t *testing.T) {
	r := NewMemoryFeedRepo()
	c := model.NewComment("p_1", "u_bob", "x", repoNow)
	_ = r.CreateComment(c, "k1")
	c.SoftDelete(repoNow.Add(time.Hour))
	if err := r.UpdateComment(c); err != nil {
		t.Fatalf("UpdateComment failed: %v", err)
	}
	got, _ := r.FindComment(c.ID)
	if !got.IsDeleted() {
		t.Error("comment should be deleted after UpdateComment with SoftDelete")
	}
}

func TestUpdateComment_NotFound(t *testing.T) {
	r := NewMemoryFeedRepo()
	c := model.NewComment("p_1", "u_bob", "x", repoNow)
	if err := r.UpdateComment(c); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestListCommentsByPost_ExcludesDeletedAndOrdersDesc(t *testing.T) {
	r := NewMemoryFeedRepo()
	// 3 条评论：早/中/晚，中间一条软删除
	cEarly := model.NewComment("p_1", "u_a", "early", repoNow)
	cMid := model.NewComment("p_1", "u_b", "mid", repoNow.Add(time.Hour))
	cLate := model.NewComment("p_1", "u_c", "late", repoNow.Add(2*time.Hour))
	cMid.SoftDelete(repoNow)
	_ = r.CreateComment(cEarly, "k1")
	_ = r.CreateComment(cMid, "k2")
	_ = r.CreateComment(cLate, "k3")

	got, err := r.ListCommentsByPost("p_1", 10, 0)
	if err != nil {
		t.Fatalf("ListCommentsByPost failed: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 (excluding deleted), got %d", len(got))
	}
	// 倒序：late 在前
	if got[0].Content != "late" {
		t.Errorf("expected newest first, got[0]=%q", got[0].Content)
	}
	if got[1].Content != "early" {
		t.Errorf("expected early second, got[1]=%q", got[1].Content)
	}
}

func TestListCommentsByPost_Pagination(t *testing.T) {
	r := NewMemoryFeedRepo()
	for i := 0; i < 5; i++ {
		c := model.NewComment("p_1", "u_a", "c", repoNow.Add(time.Duration(i)*time.Hour))
		_ = r.CreateComment(c, "k"+string(rune('a'+i)))
	}
	// limit=2, offset=0 → 最新2条
	got, _ := r.ListCommentsByPost("p_1", 2, 0)
	if len(got) != 2 {
		t.Fatalf("expected 2, got %d", len(got))
	}
	// limit=2, offset=2 → 第3-4条
	got2, _ := r.ListCommentsByPost("p_1", 2, 2)
	if len(got2) != 2 {
		t.Fatalf("expected 2 at offset 2, got %d", len(got2))
	}
	// offset 超出 → 空数组
	got3, _ := r.ListCommentsByPost("p_1", 10, 100)
	if len(got3) != 0 {
		t.Errorf("expected 0 at large offset, got %d", len(got3))
	}
}

func TestListCommentsByPost_DefaultLimit(t *testing.T) {
	r := NewMemoryFeedRepo()
	for i := 0; i < 60; i++ {
		c := model.NewComment("p_1", "u_a", "c", repoNow.Add(time.Duration(i)*time.Second))
		_ = r.CreateComment(c, "k"+string(rune('a'+i))+string(rune('a'+i)))
	}
	// limit<=0 默认 50
	got, _ := r.ListCommentsByPost("p_1", 0, 0)
	if len(got) != 50 {
		t.Errorf("expected default limit 50, got %d", len(got))
	}
}

// ===== 多租户隔离验证（硬规则#12）=====

func TestListVisiblePosts_MultiTenantIsolation(t *testing.T) {
	r := NewMemoryFeedRepo()
	_ = r.CreatePost(newPost("u_alice", "alice's secret", nil), "k1")
	_ = r.CreatePost(newPost("u_bob", "bob's public", nil), "k2")
	_ = r.CreatePost(newPost("u_carol", "carol's public", nil), "k3")

	// alice 视角只能看到 bob 和 carol 的动态
	got, _ := r.ListVisiblePosts("u_alice")
	for _, p := range got {
		if p.UserID == "u_alice" {
			t.Error("alice should NOT see her own posts in feed (multi-tenant isolation)")
		}
	}
	if len(got) != 2 {
		t.Errorf("expected 2 posts for alice, got %d", len(got))
	}
}
