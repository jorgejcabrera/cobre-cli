package queue_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	mockdomain "github.com/jorgecabrera/cobre-cli/api/mocks/domain/queue"
	ucqueue "github.com/jorgecabrera/cobre-cli/api/internal/usecase/queue"
)

func TestDeleteQueueUC_Invoke(t *testing.T) {
	testCases := []struct {
		name  string
		input ucqueue.DeleteQueueInput
		given func(t *testing.T, repo *mockdomain.MockRepository)
		then  func(t *testing.T, err error)
	}{
		{
			name:  "given an existing queue, when deleting it, then it must be deleted successfully",
			input: ucqueue.DeleteQueueInput{Name: "notifications"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Delete", mock.Anything, "notifications").Return(nil)
			},
			then: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:  "given the repository fails, when deleting a queue, then it must return an error",
			input: ucqueue.DeleteQueueInput{Name: "notifications"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Delete", mock.Anything, "notifications").Return(errors.New("aws connection failed"))
			},
			then: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			repo := mockdomain.NewMockRepository(t)
			uc := ucqueue.NewDeleteQueueUC(repo)

			// given
			tc.given(t, repo)

			// when
			_, err := uc.Invoke(context.Background(), tc.input)

			// then
			tc.then(t, err)
			repo.AssertExpectations(t)
		})
	}
}
