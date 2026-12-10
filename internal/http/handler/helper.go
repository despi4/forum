package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"

	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/category"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/comment"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/post"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/reaction"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/user"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/http/dto"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/http/middleware"
	"github.com/google/uuid"
)

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_ = json.NewEncoder(w).Encode(data)
}

func writeJSONError(w http.ResponseWriter, errorCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(errorCode)

	errRes := dto.ErrResponse{
		Error:     message,
		ErrorCode: errorCode,
	}

	_ = json.NewEncoder(w).Encode(errRes)
}

// decodeJSON accepts exactly one JSON object and bounds request memory usage.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeJSONError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	// Reject null and non-object bodies before decoding request fields.
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil || len(raw) == 0 || raw[0] != '{' {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	strict := json.NewDecoder(bytes.NewReader(raw))
	strict.DisallowUnknownFields()
	if err := strict.Decode(dst); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON fields")
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeJSONError(w, http.StatusBadRequest, "expected one JSON object")
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil || id == uuid.Nil {
		writeJSONError(w, http.StatusBadRequest, "invalid ID")
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) actor(w http.ResponseWriter, r *http.Request) (*user.User, bool) {
	id, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok || id == uuid.Nil {
		writeJSONError(w, http.StatusUnauthorized, "Unauthorized")
		return nil, false
	}
	current, err := h.userSvc.GetMe(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return nil, false
	}
	return current, true
}

func isMissingReaction(err error) bool { return errors.Is(err, reaction.ErrReactionNotFound) }

func errorResponse(err error) (int, string) {
	switch {
	case errors.Is(err, post.ErrInvalidArgument), errors.Is(err, comment.ErrInvalidArgument), errors.Is(err, category.ErrInvalidArgument), errors.Is(err, reaction.ErrInvalidArgument), errors.Is(err, user.ErrInvalidArgument), errors.Is(err, user.ErrInvalidCredentials):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, user.ErrUnauthorized):
		return http.StatusUnauthorized, "Unauthorized"
	case errors.Is(err, post.ErrForbidden), errors.Is(err, comment.ErrForbidden), errors.Is(err, user.ErrForbidden), errors.Is(err, reaction.ErrForbidden):
		return http.StatusForbidden, "Forbidden"
	case errors.Is(err, post.ErrPostNotFound), errors.Is(err, comment.ErrCommentNotFound), errors.Is(err, category.ErrCategoryNotFound), errors.Is(err, user.ErrUserNotFound), isMissingReaction(err):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, user.ErrUserAlreadyExists), errors.Is(err, category.ErrCategoryExists), errors.Is(err, reaction.ErrReactionAlreadyExists):
		return http.StatusConflict, err.Error()
	default:
		log.Printf("request failed: %v", err)
		return http.StatusInternalServerError, "Internal Server Error"
	}
}

func writeServiceError(w http.ResponseWriter, err error) {
	code, message := errorResponse(err)
	writeJSONError(w, code, message)
}

func (h *Handler) requireCategory(r *http.Request, id uuid.UUID) error {
	if id == uuid.Nil {
		return category.ErrInvalidArgument
	}
	categories, err := h.categorySvc.ListCategories(r.Context(), "")
	if err != nil {
		return err
	}
	for _, c := range categories {
		if c.ID == id {
			return nil
		}
	}
	return category.ErrCategoryNotFound
}
