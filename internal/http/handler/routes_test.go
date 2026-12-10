package handler_test

import (
	"context"
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"01.tomorrow-school.ai/git/amadiuly/forum/internal/db"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/category"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/user"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/http/handler"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/repository/sqlite"
	authsvc "01.tomorrow-school.ai/git/amadiuly/forum/internal/service/auth"
	contentsvc "01.tomorrow-school.ai/git/amadiuly/forum/internal/service/content"
	reactionsvc "01.tomorrow-school.ai/git/amadiuly/forum/internal/service/reaction"
	usersvc "01.tomorrow-school.ai/git/amadiuly/forum/internal/service/user"
	"01.tomorrow-school.ai/git/amadiuly/forum/utils"
	"github.com/google/uuid"
)

type forum struct {
	t      *testing.T
	router http.Handler
	conn   *db.ConnDB
}

func newForum(t *testing.T) *forum {
	t.Helper()
	conn, err := db.NewConnDB(filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	root := "../../.."
	for range 2 { // Applying migrations twice must not duplicate seeds.
		if err := utils.RunMigrator(conn.GetDB(), filepath.Join(root, "migrations")); err != nil {
			t.Fatal(err)
		}
	}
	tmpl, err := template.ParseGlob(filepath.Join(root, "templates", "*.html"))
	if err != nil {
		t.Fatal(err)
	}
	users := sqlite.NewUserRepo(conn)
	auth := authsvc.NewAuthService(sqlite.NewSessionRepo(conn), users)
	h := handler.NewHandler(tmpl,
		contentsvc.NewPostService(sqlite.NewPostRepo(conn)),
		contentsvc.NewCommentService(sqlite.NewCommentRepo(conn)),
		contentsvc.NewCategoryService(sqlite.NewCategoryRepo(conn)),
		usersvc.NewUserService(users),
		reactionsvc.NewPostReactionService(sqlite.NewPostReactionRepo(conn)),
		reactionsvc.NewCommentReactionService(sqlite.NewCommentReactionRepo(conn)),
	)
	return &forum{t, handler.NewRouter(auth, h, handler.NewAuthHandler(auth, tmpl)), conn}
}

func (f *forum) request(method, path, body string, cookie *http.Cookie, status int) *httptest.ResponseRecorder {
	f.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	f.router.ServeHTTP(response, req)
	if response.Code != status {
		f.t.Fatalf("%s %s: status %d, want %d; body: %s", method, path, response.Code, status, response.Body.String())
	}
	return response
}

func decode[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func (f *forum) register(name string) (*http.Cookie, uuid.UUID) {
	f.t.Helper()
	response := f.request("POST", "/auth/register", `{"username":"`+name+`","email":"`+name+`@example.com","password":"secret123"}`, nil, 201)
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly {
		f.t.Fatalf("missing session cookie: %v", cookies)
	}
	data := decode[struct {
		ID uuid.UUID `json:"user_id"`
	}](f.t, response)
	return cookies[0], data.ID
}

func (f *forum) admin(id uuid.UUID) {
	f.t.Helper()
	role := user.RoleAdmin
	if err := sqlite.NewUserRepo(f.conn).Update(context.Background(), user.UserUpdate{Role: &role}, id); err != nil {
		f.t.Fatal(err)
	}
}

func (f *forum) createPost(cookie *http.Cookie, categoryID uuid.UUID, title, content string) uuid.UUID {
	f.t.Helper()
	body, _ := json.Marshal(map[string]any{"title": title, "content": content, "categoryID": categoryID})
	response := f.request("POST", "/posts", string(body), cookie, 201)
	data := decode[struct {
		ID uuid.UUID `json:"id"`
	}](f.t, response)
	if data.ID == uuid.Nil || response.Header().Get("Location") != "/post/"+data.ID.String() {
		f.t.Fatalf("invalid created post: %s", response.Body.String())
	}
	return data.ID
}

func (f *forum) createComment(cookie *http.Cookie, postID uuid.UUID, content string) uuid.UUID {
	f.t.Helper()
	body, _ := json.Marshal(map[string]string{"content": content})
	response := f.request("POST", "/posts/"+postID.String()+"/comments", string(body), cookie, 201)
	return decode[struct {
		ID uuid.UUID `json:"id"`
	}](f.t, response).ID
}

func requireContains(t *testing.T, content string, needles ...string) {
	t.Helper()
	for _, needle := range needles {
		if !strings.Contains(content, needle) {
			t.Fatalf("expected %q in response: %s", needle, content)
		}
	}
}

func requireAbsent(t *testing.T, content string, needles ...string) {
	t.Helper()
	for _, needle := range needles {
		if strings.Contains(content, needle) {
			t.Fatalf("unexpected %q in response", needle)
		}
	}
}

func TestForumContentFlow(t *testing.T) {
	f := newForum(t)
	categories := decode[[]category.Category](t, f.request("GET", "/categories", "", nil, 200))
	if len(categories) != 3 {
		t.Fatalf("want 3 seed categories, got %d", len(categories))
	}
	owner, ownerID := f.register("owner")
	other, _ := f.register("reader")
	admin, adminID := f.register("admin")
	f.admin(adminID)
	if got := f.request("GET", "/", "", nil, 303).Header().Get("Location"); got != "/home" {
		t.Fatal(got)
	}
	f.request("GET", "/unknown", "", nil, 404)
	f.request("POST", "/posts", `{}`, nil, 401)
	f.request("GET", "/profile", "", nil, 401)
	f.request("GET", "/post", "", nil, 401)
	guest := f.request("GET", "/home", "", nil, 200).Body.String()
	requireContains(t, guest, `href="/auth/login"`, `href="/auth/register"`)
	requireAbsent(t, guest, `id="logoutBtn"`)
	requireContains(t, f.request("GET", "/post", "", owner, 200).Body.String(), `<select id="categoryId"`, categories[0].Name)

	postID := f.createPost(owner, categories[0].ID, "First discussion", "Preserve Case in Body needle-one")
	second := f.createPost(owner, categories[0].ID, "Second discussion", "A separate body for pagination")
	third := f.createPost(other, categories[1].ID, "Third discussion", "Another writer with needle-three")
	path := "/post/" + postID.String()
	detail := f.request("GET", path, "", nil, 200).Body.String()
	requireContains(t, detail, "First discussion", "Preserve Case in Body needle-one", "By owner", categories[0].Name, "Likes: 0")
	requireAbsent(t, detail, `id="editPostForm"`, `id="commentForm"`, `data-reaction-url=`)
	for _, query := range []string{"?search=first", "?search=needle-one", "?category=" + categories[0].ID.String() + "&search=needle-one", "?author=" + ownerID.String() + "&search=needle-one"} {
		home := f.request("GET", "/home"+query, "", nil, 200).Body.String()
		requireContains(t, home, `href="/post/`+postID.String()+`"`)
		requireAbsent(t, home, `href="/post/`+third.String()+`"`)
	}
	home := f.request("GET", "/home?author="+adminID.String(), "", nil, 200).Body.String()
	requireContains(t, home, "No posts found")
	firstPage := f.request("GET", "/home?category="+categories[0].ID.String()+"&limit=1", "", owner, 200).Body.String()
	requireContains(t, firstPage, `rel="next"`, `offset=1`, `id="logoutBtn"`)
	requireAbsent(t, firstPage, `rel="prev"`)
	lastPage := f.request("GET", "/home?category="+categories[0].ID.String()+"&limit=1&offset=1", "", owner, 200).Body.String()
	requireContains(t, lastPage, `rel="prev"`)
	requireAbsent(t, lastPage, `rel="next"`)
	for _, query := range []string{"?category=bad", "?author=" + uuid.Nil.String(), "?limit=0", "?limit=51", "?offset=-1", "?sort=invalid"} {
		f.request("GET", "/home"+query, "", nil, 400)
	}

	c1 := f.createComment(owner, postID, "A comment written by the owner")
	c2 := f.createComment(other, postID, "A comment written by the reader")
	ownerPage := f.request("GET", path, "", owner, 200).Body.String()
	requireContains(t, ownerPage, `id="editPostForm"`, `data-delete-url="/comments/`+c1.String()+`"`, "A comment written by the reader")
	requireAbsent(t, ownerPage, `data-delete-url="/comments/`+c2.String()+`"`)
	adminPage := f.request("GET", path, "", admin, 200).Body.String()
	requireContains(t, adminPage, `data-delete-url="/comments/`+c2.String()+`"`, `id="editPostForm"`)
	requireContains(t, f.request("GET", path+"?limit=1", "", nil, 200).Body.String(), `rel="next"`)
	requireContains(t, f.request("GET", path+"?limit=1&offset=1", "", nil, 200).Body.String(), `rel="prev"`)

	for _, endpoint := range []string{"posts/" + postID.String(), "comments/" + c1.String()} {
		endpoint := "/" + endpoint + "/reaction"
		for _, step := range []struct {
			body                             string
			current, likes, dislikes, status int
		}{
			{`{"type":1}`, 1, 1, 0, 200}, {`{"type":-1}`, -1, 0, 1, 200}, {`{"type":-1}`, 0, 0, 0, 200},
			{`{"type":1}`, 1, 1, 0, 200}, {`{"type":0}`, 0, 0, 0, 200}, {`{"type":0}`, 0, 0, 0, 200},
			{`{"type":2}`, 0, 0, 0, 400}, {`{}`, 0, 0, 0, 400}, {`{"type":null}`, 0, 0, 0, 400},
		} {
			response := f.request("POST", endpoint, step.body, owner, step.status)
			if step.status == 200 {
				data := decode[map[string]int](t, response)
				if data["type"] != step.current || data["likes"] != step.likes || data["dislikes"] != step.dislikes {
					t.Fatalf("unexpected reaction: %v", data)
				}
			}
		}
		f.request("POST", endpoint, `{"type":1}`, owner, 200)
		data := decode[map[string]int](t, f.request("POST", endpoint, `{"type":1}`, other, 200))
		if data["likes"] != 2 {
			t.Fatalf("reactions from distinct users not counted: %v", data)
		}
		f.request("POST", endpoint, `{"type":1}`, nil, 401)
	}
	requireContains(t, f.request("GET", path, "", owner, 200).Body.String(), "Likes: 2", `aria-pressed="true"`)

	f.request("PUT", "/posts/"+postID.String(), `{"title":"Reader cannot edit"}`, other, 403)
	f.request("DELETE", "/posts/"+postID.String(), "", other, 403)
	f.request("PUT", "/comments/"+c2.String(), `{"content":"Owner cannot edit this"}`, owner, 403)
	f.request("DELETE", "/comments/"+c2.String(), "", owner, 403)
	f.request("PUT", "/posts/"+postID.String(), `{"title":"Updated by owner"}`, owner, 200)
	f.request("PUT", "/comments/"+c1.String(), `{"content":"Updated by the owner"}`, owner, 200)
	f.request("PUT", "/posts/"+postID.String(), `{"title":"Moderated post"}`, admin, 200)
	f.request("PUT", "/comments/"+c2.String(), `{"content":"Moderated by the admin"}`, admin, 200)
	requireContains(t, f.request("GET", path, "", other, 200).Body.String(), "Moderated post", "Moderated by the admin", "Updated by the owner")
	f.request("DELETE", "/comments/"+c2.String(), "", admin, 204)
	f.request("DELETE", "/comments/"+c1.String(), "", owner, 204)
	f.request("DELETE", "/posts/"+postID.String(), "", admin, 204)
	f.request("GET", path, "", nil, 404)
	f.request("POST", "/posts/"+postID.String()+"/comments", `{"content":"A missing parent post"}`, owner, 404)
	f.request("DELETE", "/posts/"+second.String(), "", owner, 204)
}

func TestCategoryAdministration(t *testing.T) {
	f := newForum(t)
	admin, id := f.register("admin")
	other, _ := f.register("reader")
	f.admin(id)
	f.request("GET", "/admin/categories", "", other, 403)
	f.request("GET", "/admin/categories", "", nil, 401)
	requireContains(t, f.request("GET", "/admin/categories", "", admin, 200).Body.String(), "Manage categories")
	f.request("POST", "/categories", `{"name":"Games"}`, nil, 401)
	f.request("POST", "/categories", `{"name":"Games"}`, other, 403)
	f.request("POST", "/categories", `{"name":"   "}`, admin, 400)
	f.request("POST", "/categories", `{"name":"Games"}`, admin, 201)
	f.request("POST", "/categories", `{"name":" Games "}`, admin, 409)
	categories := decode[[]category.Category](t, f.request("GET", "/categories?search=games", "", nil, 200))
	if len(categories) != 1 || categories[0].Name != "Games" {
		t.Fatalf("filtered categories: %v", categories)
	}
	categoryPath := "/categories/" + categories[0].ID.String()
	f.request("PUT", categoryPath, `{"name":"Changed"}`, other, 403)
	f.request("DELETE", categoryPath, "", other, 403)
	f.request("PUT", categoryPath, `{"name":"General"}`, admin, 409)
	f.request("PUT", categoryPath, `{"name":"  Updated category  "}`, admin, 200)
	categories = decode[[]category.Category](t, f.request("GET", "/categories?search=updated", "", nil, 200))
	if len(categories) != 1 || categories[0].Name != "Updated category" {
		t.Fatalf("category rename failed: %v", categories)
	}
	postID := f.createPost(other, categories[0].ID, "Category post", "Post attached to a temporary category")
	f.createComment(other, postID, "A comment that should cascade")
	f.request("POST", "/posts/"+postID.String()+"/reaction", `{"type":1}`, other, 200)
	f.request("DELETE", categoryPath, "", admin, 204)
	f.request("GET", "/post/"+postID.String(), "", nil, 404)
	f.request("DELETE", categoryPath, "", admin, 404)
	f.request("PUT", categoryPath, `{"name":"Missing category"}`, admin, 404)
	f.request("PUT", "/categories/bad", `{"name":"Bad ID"}`, admin, 400)
}

func TestProfileAndSessionLifecycle(t *testing.T) {
	f := newForum(t)
	cookie, id := f.register("alice")
	f.register("taken")
	f.request("POST", "/auth/register", `{"username":"alice","email":"alice@example.com","password":"secret123"}`, nil, 409)
	f.request("PUT", "/profile", `{"username":"   ALICE_NEW  ","email":" ALICE_NEW@EXAMPLE.COM ","visibility":"private"}`, cookie, 200)
	page := f.request("GET", "/profile", "", cookie, 200).Body.String()
	requireContains(t, page, "alice_new", "alice_new@example.com", "private", "My posts")
	requireAbsent(t, page, "$2a$", "$2b$", "password_hash")
	for _, body := range []string{`{}`, `{"username":" "}`, `{"username":"a b c"}`, `{"email":"Name <me@example.com>"}`, `{"visibility":"other"}`, `{"role":"admin"}`, `{"passwordHash":"abc"}`} {
		f.request("PUT", "/profile", body, cookie, 400)
	}
	f.request("PUT", "/profile", `{"email":"taken@example.com"}`, cookie, 409)
	login := f.request("POST", "/auth/login", `{"usernameOrEmail":"alice_new","password":"secret123"}`, nil, 200)
	secondSession := login.Result().Cookies()[0]
	f.request("PUT", "/profile/change-password", `{"oldPassword":"incorrect","newPassword":"newsecret123"}`, cookie, 400)
	f.request("PUT", "/profile/change-password", `{"oldPassword":"secret123","newPassword":"short"}`, cookie, 400)
	changed := f.request("PUT", "/profile/change-password", `{"oldPassword":"secret123","newPassword":"newsecret123"}`, cookie, 200)
	current := changed.Result().Cookies()[0]
	f.request("GET", "/profile", "", cookie, 401)
	f.request("GET", "/profile", "", secondSession, 401)
	f.request("GET", "/profile", "", current, 200)
	f.request("POST", "/auth/login", `{"usernameOrEmail":"alice_new","password":"secret123"}`, nil, 401)
	f.request("POST", "/auth/login", `{"usernameOrEmail":"alice_new@example.com","password":"newsecret123"}`, nil, 200)
	f.request("POST", "/auth/logout", "", current, 200)
	f.request("GET", "/profile", "", current, 401)
	requireContains(t, f.request("GET", "/home", "", current, 200).Body.String(), `href="/auth/login"`)
	malformed := &http.Cookie{Name: "session_id", Value: "bad"}
	f.request("GET", "/profile", "", malformed, 401)
	f.request("GET", "/home", "", malformed, 200)

	// Expired sessions must be rejected before cleanup runs.
	expiredID := uuid.New()
	_, err := f.conn.GetDB().Exec(`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`, expiredID, id, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	f.request("GET", "/profile", "", &http.Cookie{Name: "session_id", Value: expiredID.String()}, 401)
	login = f.request("POST", "/auth/login", `{"usernameOrEmail":"alice_new","password":"newsecret123"}`, nil, 200)
	current = login.Result().Cookies()[0]
	categories := decode[[]category.Category](t, f.request("GET", "/categories", "", nil, 200))
	postID := f.createPost(current, categories[0].ID, "Account deletion", "Content belonging to the deleted account")
	cID := f.createComment(current, postID, "Comment belonging to the deleted account")
	f.request("POST", "/comments/"+cID.String()+"/reaction", `{"type":1}`, current, 200)
	deleted := f.request("DELETE", "/profile", "", current, 204)
	if deleted.Result().Cookies()[0].MaxAge >= 0 {
		t.Fatal("session cookie was not cleared")
	}
	f.request("GET", "/profile", "", current, 401)
	f.request("GET", "/post/"+postID.String(), "", nil, 404)
	var count int
	if err := f.conn.GetDB().QueryRow(`SELECT COUNT(*) FROM sessions WHERE user_id = ?`, id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("sessions not cascaded: %d %v", count, err)
	}
}

func TestInvalidContentRequests(t *testing.T) {
	f := newForum(t)
	cookie, _ := f.register("alice")
	categories := decode[[]category.Category](t, f.request("GET", "/categories", "", nil, 200))
	for _, body := range []string{`null`, `[]`, `{}`, `{"title":"Short"}`, `{"authorID":"fake"}`, `{} {}`, `{"categoryID":"bad"}`, `{"categoryID":"` + uuid.Nil.String() + `"}`, `{"title":"Valid title","content":"Long enough content","categoryID":"` + categories[0].ID.String() + `","unexpected":true}`} {
		f.request("POST", "/posts", body, cookie, 400)
	}
	f.request("POST", "/posts", `{"title":"Valid title","content":"Long enough content","categoryID":"`+uuid.NewString()+`"}`, cookie, 404)
	id := f.createPost(cookie, categories[0].ID, "Valid title", "Long enough content")
	for _, body := range []string{`{}`, `{"title":""}`, `{"content":""}`, `{"categoryID":"` + uuid.Nil.String() + `"}`} {
		f.request("PUT", "/posts/"+id.String(), body, cookie, 400)
	}
	f.request("POST", "/posts/"+id.String()+"/comments", `{"content":"short"}`, cookie, 400)
	f.request("GET", "/post/bad", "", nil, 400)
	f.request("GET", "/post/"+uuid.NewString(), "", nil, 404)
	f.request("POST", "/comments/"+uuid.NewString()+"/reaction", `{"type":1}`, cookie, 404)
	f.request("POST", "/posts/"+uuid.NewString()+"/reaction", `{"type":1}`, cookie, 404)
	f.request("POST", "/posts", "", cookie, 415)
}

func TestAPIDocumentationIsPublic(t *testing.T) {
	f := newForum(t)
	page := f.request("GET", "/docs", "", nil, 200)
	requireContains(t, page.Body.String(), "SwaggerUIBundle", "/openapi.json", "withCredentials: true", "validatorUrl: null")
	spec := decode[map[string]any](t, f.request("GET", "/openapi.json", "", nil, 200))
	if spec["openapi"] != "3.1.0" {
		t.Fatal("incorrect OpenAPI document")
	}
	f.request("GET", "/docs/private-file", "", nil, 404)
}
