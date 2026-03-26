package queue_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/queue"
	mockdomain "github.com/jorgecabrera/cobre-cli/api/mocks/domain/queue"
	ucqueue "github.com/jorgecabrera/cobre-cli/api/internal/usecase/queue"
)

func TestCreateQueueUC_Invoke(t *testing.T) {
	testCases := []struct {
		name  string
		input ucqueue.CreateQueueInput
		given func(t *testing.T, repo *mockdomain.MockRepository)
		then  func(t *testing.T, out ucqueue.CreateQueueOutput, err error)
	}{
		{
			name:  "given a valid input, when creating a queue, then it must return the created queue name",
			input: ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "notifications", "balances").Return(false, nil)
				repo.On("Create", mock.Anything, domain.Queue{Name: "notifications", Team: "balances"}).Return(nil)
			},
			then: func(t *testing.T, out ucqueue.CreateQueueOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "notifications", out.Name)
			},
		},
		{
			name:  "given a FIFO queue input, when creating a queue, then it must pass IsFIFO to the repository",
			input: ucqueue.CreateQueueInput{Name: "notifications.fifo", IsFIFO: true, Team: "balances"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "notifications.fifo", "balances").Return(false, nil)
				repo.On("Create", mock.Anything, domain.Queue{Name: "notifications.fifo", IsFIFO: true, Team: "balances"}).Return(nil)
			},
			then: func(t *testing.T, out ucqueue.CreateQueueOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "notifications.fifo", out.Name)
			},
		},
		{
			name:  "given a queue with a DLQ, when creating a queue, then it must pass DLQName to the repository",
			input: ucqueue.CreateQueueInput{Name: "notifications", DLQName: "notifications-dlq", Team: "balances"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "notifications", "balances").Return(false, nil)
				repo.On("Create", mock.Anything, domain.Queue{Name: "notifications", DLQName: "notifications-dlq", Team: "balances"}).Return(nil)
			},
			then: func(t *testing.T, out ucqueue.CreateQueueOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "notifications", out.Name)
			},
		},
		{
			name:  "given the repository fails on create, when creating a queue, then it must return an error",
			input: ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "notifications", "balances").Return(false, nil)
				repo.On("Create", mock.Anything, domain.Queue{Name: "notifications", Team: "balances"}).Return(errors.New("aws connection failed"))
			},
			then: func(t *testing.T, out ucqueue.CreateQueueOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Name)
			},
		},
		{
			name:  "given a queue that already exists for the same team, when creating, then it must return an already_exists error",
			input: ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "notifications", "balances").Return(true, nil)
			},
			then: func(t *testing.T, out ucqueue.CreateQueueOutput, err error) {
				assert.Error(t, err)
				var appErr apperrors.AppError
				assert.ErrorAs(t, err, &appErr)
				assert.Equal(t, apperrors.CodeAlreadyExists, appErr.Code)
				assert.Empty(t, out.Name)
			},
		},
		{
			name:  "given the repository fails on existence check, when creating, then it must return an error",
			input: ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "notifications", "balances").Return(false, errors.New("aws connection failed"))
			},
			then: func(t *testing.T, out ucqueue.CreateQueueOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Name)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			repo := mockdomain.NewMockRepository(t)
			uc := ucqueue.NewCreateQueueUC(repo)

			// given
			tc.given(t, repo)

			// when
			out, err := uc.Invoke(context.Background(), tc.input)

			// then
			tc.then(t, out, err)
			repo.AssertExpectations(t)
		})
	}
}
