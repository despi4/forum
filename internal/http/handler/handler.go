package handler

import (
	"context"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/category"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/comment"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/post"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/reaction"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/user"
	render "01.tomorrow-school.ai/git/amadiuly/forum/internal/http"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/http/middleware"
	"github.com/google/uuid"
)

type Handler struct {
	postSvc            post.PostService
	commentSvc         comment.CommentService
	categorySvc        category.CategoryService
	userSvc            user.UserService
	postReactionSvc    reaction.PostReactionService
	commentReactionSvc reaction.CommentReactionService
	tmpl               *template.Template
}

func NewHandler(tmpl *template.Template, posts post.PostService, comments comment.CommentService, categories category.CategoryService, users user.UserService, postReactions reaction.PostReactionService, commentReactions reaction.CommentReactionService) *Handler {
	return &Handler{posts, comments, categories, users, postReactions, commentReactions, tmpl}
}

type PageData struct {
	IsAuthenticated bool
	IsAdmin         bool
	User            *user.User
	Posts           []post.Post
	Categories      []category.Category
	Search          string
	CategoryID      string
	AuthorID        string
	Sort            string
	Limit           int
	PreviousURL     string
	NextURL         string
	Post            *post.Post
	Author          string
	Category        string
	Counts          *reaction.ReactionsCount
	MyReaction      reaction.ReactionType
	CanManage       bool
	Comments        []CommentView
}

type CommentView struct {
	comment.Comment
	Author     string
	Counts     *reaction.ReactionsCount
	MyReaction reaction.ReactionType
	CanManage  bool
}

func (h *Handler) pageData(r *http.Request) (PageData, error) {
	data := PageData{}
	if id, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID); ok {
		current, err := h.userSvc.GetMe(r.Context(), id)
		if err != nil {
			return data, err
		}
		data.User, data.IsAuthenticated, data.IsAdmin = current, true, current.Role == user.RoleAdmin
	}
	return data, nil
}

func pagination(r *http.Request) (limit, offset int, err error) {
	limit = 10
	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 50 {
			return 0, 0, post.ErrInvalidArgument
		}
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		offset, err = strconv.Atoi(raw)
		if err != nil || offset < 0 || offset > 1_000_000 {
			return 0, 0, post.ErrInvalidArgument
		}
	}
	return limit, offset, nil
}

func pageURL(r *http.Request, limit, offset int) string {
	target := *r.URL
	values := target.Query()
	values.Set("limit", strconv.Itoa(limit))
	values.Set("offset", strconv.Itoa(offset))
	target.RawQuery = values.Encode()
	return target.RequestURI()
}

func (h *Handler) HomePage(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	data, err := h.pageData(r)
	if err != nil {
		h.pageError(w, err)
		return
	}
	limit, offset, err := pagination(r)
	if err != nil {
		h.pageError(w, err)
		return
	}
	values := r.URL.Query()
	data.Search, data.CategoryID, data.AuthorID, data.Sort, data.Limit = values.Get("search"), values.Get("category"), values.Get("author"), values.Get("sort"), limit
	filter := post.PostFilter{Search: &data.Search, Limit: limit + 1, Offset: offset, Sort: post.PostSort(data.Sort)}
	for key, dst := range map[string]**uuid.UUID{"category": &filter.CategoryID, "author": &filter.AuthorID} {
		if raw := values.Get(key); raw != "" {
			id, err := uuid.Parse(raw)
			if err != nil || id == uuid.Nil {
				h.pageError(w, post.ErrInvalidArgument)
				return
			}
			*dst = &id
		}
	}
	if filter.Sort != "" && filter.Sort != post.PostSortCreatedAsc && filter.Sort != post.PostSortCreatedDesc {
		h.pageError(w, post.ErrInvalidArgument)
		return
	}
	data.Posts, err = h.postSvc.ListPosts(ctx, filter)
	if err != nil {
		h.pageError(w, err)
		return
	}
	if len(data.Posts) > limit {
		data.NextURL, data.Posts = pageURL(r, limit, offset+limit), data.Posts[:limit]
	}
	if offset > 0 {
		data.PreviousURL = pageURL(r, limit, max(0, offset-limit))
	}
	data.Categories, err = h.categorySvc.ListCategories(ctx, "")
	if err != nil {
		h.pageError(w, err)
		return
	}
	render.Render(w, "home", data, nil, h.tmpl)
}

func (h *Handler) ProfilePage(w http.ResponseWriter, r *http.Request) {
	data, err := h.pageData(r)
	if err != nil {
		h.pageError(w, err)
		return
	}
	render.Render(w, "profile", data, nil, h.tmpl)
}

func (h *Handler) PostPage(w http.ResponseWriter, r *http.Request) {
	data, err := h.pageData(r)
	if err != nil {
		h.pageError(w, err)
		return
	}
	data.Categories, err = h.categorySvc.ListCategories(r.Context(), "")
	if err != nil {
		h.pageError(w, err)
		return
	}
	render.Render(w, "post", data, nil, h.tmpl)
}

func (h *Handler) PostDetail(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	data, err := h.pageData(r)
	if err != nil {
		h.pageError(w, err)
		return
	}
	data.Post, err = h.postSvc.GetByID(r.Context(), id)
	if err != nil {
		h.pageError(w, err)
		return
	}
	author, err := h.userSvc.GetUserByID(r.Context(), data.Post.AuthorID)
	if err != nil {
		h.pageError(w, err)
		return
	}
	data.Author = author.Username
	data.Categories, err = h.categorySvc.ListCategories(r.Context(), "")
	if err != nil {
		h.pageError(w, err)
		return
	}
	for _, category := range data.Categories {
		if category.ID == data.Post.CategoryID {
			data.Category = category.Name
		}
	}
	data.Counts, err = h.postReactionSvc.CountPostReactions(r.Context(), id)
	if err != nil {
		h.pageError(w, err)
		return
	}
	if data.IsAuthenticated {
		data.CanManage = data.User.ID == data.Post.AuthorID || data.IsAdmin
		selected, err := h.postReactionSvc.GetPostReaction(r.Context(), data.User.ID, id)
		if err != nil && !isMissingReaction(err) {
			h.pageError(w, err)
			return
		}
		if selected != nil {
			data.MyReaction = selected.Type
		}
	}
	limit, offset, err := pagination(r)
	if err != nil {
		h.pageError(w, err)
		return
	}
	data.Limit = limit
	comments, err := h.commentSvc.ListComments(r.Context(), id, comment.CommentFilter{Limit: limit + 1, Offset: offset})
	if err != nil {
		h.pageError(w, err)
		return
	}
	if len(comments) > limit {
		data.NextURL, comments = pageURL(r, limit, offset+limit), comments[:limit]
	}
	if offset > 0 {
		data.PreviousURL = pageURL(r, limit, max(0, offset-limit))
	}
	for _, c := range comments {
		author, err := h.userSvc.GetUserByID(r.Context(), c.UserID)
		if err != nil {
			h.pageError(w, err)
			return
		}
		counts, err := h.commentReactionSvc.CountCommentReactions(r.Context(), c.ID)
		if err != nil {
			h.pageError(w, err)
			return
		}
		item := CommentView{Comment: c, Author: author.Username, Counts: counts}
		if data.IsAuthenticated {
			item.CanManage = data.User.ID == c.UserID || data.IsAdmin
			selected, err := h.commentReactionSvc.GetCommentReaction(r.Context(), data.User.ID, c.ID)
			if err != nil && !isMissingReaction(err) {
				h.pageError(w, err)
				return
			}
			if selected != nil {
				item.MyReaction = selected.Type
			}
		}
		data.Comments = append(data.Comments, item)
	}
	render.Render(w, "post_detail", data, nil, h.tmpl)
}

func (h *Handler) AdminCategoriesPage(w http.ResponseWriter, r *http.Request) {
	data, err := h.pageData(r)
	if err != nil {
		h.pageError(w, err)
		return
	}
	data.Categories, err = h.categorySvc.ListCategories(r.Context(), "")
	if err != nil {
		h.pageError(w, err)
		return
	}
	render.Render(w, "categories", data, nil, h.tmpl)
}

func (h *Handler) pageError(w http.ResponseWriter, err error) {
	code, message := errorResponse(err)
	render.Render(w, "error", nil, &render.ErrorData{Title: http.StatusText(code), Error: message, StatusCode: strconv.Itoa(code)}, h.tmpl)
}
