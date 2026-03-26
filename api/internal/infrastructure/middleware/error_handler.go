package middleware

import (
	"encoding/json"
	"errors"
	"net/http"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
)

// Catch wraps an http.HandlerFunc and handles any error stored via middleware.Error.
// If the handler stores an AppError, the code is mapped to the corresponding HTTP status.
// Any other error falls back to a 500 internal server error.
func Catch(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		holder, r := injectErrHolder(r)
		h(w, r)
		if holder.err == nil {
			return
		}

		var appErr apperrors.AppError
		if errors.As(holder.err, &appErr) {
			writeError(w, httpStatusFromCode(appErr.Code), appErr)
			return
		}

		writeError(w, http.StatusInternalServerError, apperrors.ErrInternal())
	}
}

func httpStatusFromCode(code apperrors.ErrorCode) int {
	switch code {
	case apperrors.CodeInvalidJSON, apperrors.CodeMissingField:
		return http.StatusBadRequest
	case apperrors.CodeAlreadyExists:
		return http.StatusConflict
	case apperrors.CodeUseCaseExecution:
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

type errorResponse struct {
	Code    apperrors.ErrorCode `json:"code"`
	Message string              `json:"message"`
}

func writeError(w http.ResponseWriter, status int, err apperrors.AppError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errorResponse{Code: err.Code, Message: err.Message})
}
