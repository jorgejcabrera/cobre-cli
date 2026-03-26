package storage

import (
	"testing"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
	"github.com/stretchr/testify/assert"
)

func TestValidateCreateRequest(t *testing.T) {
	testCases := []struct {
		name string
		req  createBucketRequest
		then func(t *testing.T, err error)
	}{
		{
			name: "given a valid request with a name and team, when validating, then it must return no error",
			req:  createBucketRequest{Name: "media-assets", Team: "platform"},
			then: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name: "given a request without a name, when validating, then it must return a missing_field error for name",
			req:  createBucketRequest{Team: "platform"},
			then: func(t *testing.T, err error) {
				assert.Error(t, err)
				var appErr apperrors.AppError
				assert.ErrorAs(t, err, &appErr)
				assert.Equal(t, apperrors.CodeMissingField, appErr.Code)
				assert.Contains(t, appErr.Message, "name")
			},
		},
		{
			name: "given a request without a team, when validating, then it must return a missing_field error for team",
			req:  createBucketRequest{Name: "media-assets"},
			then: func(t *testing.T, err error) {
				assert.Error(t, err)
				var appErr apperrors.AppError
				assert.ErrorAs(t, err, &appErr)
				assert.Equal(t, apperrors.CodeMissingField, appErr.Code)
				assert.Contains(t, appErr.Message, "team")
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
