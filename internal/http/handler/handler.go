package handler

import (
	"context"
	"html/template"
	"net/http"
	"time"

	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/comment"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/post"
	render "01.tomorrow-school.ai/git/amadiuly/forum/internal/http"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/http/middleware"
	"github.com/google/uuid"
)

type Handler struct {
	postSvc    post.PostService
	commentSvc comment.CommentService
	tmpl       *template.Template
}

func NewHandler(tmpl *template.Template) *Handler {
	return &Handler{tmpl: tmpl}
}

func (h *Handler) HomePage(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{
		"IsAuthenticated": false,
	}

	_, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if ok {
		data["IsAuthenticated"] = true
	}

	var (
		postFilter = post.PostFilter{}
	)

	ctx, cancel := context.WithTimeout(r.Context(), time.Second*15)
	defer cancel()

	posts, err := h.postSvc.ListPosts(ctx, postFilter)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	homeData := render.HomePageData{
		Posts:           posts,
		IsAuthenticated: data,
	}

	render.Render(w, "home", &homeData, nil, h.tmpl)
}

func (h *Handler) ProfilePage(w http.ResponseWriter, r *http.Request) {
	render.Render(w, "profile", nil, nil, h.tmpl)
}
