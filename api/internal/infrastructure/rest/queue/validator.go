package queue

import apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"

func validateCreateRequest(req createQueueRequest) error {
	if req.Name == "" {
		return apperrors.ErrMissingField("name")
	}
	if req.Team == "" {
		return apperrors.ErrMissingField("team")
	}
	return nil
}
