package queue

import (
	"testing"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
	"github.com/stretchr/testify/assert"
)

func TestValidateCreateRequest(t *testing.T) {
	testCases := []struct {
		name string
		req  createQueueRequest
		then func(t *testing.T, err error)
	}{
		{
			name: "given a valid request with a name and team, when validating, then it must return no error",
			req:  createQueueRequest{Name: "notifications", Team: "balances"},
			then: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name: "given a valid FIFO request with team, when validating, then it must return no error",
			req:  createQueueRequest{Name: "notifications.fifo", IsFIFO: true, Team: "balances"},
			then: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name: "given a request without a name, when validating, then it must return a missing_field error for name",
			req:  createQueueRequest{Team: "balances"},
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
			req:  createQueueRequest{Name: "notifications"},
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
