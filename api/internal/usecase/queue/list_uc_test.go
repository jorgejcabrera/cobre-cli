package queue_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/queue"
	mockdomain "github.com/jorgecabrera/cobre-cli/api/mocks/domain/queue"
	ucqueue "github.com/jorgecabrera/cobre-cli/api/internal/usecase/queue"
)

func TestListQueuesUC_Invoke(t *testing.T) {
	testCases := []struct {
		name  string
		given func(t *testing.T, repo *mockdomain.MockRepository)
		then  func(t *testing.T, out ucqueue.ListQueuesOutput, err error)
	}{
		{
			name: "given existing queues, when listing queues, then it must return items with name and team",
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("List", mock.Anything).Return([]domain.Queue{
					{Name: "notifications", Team: "balances"},
					{Name: "orders", Team: "payments"},
				}, nil)
			},
			then: func(t *testing.T, out ucqueue.ListQueuesOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, []ucqueue.QueueItem{
					{Name: "notifications", Team: "balances"},
					{Name: "orders", Team: "payments"},
				}, out.Items)
			},
		},
		{
			name: "given the repository returns nil, when listing queues, then it must return an empty list",
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("List", mock.Anything).Return(nil, nil)
			},
			then: func(t *testing.T, out ucqueue.ListQueuesOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, []ucqueue.QueueItem{}, out.Items)
			},
		},
		{
			name: "given the repository fails, when listing queues, then it must return an error",
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("List", mock.Anything).Return(nil, errors.New("aws connection failed"))
			},
			then: func(t *testing.T, out ucqueue.ListQueuesOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Items)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			repo := mockdomain.NewMockRepository(t)
			uc := ucqueue.NewListQueuesUC(repo)

			// given
			tc.given(t, repo)

			// when
			out, err := uc.Invoke(context.Background(), ucqueue.ListQueuesInput{})

			// then
			tc.then(t, out, err)
			repo.AssertExpectations(t)
		})
	}
}
