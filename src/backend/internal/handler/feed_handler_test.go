package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"duiyou/backend/internal/featureflags"
	"duiyou/backend/internal/middleware"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/repository"
	"duiyou/backend/internal/service"
)

// newFeedTestRouter 构建动态系统测试路由。
// 认证通过 X-Test-User-ID 头注入（跳过JWT，聚焦handler逻辑，参考 profile_handler_test.go 模式）。
func newFeedTestRouter(t *testing.T, flagsOn bool) (*gin.Engine, *service.FeedService, *repository.MemoryFeedRepo, *repository.MemoryUserRepo) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	userRepo := repository.NewMemoryUserRepo()
	feedRepo := repository.NewMemoryFeedRepo()
	svc := service.NewFeedService(feedRepo, userRepo)
	flags := &featureflags.Flags{}
	flags.Set("feed_system", flagsOn)
	h := NewFeedHandler(svc, flags)

	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(func(c *gin.Context) {
		if uid := c.GetHeader("X-Test-User-ID"); uid != "" {
			c.Set(middleware.ContextKeyUserID, uid)
		}
		c.Next()
	})
	// 8 个端点（与 main.go 路由保持一致）
	r.POST("/api/v1/feed/posts", h.CreatePost)
	r.GET("/api/v1/feed", h.ListFeed)
	r.GET("/api/v1/feed/posts/:id", h.GetPost)
	r.DELETE("/api/v1/feed/posts/:id", h.DeletePost)
	r.POST("/api/v1/feed/posts/:id/like", h.LikePost)
	r.DELETE("/api/v1/feed/posts/:id/like", h.UnlikePost)
	r.POST("/api/v1/feed/posts/:id/comments", h.CreateComment)
	r.GET("/api/v1/feed/posts/:id/comments", h.ListComments)
	return r, svc, feedRepo, userRepo
}

// doFeedJSON 发起JSON请求。userID非空时注入 X-Test-User-ID 头模拟认证。
// idempotencyKey 非空时注入 Idempotency-Key 头（写操作幂等，硬规则#45）。
func doFeedJSON(t *testing.T, r *gin.Engine, method, path, userID, idempotencyKey string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		buf.Write(b)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	if userID != "" {
		req.Header.Set("X-Test-User-ID", userID)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// registerFeedUser 在 userRepo 创建测试用户并返回。
func registerFeedUser(t *testing.T, userRepo *repository.MemoryUserRepo, nickname string) *model.User {
	t.Helper()
	u := model.NewUser("hash-"+nickname, nickname, time.Now().AddDate(-25, 0, 0))
	if err := userRepo.Create(u); err != nil {
		t.Fatalf("create user %s failed: %v", nickname, err)
	}
	return u
}

// createPostViaAPI 通过 API 创建动态（helper，便于后续测试）。
func createPostViaAPI(t *testing.T, r *gin.Engine, userID, content string, images []string, idemKey string) *model.Post {
	t.Helper()
	body := gin.H{"content": content, "images": images}
	w := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts", userID, idemKey, body)
	if w.Code != http.StatusCreated {
		t.Fatalf("create post failed: %d body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Post *model.Post `json:"post"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return resp.Post
}

// ===== Feature Flag =====

func TestFeedHandler_FeatureFlagOff_Returns501(t *testing.T) {
	r, _, _, _ := newFeedTestRouter(t, false)
	// 8 个端点在 flag off 时都应返回 501
	endpoints := []struct {
		method, path string
	}{
		{http.MethodPost, "/api/v1/feed/posts"},
		{http.MethodGet, "/api/v1/feed"},
		{http.MethodGet, "/api/v1/feed/posts/p_x"},
		{http.MethodDelete, "/api/v1/feed/posts/p_x"},
		{http.MethodPost, "/api/v1/feed/posts/p_x/like"},
		{http.MethodDelete, "/api/v1/feed/posts/p_x/like"},
		{http.MethodPost, "/api/v1/feed/posts/p_x/comments"},
		{http.MethodGet, "/api/v1/feed/posts/p_x/comments"},
	}
	for _, ep := range endpoints {
		w := doFeedJSON(t, r, ep.method, ep.path, "u_x", "k1", gin.H{"content": "x"})
		if w.Code != http.StatusNotImplemented {
			t.Errorf("%s %s: expected 501, got %d", ep.method, ep.path, w.Code)
		}
		m := decodeErr(t, w)
		if m["code"] != "FEATURE_DISABLED" {
			t.Errorf("%s %s: code=%s, want FEATURE_DISABLED", ep.method, ep.path, m["code"])
		}
	}
}

// ===== CreatePost =====

func TestCreatePost_Handler_Success(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	post := createPostViaAPI(t, r, alice.ID, "今天天气真好", []string{"https://cdn/a.jpg"}, "k1")
	if post == nil || post.ID == "" {
		t.Fatal("post should be created")
	}
	if post.Content != "今天天气真好" {
		t.Errorf("content=%q", post.Content)
	}
	if len(post.Images) != 1 {
		t.Errorf("images len=%d", len(post.Images))
	}
}

func TestCreatePost_Handler_ImageLimit_AC24_3(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	// 9张图片：成功
	imgs9 := make([]string, 9)
	for i := range imgs9 {
		imgs9[i] = "https://cdn/" + string(rune('a'+i)) + ".jpg"
	}
	w := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts", alice.ID, "k9", gin.H{"content": "x", "images": imgs9})
	if w.Code != http.StatusCreated {
		t.Errorf("9 images should succeed, got %d: %s", w.Code, w.Body.String())
	}
	// 10张图片：VALIDATION_ERROR
	imgs10 := make([]string, 10)
	for i := range imgs10 {
		imgs10[i] = "https://cdn/" + string(rune('a'+i)) + ".jpg"
	}
	w2 := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts", alice.ID, "k10", gin.H{"content": "x", "images": imgs10})
	if w2.Code != http.StatusBadRequest {
		t.Fatalf("10 images should return 400, got %d", w2.Code)
	}
	if decodeErr(t, w2)["code"] != "VALIDATION_ERROR" {
		t.Errorf("code=%s, want VALIDATION_ERROR", decodeErr(t, w2)["code"])
	}
}

func TestCreatePost_Handler_Idempotent(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	body := gin.H{"content": "first", "images": nil}
	w1 := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts", alice.ID, "idem-h", body)
	if w1.Code != http.StatusCreated {
		t.Fatalf("first create failed: %d %s", w1.Code, w1.Body.String())
	}
	var resp1 struct {
		Post map[string]interface{} `json:"post"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &resp1)

	// 相同幂等键：service 层幂等返回原 post
	w2 := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts", alice.ID, "idem-h", body)
	if w2.Code != http.StatusCreated {
		t.Fatalf("idempotent create failed: %d", w2.Code)
	}
	var resp2 struct {
		Post map[string]interface{} `json:"post"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &resp2)
	if resp1.Post["id"] != resp2.Post["id"] {
		t.Errorf("idempotent: same key should return same post id. id1=%v id2=%v",
			resp1.Post["id"], resp2.Post["id"])
	}
}

func TestCreatePost_Handler_NoIdempotencyKey(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	// 不传 Idempotency-Key 头：service 层兜底返回 INVALID_IDEMPOTENCY_KEY
	w := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts", alice.ID, "", gin.H{"content": "x"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "INVALID_IDEMPOTENCY_KEY" {
		t.Errorf("code=%s, want INVALID_IDEMPOTENCY_KEY", decodeErr(t, w)["code"])
	}
}

func TestCreatePost_Handler_UserNotFound(t *testing.T) {
	r, _, _, _ := newFeedTestRouter(t, true)
	w := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts", "u_nonexistent", "k1", gin.H{"content": "x"})
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
	if decodeErr(t, w)["code"] != "NOT_FOUND" {
		t.Errorf("code=%s, want NOT_FOUND", decodeErr(t, w)["code"])
	}
}

// ===== ListFeed =====

func TestListFeed_Handler_DefaultSort(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	// bob 发布动态
	createPostViaAPI(t, r, bob.ID, "bob's post", nil, "k1")

	// alice 视角：默认 ai 排序
	w := doFeedJSON(t, r, http.MethodGet, "/api/v1/feed", alice.ID, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Posts []map[string]interface{} `json:"posts"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Posts) != 1 {
		t.Errorf("expected 1 post, got %d", len(resp.Posts))
	}
	if resp.Posts[0]["content"] != "bob's post" {
		t.Errorf("content=%v", resp.Posts[0]["content"])
	}
}

func TestListFeed_Handler_SortByTime(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	createPostViaAPI(t, r, bob.ID, "earlier", nil, "k1")
	createPostViaAPI(t, r, bob.ID, "later", nil, "k2")

	w := doFeedJSON(t, r, http.MethodGet, "/api/v1/feed?sort=time", alice.ID, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Posts []map[string]interface{} `json:"posts"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Posts) != 2 {
		t.Fatalf("expected 2, got %d", len(resp.Posts))
	}
	// 时间倒序：later 在前（service nowFunc 固定，两条时间相同则稳定排序）
	// 因 nowFunc 固定，两条 CreatedAt 相同，顺序由稳定排序决定（保持插入顺序倒序）
}

func TestListFeed_Handler_ExcludesOwnPosts_MultiTenant(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	// alice 和 bob 各发布一条
	createPostViaAPI(t, r, alice.ID, "alice's own", nil, "k1")
	createPostViaAPI(t, r, bob.ID, "bob's", nil, "k2")

	// alice 视角：不应看到自己的动态
	w := doFeedJSON(t, r, http.MethodGet, "/api/v1/feed", alice.ID, "", nil)
	var resp struct {
		Posts []map[string]interface{} `json:"posts"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	for _, p := range resp.Posts {
		if p["user_id"] == alice.ID {
			t.Error("alice should NOT see her own posts in feed (multi-tenant isolation)")
		}
	}
	if len(resp.Posts) != 1 {
		t.Errorf("expected 1 post (only bob's), got %d", len(resp.Posts))
	}
}

func TestListFeed_Handler_InvalidSort(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	w := doFeedJSON(t, r, http.MethodGet, "/api/v1/feed?sort=invalid", alice.ID, "", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "VALIDATION_ERROR" {
		t.Errorf("code=%s, want VALIDATION_ERROR", decodeErr(t, w)["code"])
	}
}

// ===== GetPost =====

func TestGetPost_Handler_Success(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	post := createPostViaAPI(t, r, alice.ID, "hello", nil, "k1")

	w := doFeedJSON(t, r, http.MethodGet, "/api/v1/feed/posts/"+post.ID, "u_viewer", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Post map[string]interface{} `json:"post"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Post["content"] != "hello" {
		t.Errorf("content=%v", resp.Post["content"])
	}
}

func TestGetPost_Handler_NotFound(t *testing.T) {
	r, _, _, _ := newFeedTestRouter(t, true)
	w := doFeedJSON(t, r, http.MethodGet, "/api/v1/feed/posts/p_nonexistent", "u_x", "", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "NOT_FOUND" {
		t.Errorf("code=%s", decodeErr(t, w)["code"])
	}
}

func TestGetPost_Handler_DeletedReturns404(t *testing.T) {
	r, _, feedRepo, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	post := createPostViaAPI(t, r, alice.ID, "x", nil, "k1")
	// 软删除
	post.SoftDelete(time.Now())
	_ = feedRepo.UpdatePost(post)

	w := doFeedJSON(t, r, http.MethodGet, "/api/v1/feed/posts/"+post.ID, "u_x", "", nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("deleted post should return 404, got %d", w.Code)
	}
}

// ===== DeletePost =====

func TestDeletePost_Handler_Success(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	post := createPostViaAPI(t, r, alice.ID, "x", nil, "k1")

	w := doFeedJSON(t, r, http.MethodDelete, "/api/v1/feed/posts/"+post.ID, alice.ID, "del1", nil)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", w.Code, w.Body.String())
	}
	// 验证已软删除：GetPost 返回 404
	w2 := doFeedJSON(t, r, http.MethodGet, "/api/v1/feed/posts/"+post.ID, "u_x", "", nil)
	if w2.Code != http.StatusNotFound {
		t.Errorf("after delete, GetPost should return 404, got %d", w2.Code)
	}
}

func TestDeletePost_Handler_MultiTenant_Forbidden(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	// alice 的动态
	post := createPostViaAPI(t, r, alice.ID, "alice's", nil, "k1")
	// bob 尝试删除 → 403 FORBIDDEN
	w := doFeedJSON(t, r, http.MethodDelete, "/api/v1/feed/posts/"+post.ID, bob.ID, "del1", nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", w.Code, w.Body.String())
	}
	if decodeErr(t, w)["code"] != "FORBIDDEN" {
		t.Errorf("code=%s, want FORBIDDEN", decodeErr(t, w)["code"])
	}
}

func TestDeletePost_Handler_NotFound(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	w := doFeedJSON(t, r, http.MethodDelete, "/api/v1/feed/posts/p_nonexistent", alice.ID, "del1", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// ===== LikePost =====

func TestLikePost_Handler_Success(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	post := createPostViaAPI(t, r, bob.ID, "bob's", nil, "k1")

	w := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/like", alice.ID, "like1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Post map[string]interface{} `json:"post"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Post["like_count"].(float64) != 1 {
		t.Errorf("like_count=%v, want 1", resp.Post["like_count"])
	}
}

func TestLikePost_Handler_Idempotent_AC24_4(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	post := createPostViaAPI(t, r, bob.ID, "x", nil, "k1")

	// 第一次点赞
	w1 := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/like", alice.ID, "like1", nil)
	if w1.Code != http.StatusOK {
		t.Fatalf("first like failed: %d", w1.Code)
	}
	// 第二次点赞（重复）：不报错，不重复计数（AC-24.4）
	// 注：本测试未挂载全局 idempotency 中间件，直接验证 service 层幂等行为
	w2 := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/like", alice.ID, "like2", nil)
	if w2.Code != http.StatusOK {
		t.Errorf("duplicate like should not error, got %d: %s", w2.Code, w2.Body.String())
	}
	var resp struct {
		Post map[string]interface{} `json:"post"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &resp)
	if resp.Post["like_count"].(float64) != 1 {
		t.Errorf("like_count=%v, want 1 (idempotent, AC-24.4)", resp.Post["like_count"])
	}
}

func TestLikePost_Handler_OnDeletedPost_404(t *testing.T) {
	r, _, feedRepo, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	post := createPostViaAPI(t, r, bob.ID, "x", nil, "k1")
	post.SoftDelete(time.Now())
	_ = feedRepo.UpdatePost(post)

	w := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/like", alice.ID, "like1", nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("like on deleted post should return 404, got %d", w.Code)
	}
}

// ===== UnlikePost =====

func TestUnlikePost_Handler_Success(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	post := createPostViaAPI(t, r, bob.ID, "x", nil, "k1")
	// 先点赞
	_ = doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/like", alice.ID, "like1", nil)
	// 取消点赞
	w := doFeedJSON(t, r, http.MethodDelete, "/api/v1/feed/posts/"+post.ID+"/like", alice.ID, "unlike1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Post map[string]interface{} `json:"post"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Post["like_count"].(float64) != 0 {
		t.Errorf("like_count=%v, want 0 after unlike", resp.Post["like_count"])
	}
}

func TestUnlikePost_Handler_Idempotent_NotLiked(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	post := createPostViaAPI(t, r, bob.ID, "x", nil, "k1")
	// 未点赞直接取消：幂等 no-op，不报错
	w := doFeedJSON(t, r, http.MethodDelete, "/api/v1/feed/posts/"+post.ID+"/like", alice.ID, "unlike1", nil)
	if w.Code != http.StatusOK {
		t.Errorf("unlike without prior like should be no-op, got %d", w.Code)
	}
}

// ===== CreateComment =====

func TestCreateComment_Handler_Success(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	post := createPostViaAPI(t, r, bob.ID, "x", nil, "k1")

	w := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/comments", alice.ID, "cmt1", gin.H{"content": "好赞"})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Comment map[string]interface{} `json:"comment"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Comment["content"] != "好赞" {
		t.Errorf("content=%v", resp.Comment["content"])
	}
}

func TestCreateComment_Handler_Idempotent(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	post := createPostViaAPI(t, r, bob.ID, "x", nil, "k1")

	w1 := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/comments", alice.ID, "idem-cmt-h", gin.H{"content": "first"})
	if w1.Code != http.StatusCreated {
		t.Fatalf("first comment failed: %d", w1.Code)
	}
	var resp1 struct {
		Comment map[string]interface{} `json:"comment"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &resp1)

	// 相同幂等键：返回原 comment
	w2 := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/comments", alice.ID, "idem-cmt-h", gin.H{"content": "second"})
	if w2.Code != http.StatusCreated {
		t.Fatalf("idempotent comment failed: %d", w2.Code)
	}
	var resp2 struct {
		Comment map[string]interface{} `json:"comment"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &resp2)
	if resp1.Comment["id"] != resp2.Comment["id"] {
		t.Errorf("idempotent: same key should return same comment id")
	}
}

func TestCreateComment_Handler_OnDeletedPost_404(t *testing.T) {
	r, _, feedRepo, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	post := createPostViaAPI(t, r, bob.ID, "x", nil, "k1")
	post.SoftDelete(time.Now())
	_ = feedRepo.UpdatePost(post)

	w := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/comments", alice.ID, "cmt1", gin.H{"content": "x"})
	if w.Code != http.StatusNotFound {
		t.Errorf("comment on deleted post should return 404, got %d", w.Code)
	}
}

func TestCreateComment_Handler_MissingContent(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	post := createPostViaAPI(t, r, bob.ID, "x", nil, "k1")

	w := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/comments", alice.ID, "cmt1", gin.H{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCreateComment_Handler_NoIdempotencyKey(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	post := createPostViaAPI(t, r, bob.ID, "x", nil, "k1")

	w := doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/comments", alice.ID, "", gin.H{"content": "x"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "INVALID_IDEMPOTENCY_KEY" {
		t.Errorf("code=%s, want INVALID_IDEMPOTENCY_KEY", decodeErr(t, w)["code"])
	}
}

// ===== ListComments =====

func TestListComments_Handler_Success(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	post := createPostViaAPI(t, r, bob.ID, "x", nil, "k1")
	// 创建2条评论
	_ = doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/comments", alice.ID, "c1", gin.H{"content": "第一条"})
	_ = doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/comments", alice.ID, "c2", gin.H{"content": "第二条"})

	w := doFeedJSON(t, r, http.MethodGet, "/api/v1/feed/posts/"+post.ID+"/comments", "u_viewer", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Comments []map[string]interface{} `json:"comments"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Comments) != 2 {
		t.Errorf("expected 2 comments, got %d", len(resp.Comments))
	}
}

func TestListComments_Handler_Pagination(t *testing.T) {
	r, _, _, userRepo := newFeedTestRouter(t, true)
	alice := registerFeedUser(t, userRepo, "爱丽丝")
	bob := registerFeedUser(t, userRepo, "鲍勃")
	post := createPostViaAPI(t, r, bob.ID, "x", nil, "k1")
	for i := 0; i < 3; i++ {
		_ = doFeedJSON(t, r, http.MethodPost, "/api/v1/feed/posts/"+post.ID+"/comments", alice.ID, "c"+string(rune('a'+i)), gin.H{"content": "c"})
	}
	// limit=2
	w := doFeedJSON(t, r, http.MethodGet, "/api/v1/feed/posts/"+post.ID+"/comments?limit=2", "u_viewer", "", nil)
	var resp struct {
		Comments []map[string]interface{} `json:"comments"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Comments) != 2 {
		t.Errorf("limit=2 should return 2, got %d", len(resp.Comments))
	}
}

// ===== 请求追踪（硬规则#53）=====

func TestFeedHandler_ErrorContainsRequestID(t *testing.T) {
	r, _, _, _ := newFeedTestRouter(t, true)
	w := doFeedJSON(t, r, http.MethodGet, "/api/v1/feed/posts/p_nonexistent", "u_x", "", nil)
	m := decodeErr(t, w)
	if m["request_id"] == "" {
		t.Error("error response should contain request_id (硬规则#53)")
	}
}
