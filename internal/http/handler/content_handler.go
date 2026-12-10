package handler

import (
	"net/http"

	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/category"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/comment"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/post"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/http/dto"
	"github.com/google/uuid"
)

func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.actor(w, r)
	if !ok {
		return
	}
	var body dto.CreatePostRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := h.requireCategory(r, body.CategoryID); err != nil {
		writeServiceError(w, err)
		return
	}
	input := post.CreatePost{UserID: actor.ID, Title: body.Title, Content: body.Content, Category: category.Category{ID: body.CategoryID}}
	if err := h.postSvc.CreatePost(r.Context(), &input); err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Location", "/post/"+input.ID.String())
	writeJSON(w, http.StatusCreated, map[string]any{"id": input.ID})
}

func (h *Handler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body struct {
		Title      *string    `json:"title"`
		Content    *string    `json:"content"`
		CategoryID *uuid.UUID `json:"categoryID"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Title == nil && body.Content == nil && body.CategoryID == nil {
		writeServiceError(w, post.ErrInvalidArgument)
		return
	}
	if body.CategoryID != nil {
		if err := h.requireCategory(r, *body.CategoryID); err != nil {
			writeServiceError(w, err)
			return
		}
	}
	if err := h.postSvc.UpdatePost(r.Context(), actor.ID, actor.Role, id, post.UpdatePost{Title: body.Title, Content: body.Content, CategoryID: body.CategoryID}); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "post updated"})
}

func (h *Handler) DeletePost(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.postSvc.DeletePost(r.Context(), actor.ID, actor.Role, id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) CreateComment(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := h.postSvc.GetByID(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}
	var body struct {
		Content string `json:"content"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	input := comment.CreateComment{PostID: id, UserID: actor.ID, Content: body.Content}
	if err := h.commentSvc.CreateComment(r.Context(), &input); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": input.ID})
}

func (h *Handler) UpdateComment(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body struct {
		Content string `json:"content"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := h.commentSvc.UpdateComment(r.Context(), actor.ID, actor.Role, id, body.Content); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "comment updated"})
}

func (h *Handler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.commentSvc.DeleteComment(r.Context(), actor.ID, actor.Role, id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
