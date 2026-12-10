package handler

import (
	"net/http"

	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/reaction"
)

// Type 0 explicitly removes a reaction; repeating 1 or -1 also toggles it off.
func (h *Handler) PostReaction(w http.ResponseWriter, r *http.Request) {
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
		Type *reaction.ReactionType `json:"type"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Type == nil {
		writeServiceError(w, reaction.ErrInvalidArgument)
		return
	}
	var err error
	if *body.Type == 0 {
		err = h.postReactionSvc.DeletePostReaction(r.Context(), actor.ID, id)
		if isMissingReaction(err) {
			err = nil
		}
	} else {
		err = h.postReactionSvc.SetPostReaction(r.Context(), *body.Type, actor.ID, id)
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}
	counts, err := h.postReactionSvc.CountPostReactions(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	selected, err := h.postReactionSvc.GetPostReaction(r.Context(), actor.ID, id)
	if err != nil && !isMissingReaction(err) {
		writeServiceError(w, err)
		return
	}
	current := reaction.ReactionType(0)
	if selected != nil {
		current = selected.Type
	}
	writeJSON(w, http.StatusOK, map[string]any{"likes": counts.Likes, "dislikes": counts.Dislikes, "type": current})
}

func (h *Handler) CommentReaction(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := h.commentSvc.GetById(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}
	var body struct {
		Type *reaction.ReactionType `json:"type"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Type == nil {
		writeServiceError(w, reaction.ErrInvalidArgument)
		return
	}
	var err error
	if *body.Type == 0 {
		err = h.commentReactionSvc.DeleteCommentReaction(r.Context(), actor.ID, id)
		if isMissingReaction(err) {
			err = nil
		}
	} else {
		err = h.commentReactionSvc.SetCommentReaction(r.Context(), *body.Type, actor.ID, id)
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}
	counts, err := h.commentReactionSvc.CountCommentReactions(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	selected, err := h.commentReactionSvc.GetCommentReaction(r.Context(), actor.ID, id)
	if err != nil && !isMissingReaction(err) {
		writeServiceError(w, err)
		return
	}
	current := reaction.ReactionType(0)
	if selected != nil {
		current = selected.Type
	}
	writeJSON(w, http.StatusOK, map[string]any{"likes": counts.Likes, "dislikes": counts.Dislikes, "type": current})
}
