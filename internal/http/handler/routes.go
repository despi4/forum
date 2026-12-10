package handler

import (
	"net/http"

	"01.tomorrow-school.ai/git/amadiuly/forum/docs"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/auth"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/user"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/http/middleware"
)

func NewRouter(authSvc auth.AuthService, h *Handler, authHandler *AuthHandler) http.Handler {
	router := http.NewServeMux()
	docs.RegisterRoutes(router)
	public := func(pattern string, fn http.HandlerFunc) {
		router.Handle(pattern, middleware.AuthMiddleware(authSvc, fn, true))
	}
	private := func(pattern string, fn http.HandlerFunc) {
		router.Handle(pattern, middleware.AuthMiddleware(authSvc, fn, false))
	}
	admin := func(pattern string, fn http.HandlerFunc) {
		router.Handle(pattern, middleware.AuthMiddleware(authSvc, middleware.RoleMiddleware(h.userSvc, user.RoleAdmin, fn), false))
	}
	router.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/home", http.StatusSeeOther) })
	router.Handle("GET /auth/register", middleware.GuestMiddleware(authSvc, http.HandlerFunc(authHandler.RegisterPage)))
	router.HandleFunc("POST /auth/register", authHandler.Register)
	router.Handle("GET /auth/login", middleware.GuestMiddleware(authSvc, http.HandlerFunc(authHandler.LoginPage)))
	router.HandleFunc("POST /auth/login", authHandler.Login)
	private("POST /auth/logout", authHandler.Logout)
	public("GET /home", h.HomePage)
	private("GET /profile", h.ProfilePage)
	private("PUT /profile", h.UpdateProfile)
	private("DELETE /profile", h.DeleteProfile)
	private("PUT /profile/change-password", authHandler.ChangePassword)
	private("GET /post", h.PostPage)
	public("GET /post/{id}", h.PostDetail)
	private("POST /posts", h.CreatePost)
	private("PUT /posts/{id}", h.UpdatePost)
	private("DELETE /posts/{id}", h.DeletePost)
	private("POST /posts/{id}/comments", h.CreateComment)
	private("PUT /comments/{id}", h.UpdateComment)
	private("DELETE /comments/{id}", h.DeleteComment)
	private("POST /posts/{id}/reaction", h.PostReaction)
	private("POST /comments/{id}/reaction", h.CommentReaction)
	public("GET /categories", h.ListCategories)
	admin("GET /admin/categories", h.AdminCategoriesPage)
	admin("POST /categories", h.CreateCategory)
	admin("PUT /categories/{id}", h.UpdateCategory)
	admin("DELETE /categories/{id}", h.DeleteCategory)
	return router
}
