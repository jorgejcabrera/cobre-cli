package database

import apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"

func validateCreateRequest(req createDatabaseRequest) error {
	if req.Name == "" {
		return apperrors.ErrMissingField("name")
	}
	if req.PartitionKey == "" {
		return apperrors.ErrMissingField("partition_key")
	}
	if req.Team == "" {
		return apperrors.ErrMissingField("team")
	}
	return nil
}
