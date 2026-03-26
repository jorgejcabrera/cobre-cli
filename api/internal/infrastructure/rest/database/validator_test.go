package database

import (
	"testing"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
	"github.com/stretchr/testify/assert"
)

func TestValidateCreateRequest(t *testing.T) {
	testCases := []struct {
		name string
		req  createDatabaseRequest
		then func(t *testing.T, err error)
	}{
		{
			name: "given a valid request with name, partition_key and team, when validating, then it must return no error",
			req:  createDatabaseRequest{Name: "users", PartitionKey: "id", Team: "balances"},
			then: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name: "given a request without a name, when validating, then it must return a missing_field error for name",
			req:  createDatabaseRequest{PartitionKey: "id", Team: "balances"},
			then: func(t *testing.T, err error) {
				assert.Error(t, err)
				var appErr apperrors.AppError
				assert.ErrorAs(t, err, &appErr)
				assert.Equal(t, apperrors.CodeMissingField, appErr.Code)
				assert.Contains(t, appErr.Message, "name")
			},
		},
		{
			name: "given a request without a partition_key, when validating, then it must return a missing_field error for partition_key",
			req:  createDatabaseRequest{Name: "users", Team: "balances"},
			then: func(t *testing.T, err error) {
				assert.Error(t, err)
				var appErr apperrors.AppError
				assert.ErrorAs(t, err, &appErr)
				assert.Equal(t, apperrors.CodeMissingField, appErr.Code)
				assert.Contains(t, appErr.Message, "partition_key")
			},
		},
		{
			name: "given a request without a team, when validating, then it must return a missing_field error for team",
			req:  createDatabaseRequest{Name: "users", PartitionKey: "id"},
			then: func(t *testing.T, err error) {
				assert.Error(t, err)
				var appErr apperrors.AppError
				assert.ErrorAs(t, err, &appErr)
				assert.Equal(t, apperrors.CodeMissingField, appErr.Code)
				assert.Contains(t, appErr.Message, "team")
			},
		},
		{
			name: "given a request with no fields, when validating, then it must return a missing_field error for name first",
			req:  createDatabaseRequest{},
			then: func(t *testing.T, err error) {
				assert.Error(t, err)
				var appErr apperrors.AppError
				assert.ErrorAs(t, err, &appErr)
				assert.Equal(t, apperrors.CodeMissingField, appErr.Code)
				assert.Contains(t, appErr.Message, "name")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := validateCreateRequest(tc.req)

			tc.then(t, err)
		})
	}
}
