package handler

import (
	"encoding/json"
	"net/http"

	"01.tomorrow-school.ai/git/amadiuly/forum/internal/http/dto"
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
