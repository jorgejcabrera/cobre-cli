package queueactivity_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	queueactivity "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/activity/queue"
	mockqueue "github.com/jorgecabrera/cobre-cli/api/mocks/usecase/queue"
	ucqueue "github.com/jorgecabrera/cobre-cli/api/internal/usecase/queue"
)

func TestActivities_CreateQueue(t *testing.T) {
	testCases := []struct {
		name  string
		input ucqueue.CreateQueueInput
		given func(t *testing.T, uc *mockqueue.MockCreateQueueUC)
		then  func(t *testing.T, out ucqueue.CreateQueueOutput, err error)
	}{
		{
			name:  "given a valid input, when creating, then it must delegate to the use case and return the output",
			input: ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"},
			given: func(t *testing.T, uc *mockqueue.MockCreateQueueUC) {
				uc.On("Invoke", mock.Anything, ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"}).
					Return(ucqueue.CreateQueueOutput{Name: "notifications"}, nil)
			},
			then: func(t *testing.T, out ucqueue.CreateQueueOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "notifications", out.Name)
			},
		},
		{
			name:  "given the use case fails, when creating, then it must propagate the error",
			input: ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"},
			given: func(t *testing.T, uc *mockqueue.MockCreateQueueUC) {
				uc.On("Invoke", mock.Anything, ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"}).
					Return(ucqueue.CreateQueueOutput{}, errors.New("provision failed"))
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

			createUC := mockqueue.NewMockCreateQueueUC(t)
			findUC := mockqueue.NewMockFindQueueUC(t)
			activities := queueactivity.New(createUC, findUC)

			tc.given(t, createUC)

			out, err := activities.CreateQueue(context.Background(), tc.input)

			tc.then(t, out, err)
		})
	}
}

func TestActivities_FindQueue(t *testing.T) {
	testCases := []struct {
		name  string
		input ucqueue.FindQueueInput
		given func(t *testing.T, uc *mockqueue.MockFindQueueUC)
		then  func(t *testing.T, out ucqueue.FindQueueOutput, err error)
	}{
		{
			name:  "given an existing resource, when finding, then it must return exists=true",
			input: ucqueue.FindQueueInput{Name: "notifications", Team: "balances"},
			given: func(t *testing.T, uc *mockqueue.MockFindQueueUC) {
				uc.On("Invoke", mock.Anything, ucqueue.FindQueueInput{Name: "notifications", Team: "balances"}).
					Return(ucqueue.FindQueueOutput{Exists: true}, nil)
			},
			then: func(t *testing.T, out ucqueue.FindQueueOutput, err error) {
				assert.NoError(t, err)
				assert.True(t, out.Exists)
			},
		},
		{
			name:  "given the use case fails, when finding, then it must propagate the error",
			input: ucqueue.FindQueueInput{Name: "notifications", Team: "balances"},
			given: func(t *testing.T, uc *mockqueue.MockFindQueueUC) {
				uc.On("Invoke", mock.Anything, ucqueue.FindQueueInput{Name: "notifications", Team: "balances"}).
					Return(ucqueue.FindQueueOutput{}, errors.New("aws error"))
			},
			then: func(t *testing.T, out ucqueue.FindQueueOutput, err error) {
				assert.Error(t, err)
				assert.False(t, out.Exists)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			createUC := mockqueue.NewMockCreateQueueUC(t)
			findUC := mockqueue.NewMockFindQueueUC(t)
			activities := queueactivity.New(createUC, findUC)

			tc.given(t, findUC)

			out, err := activities.FindQueue(context.Background(), tc.input)

			tc.then(t, out, err)
		})
	}
}
