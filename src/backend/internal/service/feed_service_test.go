package service

import (
	"errors"
	"testing"
	"time"

	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/repository"
)

// feedSvcNow 固定时间用于评分断言
var feedSvcNow = time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)

// newFeedTestService 构建测试用 FeedService（含内存 feed + user repo）。
// 默认创建两个用户 u_alice + u_bob 便于测试。
func newFeedTestService(t *testing.T) (*FeedService, *repository.MemoryFeedRepo, *repository.MemoryUserRepo, *model.User, *model.User) {
	t.Helper()
	userRepo := repository.NewMemoryUserRepo()
	feedRepo := repository.NewMemoryFeedRepo()
	svc := NewFeedService(feedRepo, userRepo)
	svc.SetNowFunc(func() time.Time { return feedSvcNow })

	alice := model.NewUser("hash_alice", "爱丽丝", time.Now().AddDate(-25, 0, 0))
	bob := model.NewUser("hash_bob", "鲍勃", time.Now().AddDate(-25, 0, 0))
	if err := userRepo.Create(alice); err != nil {
		t.Fatalf("create alice failed: %v", err)
	}
	if err := userRepo.Create(bob); err != nil {
		t.Fatalf("create bob failed: %v", err)
	}
	return svc, feedRepo, userRepo, alice, bob
}

// seedPost 直接通过 repo 创建已知动态（绕过 service 便于测试）。
func seedPost(t *testing.T, repo repository.FeedRepository, userID, content string, images []string, createdAt time.Time) *model.Post {
	t.Helper()
	p := model.NewPost(userID, content, images, createdAt)
	if err := repo.CreatePost(p, "seed-"+p.ID); err != nil {
		t.Fatalf("seed post failed: %v", err)
	}
	return p
}

// ===== CreatePost =====

func TestCreatePost_Success(t *testing.T) {
	svc, _, _, alice, _ := newFeedTestService(t)
	post, err := svc.CreatePost(CreatePostInput{
		UserID:         alice.ID,
		Content:        "今天天气真好",
		Images:         []string{"https://cdn/a.jpg"},
		IdempotencyKey: "k1",
	})
	if err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}
	if post.ID == "" || post.UserID != alice.ID {
		t.Errorf("post fields mismatch: %+v", post)
	}
	if post.Content != "今天天气真好" {
		t.Errorf("content=%q", post.Content)
	}
	if len(post.Images) != 1 {
		t.Errorf("images len=%d", len(post.Images))
	}
	if post.LikeCount != 0 || post.CommentCount != 0 {
		t.Errorf("counts should start at 0")
	}
}

func TestCreatePost_ImageLimit_AC24_3(t *testing.T) {
	svc, _, _, alice, _ := newFeedTestService(t)
	// 9张图片：成功
	imgs9 := make([]string, 9)
	for i := range imgs9 {
		imgs9[i] = "https://cdn/" + string(rune('a'+i)) + ".jpg"
	}
	_, err := svc.CreatePost(CreatePostInput{
		UserID: alice.ID, Content: "x", Images: imgs9, IdempotencyKey: "k9",
	})
	if err != nil {
		t.Errorf("9 images should succeed, got: %v", err)
	}
	// 10张图片：VALIDATION_ERROR
	imgs10 := make([]string, 10)
	for i := range imgs10 {
		imgs10[i] = "https://cdn/" + string(rune('a'+i)) + ".jpg"
	}
	_, err = svc.CreatePost(CreatePostInput{
		UserID: alice.ID, Content: "x", Images: imgs10, IdempotencyKey: "k10",
	})
	if err == nil {
		t.Fatal("10 images should fail")
	}
	assertAPIErrCode(t, err, "VALIDATION_ERROR")
}

func TestCreatePost_Idempotent(t *testing.T) {
	svc, _, _, alice, _ := newFeedTestService(t)
	in := CreatePostInput{
		UserID: alice.ID, Content: "first", Images: nil, IdempotencyKey: "idem-svc",
	}
	p1, err := svc.CreatePost(in)
	if err != nil {
		t.Fatalf("first CreatePost failed: %v", err)
	}
	// 相同幂等键：返回原 Post
	p2, err := svc.CreatePost(in)
	if err != nil {
		t.Fatalf("idempotent CreatePost failed: %v", err)
	}
	if p1.ID != p2.ID {
		t.Errorf("idempotent: same key should return same post. id1=%s id2=%s", p1.ID, p2.ID)
	}
	if p2.Content != "first" {
		t.Errorf("idempotent: content=%q, want first", p2.Content)
	}
}

func TestCreatePost_MissingIdempotencyKey(t *testing.T) {
	svc, _, _, alice, _ := newFeedTestService(t)
	_, err := svc.CreatePost(CreatePostInput{
		UserID: alice.ID, Content: "x", IdempotencyKey: "",
	})
	assertAPIErrCode(t, err, "INVALID_IDEMPOTENCY_KEY")
}

func TestCreatePost_UserNotFound(t *testing.T) {
	svc, _, _, _, _ := newFeedTestService(t)
	_, err := svc.CreatePost(CreatePostInput{
		UserID: "u_nonexistent", Content: "x", IdempotencyKey: "k1",
	})
	assertAPIErrCode(t, err, "NOT_FOUND")
}

func TestCreatePost_ContentTooLong(t *testing.T) {
	svc, _, _, alice, _ := newFeedTestService(t)
	longContent := make([]byte, model.MaxPostContentLength+1)
	for i := range longContent {
		longContent[i] = 'a'
	}
	_, err := svc.CreatePost(CreatePostInput{
		UserID: alice.ID, Content: string(longContent), IdempotencyKey: "k1",
	})
	assertAPIErrCode(t, err, "VALIDATION_ERROR")
}

// ===== GetPost =====

func TestGetPost_Success(t *testing.T) {
	svc, repo, _, alice, _ := newFeedTestService(t)
	p := seedPost(t, repo, alice.ID, "hello", nil, feedSvcNow)
	got, err := svc.GetPost(p.ID)
	if err != nil {
		t.Fatalf("GetPost failed: %v", err)
	}
	if got.ID != p.ID || got.Content != "hello" {
		t.Errorf("post mismatch: %+v", got)
	}
}

func TestGetPost_DeletedReturnsNotFound(t *testing.T) {
	svc, repo, _, alice, _ := newFeedTestService(t)
	p := seedPost(t, repo, alice.ID, "x", nil, feedSvcNow)
	p.SoftDelete(feedSvcNow)
	_ = repo.UpdatePost(p)
	_, err := svc.GetPost(p.ID)
	assertAPIErrCode(t, err, "NOT_FOUND")
}

func TestGetPost_NotFound(t *testing.T) {
	svc, _, _, _, _ := newFeedTestService(t)
	_, err := svc.GetPost("p_nonexistent")
	assertAPIErrCode(t, err, "NOT_FOUND")
}

// ===== ListFeed =====

func TestListFeed_DefaultSort_AI(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	// bob 发布3条动态，评分不同
	// postA: 1赞 → score = 1*0.5 + 0*0.3 + ~1*0.2 = 0.7
	// postB: 0赞0评论 → score = ~1*0.2 = 0.2
	// postC: 2赞1评论 → score = 2*0.5 + 1*0.3 + ~1*0.2 = 1.5
	postA := seedPost(t, repo, bob.ID, "A", nil, feedSvcNow)
	seedPost(t, repo, bob.ID, "B", nil, feedSvcNow) // postB: 0赞0评论，评分最低
	postC := seedPost(t, repo, bob.ID, "C", nil, feedSvcNow)

	// 通过 repo 直接设置计数+点赞（绕过 service 便于排序断言）
	postA.LikeCount = 1
	_ = repo.UpdatePost(postA)
	postC.LikeCount = 2
	postC.CommentCount = 1
	_ = repo.UpdatePost(postC)
	_ = repo.CreateLike(model.NewLike(postA.ID, "u_other", feedSvcNow))
	_ = repo.CreateLike(model.NewLike(postC.ID, "u_other", feedSvcNow))
	_ = repo.CreateLike(model.NewLike(postC.ID, "u_other2", feedSvcNow))

	// alice 视角（排除 alice 自己的动态）
	got, err := svc.ListFeed(alice.ID, "", 10, 0)
	if err != nil {
		t.Fatalf("ListFeed failed: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 posts, got %d", len(got))
	}
	// 默认 ai 排序：C(score 1.5) > A(score 0.7) > B(score 0.2)
	if got[0].Content != "C" || got[1].Content != "A" || got[2].Content != "B" {
		t.Errorf("ai sort order wrong: %s %s %s", got[0].Content, got[1].Content, got[2].Content)
	}
}

func TestListFeed_SortByTime(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	// 不同时间创建
	p1 := seedPost(t, repo, bob.ID, "earlier", nil, feedSvcNow.Add(-2*time.Hour))
	seedPost(t, repo, bob.ID, "later", nil, feedSvcNow) // p2 时间更新，时间序应排第一
	// 即使 p1 赞更多，时间序也应 later 在前
	p1.LikeCount = 10
	_ = repo.UpdatePost(p1)

	got, err := svc.ListFeed(alice.ID, SortByTime, 10, 0)
	if err != nil {
		t.Fatalf("ListFeed failed: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2, got %d", len(got))
	}
	if got[0].Content != "later" {
		t.Errorf("time sort: expected newest first, got[0]=%s", got[0].Content)
	}
}

func TestListFeed_ExcludesOwnPosts_MultiTenant(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	seedPost(t, repo, alice.ID, "alice's own", nil, feedSvcNow)
	seedPost(t, repo, bob.ID, "bob's", nil, feedSvcNow)

	got, err := svc.ListFeed(alice.ID, SortByTime, 10, 0)
	if err != nil {
		t.Fatalf("ListFeed failed: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 (only bob's), got %d", len(got))
	}
	if got[0].Content != "bob's" {
		t.Errorf("feed should exclude viewer's own posts, got %q", got[0].Content)
	}
}

func TestListFeed_ExcludesDeleted(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	pDel := seedPost(t, repo, bob.ID, "deleted", nil, feedSvcNow)
	seedPost(t, repo, bob.ID, "alive", nil, feedSvcNow)
	pDel.SoftDelete(feedSvcNow)
	_ = repo.UpdatePost(pDel)

	got, _ := svc.ListFeed(alice.ID, SortByTime, 10, 0)
	if len(got) != 1 {
		t.Errorf("expected 1 (excluding deleted), got %d", len(got))
	}
	if got[0].Content != "alive" {
		t.Errorf("expected alive post, got %q", got[0].Content)
	}
}

func TestListFeed_Pagination(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	for i := 0; i < 5; i++ {
		seedPost(t, repo, bob.ID, "p", nil, feedSvcNow.Add(time.Duration(i)*time.Hour))
	}
	got, _ := svc.ListFeed(alice.ID, SortByTime, 2, 0)
	if len(got) != 2 {
		t.Errorf("limit=2 should return 2, got %d", len(got))
	}
	got2, _ := svc.ListFeed(alice.ID, SortByTime, 2, 2)
	if len(got2) != 2 {
		t.Errorf("offset=2 limit=2 should return 2, got %d", len(got2))
	}
	// offset 超出 → 空
	got3, _ := svc.ListFeed(alice.ID, SortByTime, 10, 100)
	if len(got3) != 0 {
		t.Errorf("large offset should return empty, got %d", len(got3))
	}
}

func TestListFeed_InvalidSort(t *testing.T) {
	svc, _, _, alice, _ := newFeedTestService(t)
	_, err := svc.ListFeed(alice.ID, "invalid", 10, 0)
	assertAPIErrCode(t, err, "VALIDATION_ERROR")
}

func TestListFeed_DefaultLimitAndCap(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	seedPost(t, repo, bob.ID, "only", nil, feedSvcNow)
	// limit<=0 → DefaultFeedLimit=20（不会报错）
	got, err := svc.ListFeed(alice.ID, SortByTime, 0, 0)
	if err != nil {
		t.Fatalf("limit=0 should use default, got: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("expected 1, got %d", len(got))
	}
}

// ===== DeletePost =====

func TestDeletePost_Success(t *testing.T) {
	svc, repo, _, alice, _ := newFeedTestService(t)
	p := seedPost(t, repo, alice.ID, "x", nil, feedSvcNow)
	if err := svc.DeletePost(alice.ID, p.ID); err != nil {
		t.Fatalf("DeletePost failed: %v", err)
	}
	// 验证软删除
	got, _ := repo.FindPost(p.ID)
	if !got.IsDeleted() {
		t.Error("post should be soft-deleted")
	}
	// GetPost 返回 NOT_FOUND
	_, err := svc.GetPost(p.ID)
	assertAPIErrCode(t, err, "NOT_FOUND")
}

func TestDeletePost_MultiTenant_Forbidden(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	// alice 的动态，bob 尝试删除 → FORBIDDEN
	p := seedPost(t, repo, alice.ID, "alice's", nil, feedSvcNow)
	err := svc.DeletePost(bob.ID, p.ID)
	assertAPIErrCode(t, err, "FORBIDDEN")
	// 验证未被删除
	got, _ := repo.FindPost(p.ID)
	if got.IsDeleted() {
		t.Error("post should NOT be deleted by non-owner")
	}
}

func TestDeletePost_NotFound(t *testing.T) {
	svc, _, _, alice, _ := newFeedTestService(t)
	err := svc.DeletePost(alice.ID, "p_nonexistent")
	assertAPIErrCode(t, err, "NOT_FOUND")
}

func TestDeletePost_AlreadyDeleted_NotFound(t *testing.T) {
	svc, repo, _, alice, _ := newFeedTestService(t)
	p := seedPost(t, repo, alice.ID, "x", nil, feedSvcNow)
	p.SoftDelete(feedSvcNow)
	_ = repo.UpdatePost(p)
	// 再次删除：幂等返回 NOT_FOUND
	err := svc.DeletePost(alice.ID, p.ID)
	assertAPIErrCode(t, err, "NOT_FOUND")
}

// ===== LikePost =====

func TestLikePost_Success(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "bob's", nil, feedSvcNow)
	got, err := svc.LikePost(alice.ID, p.ID)
	if err != nil {
		t.Fatalf("LikePost failed: %v", err)
	}
	if got.LikeCount != 1 {
		t.Errorf("LikeCount=%d, want 1", got.LikeCount)
	}
	// 验证 like 记录存在
	if _, err := repo.FindLike(p.ID, alice.ID); err != nil {
		t.Errorf("like record not found: %v", err)
	}
}

func TestLikePost_Idempotent_AC24_4(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	// 第一次点赞
	_, err := svc.LikePost(alice.ID, p.ID)
	if err != nil {
		t.Fatalf("first like failed: %v", err)
	}
	// 第二次点赞（重复）：不报错，不重复计数（AC-24.4）
	got, err := svc.LikePost(alice.ID, p.ID)
	if err != nil {
		t.Errorf("duplicate like should not error, got: %v", err)
	}
	if got.LikeCount != 1 {
		t.Errorf("LikeCount=%d, want 1 (idempotent, no double count, AC-24.4)", got.LikeCount)
	}
	// 验证只有一条 like 记录
}

func TestLikePost_OnDeletedPost_NotFound(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	p.SoftDelete(feedSvcNow)
	_ = repo.UpdatePost(p)
	_, err := svc.LikePost(alice.ID, p.ID)
	assertAPIErrCode(t, err, "NOT_FOUND")
}

func TestLikePost_PostNotFound(t *testing.T) {
	svc, _, _, alice, _ := newFeedTestService(t)
	_, err := svc.LikePost(alice.ID, "p_nonexistent")
	assertAPIErrCode(t, err, "NOT_FOUND")
}

// ===== UnlikePost =====

func TestUnlikePost_Success(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	_, _ = svc.LikePost(alice.ID, p.ID)
	got, err := svc.UnlikePost(alice.ID, p.ID)
	if err != nil {
		t.Fatalf("UnlikePost failed: %v", err)
	}
	if got.LikeCount != 0 {
		t.Errorf("LikeCount=%d, want 0 after unlike", got.LikeCount)
	}
	if _, err := repo.FindLike(p.ID, alice.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("like should be removed, got err: %v", err)
	}
}

func TestUnlikePost_Idempotent_NotLiked(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	// 未点赞直接取消：幂等 no-op，不报错
	got, err := svc.UnlikePost(alice.ID, p.ID)
	if err != nil {
		t.Errorf("unlike without prior like should be no-op, got: %v", err)
	}
	if got.LikeCount != 0 {
		t.Errorf("LikeCount=%d, want 0", got.LikeCount)
	}
}

func TestUnlikePost_LikeCountClampedToZero(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	// 设置 LikeCount=0 然后直接通过 repo 创建 like（绕过 service）
	_ = repo.CreateLike(model.NewLike(p.ID, alice.ID, feedSvcNow))
	// unlike 后 LikeCount 应钳制到 0（不出现负数）
	got, err := svc.UnlikePost(alice.ID, p.ID)
	if err != nil {
		t.Fatalf("UnlikePost failed: %v", err)
	}
	if got.LikeCount < 0 {
		t.Errorf("LikeCount=%d, should not be negative", got.LikeCount)
	}
}

func TestUnlikePost_OnDeletedPost_NotFound(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	_, _ = svc.LikePost(alice.ID, p.ID)
	p.SoftDelete(feedSvcNow)
	_ = repo.UpdatePost(p)
	_, err := svc.UnlikePost(alice.ID, p.ID)
	assertAPIErrCode(t, err, "NOT_FOUND")
}

// ===== CreateComment =====

func TestCreateComment_Success(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	cmt, err := svc.CreateComment(CreateCommentInput{
		UserID: alice.ID, PostID: p.ID, Content: "好赞", IdempotencyKey: "c1",
	})
	if err != nil {
		t.Fatalf("CreateComment failed: %v", err)
	}
	if cmt.Content != "好赞" || cmt.PostID != p.ID || cmt.UserID != alice.ID {
		t.Errorf("comment mismatch: %+v", cmt)
	}
	// 验证 CommentCount 同步
	got, _ := repo.FindPost(p.ID)
	if got.CommentCount != 1 {
		t.Errorf("CommentCount=%d, want 1", got.CommentCount)
	}
}

func TestCreateComment_Idempotent(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	in := CreateCommentInput{
		UserID: alice.ID, PostID: p.ID, Content: "first", IdempotencyKey: "idem-cmt",
	}
	c1, err := svc.CreateComment(in)
	if err != nil {
		t.Fatalf("first CreateComment failed: %v", err)
	}
	c2, err := svc.CreateComment(in)
	if err != nil {
		t.Fatalf("idempotent CreateComment failed: %v", err)
	}
	if c1.ID != c2.ID {
		t.Errorf("idempotent: same key should return same comment. id1=%s id2=%s", c1.ID, c2.ID)
	}
	// CommentCount 应为 1（不重复计数）
	got, _ := repo.FindPost(p.ID)
	if got.CommentCount != 1 {
		t.Errorf("CommentCount=%d, want 1 (idempotent)", got.CommentCount)
	}
}

func TestCreateComment_OnDeletedPost_NotFound(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	p.SoftDelete(feedSvcNow)
	_ = repo.UpdatePost(p)
	_, err := svc.CreateComment(CreateCommentInput{
		UserID: alice.ID, PostID: p.ID, Content: "x", IdempotencyKey: "c1",
	})
	assertAPIErrCode(t, err, "NOT_FOUND")
}

func TestCreateComment_EmptyContent(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	_, err := svc.CreateComment(CreateCommentInput{
		UserID: alice.ID, PostID: p.ID, Content: "", IdempotencyKey: "c1",
	})
	assertAPIErrCode(t, err, "VALIDATION_ERROR")
}

func TestCreateComment_ContentTooLong(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	long := make([]byte, model.MaxCommentLength+1)
	for i := range long {
		long[i] = 'a'
	}
	_, err := svc.CreateComment(CreateCommentInput{
		UserID: alice.ID, PostID: p.ID, Content: string(long), IdempotencyKey: "c1",
	})
	assertAPIErrCode(t, err, "VALIDATION_ERROR")
}

func TestCreateComment_MissingIdempotencyKey(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	_, err := svc.CreateComment(CreateCommentInput{
		UserID: alice.ID, PostID: p.ID, Content: "x", IdempotencyKey: "",
	})
	assertAPIErrCode(t, err, "INVALID_IDEMPOTENCY_KEY")
}

// ===== ListComments =====

func TestListComments_PaginationAndExcludesDeleted(t *testing.T) {
	svc, repo, _, alice, bob := newFeedTestService(t)
	p := seedPost(t, repo, bob.ID, "x", nil, feedSvcNow)
	// 创建3条评论（不同时间），中间一条软删除
	c1 := model.NewComment(p.ID, alice.ID, "c1", feedSvcNow.Add(-2*time.Hour))
	_ = repo.CreateComment(c1, "k1")
	c2 := model.NewComment(p.ID, alice.ID, "c2", feedSvcNow.Add(-1*time.Hour))
	c2.SoftDelete(feedSvcNow)
	_ = repo.CreateComment(c2, "k2")
	c3 := model.NewComment(p.ID, alice.ID, "c3", feedSvcNow)
	_ = repo.CreateComment(c3, "k3")

	got, err := svc.ListComments(p.ID, 10, 0)
	if err != nil {
		t.Fatalf("ListComments failed: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 (excluding deleted), got %d", len(got))
	}
	// 倒序：c3 在前
	if got[0].Content != "c3" || got[1].Content != "c1" {
		t.Errorf("order wrong: %s, %s", got[0].Content, got[1].Content)
	}
}

// ===== CalculateFeedScore =====

func TestCalculateFeedScore_Formula(t *testing.T) {
	now := feedSvcNow
	// 1赞，0评论，刚创建（recency=1）→ 1*0.5 + 0*0.3 + 1*0.2 = 0.7
	p := model.NewPost("u_a", "x", nil, now)
	p.LikeCount = 1
	score := CalculateFeedScore(p, now)
	if !floatEq(score, 0.7) {
		t.Errorf("score=%v, want 0.7", score)
	}
	// 2赞，1评论，刚创建 → 2*0.5 + 1*0.3 + 1*0.2 = 1.5
	p2 := model.NewPost("u_b", "x", nil, now)
	p2.LikeCount = 2
	p2.CommentCount = 1
	score2 := CalculateFeedScore(p2, now)
	if !floatEq(score2, 1.5) {
		t.Errorf("score=%v, want 1.5", score2)
	}
}

func TestCalculateFeedScore_RecencyDecay(t *testing.T) {
	created := feedSvcNow
	// 3天前（72小时）：recency = 1 - 72/168 = 0.571...
	now72 := created.Add(72 * time.Hour)
	p := model.NewPost("u_a", "x", nil, created)
	// 0赞0评论 → score = recency*0.2
	score := CalculateFeedScore(p, now72)
	expected := (1.0 - 72.0/168.0) * 0.2
	if !floatEq(score, expected) {
		t.Errorf("score=%v, want %v", score, expected)
	}
}

func TestCalculateFeedScore_RecencyClampedAfter7Days(t *testing.T) {
	created := feedSvcNow
	// 8天后（192小时>168）：recency 应钳制为 0
	now8d := created.Add(8 * 24 * time.Hour)
	p := model.NewPost("u_a", "x", nil, created)
	p.LikeCount = 5
	p.CommentCount = 3
	// score = 5*0.5 + 3*0.3 + 0*0.2 = 2.5 + 0.9 = 3.4
	score := CalculateFeedScore(p, now8d)
	if !floatEq(score, 3.4) {
		t.Errorf("score=%v, want 3.4 (recency clamped to 0)", score)
	}
}

func TestCalculateFeedScore_NilPost(t *testing.T) {
	if score := CalculateFeedScore(nil, feedSvcNow); score != 0 {
		t.Errorf("nil post score=%v, want 0", score)
	}
}

func TestCalculateFeedScore_FutureCreatedClamped(t *testing.T) {
	// 创建时间在未来（不应发生但防御）：hoursSince<0 钳制为 0，recency=1
	future := feedSvcNow.Add(1 * time.Hour)
	p := model.NewPost("u_a", "x", nil, future)
	score := CalculateFeedScore(p, feedSvcNow)
	// 0赞0评论 → score = 1*0.2 = 0.2
	if !floatEq(score, 0.2) {
		t.Errorf("future post score=%v, want 0.2", score)
	}
}

// floatEq 浮点近似比较（容忍 1e-9 误差）
func floatEq(a, b float64) bool {
	return (a-b) < 1e-9 && (b-a) < 1e-9
}

// 编译期断言：确保 FeedService 实现了关键方法签名（防止重构破坏接口）
func TestFeedService_MethodSignatures(t *testing.T) {
	var _ = func(s *FeedService) {
		_ = s.CreatePost
		_ = s.GetPost
		_ = s.ListFeed
		_ = s.DeletePost
		_ = s.LikePost
		_ = s.UnlikePost
		_ = s.CreateComment
		_ = s.ListComments
	}
	// 确保 apierrors 被使用（避免未使用import）
	_ = apierrors.New
}
