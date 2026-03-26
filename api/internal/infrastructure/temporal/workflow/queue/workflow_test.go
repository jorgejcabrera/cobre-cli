package queueworkflow_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	queueactivity "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/activity/queue"
	queueworkflow "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/workflow/queue"
	ucqueue "github.com/jorgecabrera/cobre-cli/api/internal/usecase/queue"
)

func TestCreateQueue(t *testing.T) {
	testCases := []struct {
		name  string
		input ucqueue.CreateQueueInput
		given func(t *testing.T, env *testsuite.TestWorkflowEnvironment)
		then  func(t *testing.T, out ucqueue.CreateQueueOutput, err error)
	}{
		{
			name:  "given create succeeds and resource is found, when workflow executes, then it must return the created queue name",
			input: ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"},
			given: func(t *testing.T, env *testsuite.TestWorkflowEnvironment) {
				acts := queueactivity.New(nil, nil)
				env.OnActivity(acts.CreateQueue, mock.Anything, ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"}).
					Return(ucqueue.CreateQueueOutput{Name: "notifications"}, nil)
				env.OnActivity(acts.FindQueue, mock.Anything, ucqueue.FindQueueInput{Name: "notifications", Team: "balances"}).
					Return(ucqueue.FindQueueOutput{Exists: true}, nil)
			},
			then: func(t *testing.T, out ucqueue.CreateQueueOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "notifications", out.Name)
			},
		},
		{
			name:  "given the create activity fails, when workflow executes, then it must propagate the error",
			input: ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"},
			given: func(t *testing.T, env *testsuite.TestWorkflowEnvironment) {
				acts := queueactivity.New(nil, nil)
				env.OnActivity(acts.CreateQueue, mock.Anything, ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"}).
					Return(ucqueue.CreateQueueOutput{}, errors.New("provision failed"))
			},
			then: func(t *testing.T, out ucqueue.CreateQueueOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Name)
			},
		},
		{
			name:  "given the find activity fails, when workflow executes, then it must propagate the error",
			input: ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"},
			given: func(t *testing.T, env *testsuite.TestWorkflowEnvironment) {
				acts := queueactivity.New(nil, nil)
				env.OnActivity(acts.CreateQueue, mock.Anything, ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"}).
					Return(ucqueue.CreateQueueOutput{Name: "notifications"}, nil)
				env.OnActivity(acts.FindQueue, mock.Anything, ucqueue.FindQueueInput{Name: "notifications", Team: "balances"}).
					Return(ucqueue.FindQueueOutput{}, errors.New("aws error"))
			},
			then: func(t *testing.T, out ucqueue.CreateQueueOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Name)
			},
		},
		{
			name:  "given the resource is not found after creation, when workflow executes, then it must return a non-retryable error",
			input: ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"},
			given: func(t *testing.T, env *testsuite.TestWorkflowEnvironment) {
				acts := queueactivity.New(nil, nil)
				env.OnActivity(acts.CreateQueue, mock.Anything, ucqueue.CreateQueueInput{Name: "notifications", Team: "balances"}).
					Return(ucqueue.CreateQueueOutput{Name: "notifications"}, nil)
				env.OnActivity(acts.FindQueue, mock.Anything, ucqueue.FindQueueInput{Name: "notifications", Team: "balances"}).
					Return(ucqueue.FindQueueOutput{Exists: false}, nil)
			},
			then: func(t *testing.T, out ucqueue.CreateQueueOutput, err error) {
				assert.Error(t, err)
				var appErr *temporal.ApplicationError
				assert.ErrorAs(t, err, &appErr)
				assert.Equal(t, "NotFoundAfterCreate", appErr.Type())
				assert.Empty(t, out.Name)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			testSuite := &testsuite.WorkflowTestSuite{}
			env := testSuite.NewTestWorkflowEnvironment()

			// given
			tc.given(t, env)

			// when
			env.ExecuteWorkflow(queueworkflow.CreateQueue, tc.input)

			// then
			assert.True(t, env.IsWorkflowCompleted())
			var out ucqueue.CreateQueueOutput
			err := env.GetWorkflowResult(&out)
			tc.then(t, out, err)
			env.AssertExpectations(t)
		})
	}
}
