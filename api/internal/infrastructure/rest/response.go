package rest

import (
	"encoding/json"
	"net/http"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

type errorResponse struct {
	Code    apperrors.ErrorCode `json:"code"`
	Message string              `json:"message"`
}

// writeError is kept for the rest package internal use.
func writeError(w http.ResponseWriter, status int, err apperrors.AppError) {
	WriteJSON(w, status, errorResponse{Code: err.Code, Message: err.Message})
}
