package handler

import (
	"net/http"

	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/user"
)

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.actor(w, r)
	if !ok {
		return
	}
	var body struct {
		Username   *string          `json:"username"`
		Email      *string          `json:"email"`
		Visibility *user.Visibility `json:"visibility"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := h.userSvc.UpdateMe(r.Context(), actor.ID, user.UserUpdate{Username: body.Username, Email: body.Email, Visibility: body.Visibility}); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "profile updated"})
}

func (h *Handler) DeleteProfile(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.actor(w, r)
	if !ok {
		return
	}
	if err := h.userSvc.DeleteUser(r.Context(), actor.ID, actor.ID); err != nil {
		writeServiceError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "session_id", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}
