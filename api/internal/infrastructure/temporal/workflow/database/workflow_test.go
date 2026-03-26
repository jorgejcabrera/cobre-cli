package databaseworkflow_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	databaseactivity "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/activity/database"
	databaseworkflow "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/workflow/database"
	ucdb "github.com/jorgecabrera/cobre-cli/api/internal/usecase/database"
)

func TestCreateDatabase(t *testing.T) {
	testCases := []struct {
		name  string
		input ucdb.CreateDatabaseInput
		given func(t *testing.T, env *testsuite.TestWorkflowEnvironment)
		then  func(t *testing.T, out ucdb.CreateDatabaseOutput, err error)
	}{
		{
			name:  "given create succeeds and resource is found, when workflow executes, then it must return the created database name",
			input: ucdb.CreateDatabaseInput{Name: "users", PartitionKey: "id", Team: "balances"},
			given: func(t *testing.T, env *testsuite.TestWorkflowEnvironment) {
				acts := databaseactivity.New(nil, nil)
				env.OnActivity(acts.CreateDatabase, mock.Anything, ucdb.CreateDatabaseInput{Name: "users", PartitionKey: "id", Team: "balances"}).
					Return(ucdb.CreateDatabaseOutput{Name: "users"}, nil)
				env.OnActivity(acts.FindDatabase, mock.Anything, ucdb.FindDatabaseInput{Name: "users", Team: "balances"}).
					Return(ucdb.FindDatabaseOutput{Exists: true}, nil)
			},
			then: func(t *testing.T, out ucdb.CreateDatabaseOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "users", out.Name)
			},
		},
		{
			name:  "given the create activity fails, when workflow executes, then it must propagate the error",
			input: ucdb.CreateDatabaseInput{Name: "users", PartitionKey: "id", Team: "balances"},
			given: func(t *testing.T, env *testsuite.TestWorkflowEnvironment) {
				acts := databaseactivity.New(nil, nil)
				env.OnActivity(acts.CreateDatabase, mock.Anything, ucdb.CreateDatabaseInput{Name: "users", PartitionKey: "id", Team: "balances"}).
					Return(ucdb.CreateDatabaseOutput{}, errors.New("provision failed"))
			},
			then: func(t *testing.T, out ucdb.CreateDatabaseOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Name)
			},
		},
		{
			name:  "given the find activity fails, when workflow executes, then it must propagate the error",
			input: ucdb.CreateDatabaseInput{Name: "users", PartitionKey: "id", Team: "balances"},
			given: func(t *testing.T, env *testsuite.TestWorkflowEnvironment) {
				acts := databaseactivity.New(nil, nil)
				env.OnActivity(acts.CreateDatabase, mock.Anything, ucdb.CreateDatabaseInput{Name: "users", PartitionKey: "id", Team: "balances"}).
					Return(ucdb.CreateDatabaseOutput{Name: "users"}, nil)
				env.OnActivity(acts.FindDatabase, mock.Anything, ucdb.FindDatabaseInput{Name: "users", Team: "balances"}).
					Return(ucdb.FindDatabaseOutput{}, errors.New("aws error"))
			},
			then: func(t *testing.T, out ucdb.CreateDatabaseOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Name)
			},
		},
		{
			name:  "given the resource is not found after creation, when workflow executes, then it must return a non-retryable error",
			input: ucdb.CreateDatabaseInput{Name: "users", PartitionKey: "id", Team: "balances"},
			given: func(t *testing.T, env *testsuite.TestWorkflowEnvironment) {
				acts := databaseactivity.New(nil, nil)
				env.OnActivity(acts.CreateDatabase, mock.Anything, ucdb.CreateDatabaseInput{Name: "users", PartitionKey: "id", Team: "balances"}).
					Return(ucdb.CreateDatabaseOutput{Name: "users"}, nil)
				env.OnActivity(acts.FindDatabase, mock.Anything, ucdb.FindDatabaseInput{Name: "users", Team: "balances"}).
					Return(ucdb.FindDatabaseOutput{Exists: false}, nil)
			},
			then: func(t *testing.T, out ucdb.CreateDatabaseOutput, err error) {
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
			env.ExecuteWorkflow(databaseworkflow.CreateDatabase, tc.input)

			// then
			assert.True(t, env.IsWorkflowCompleted())
			var out ucdb.CreateDatabaseOutput
			err := env.GetWorkflowResult(&out)
			tc.then(t, out, err)
			env.AssertExpectations(t)
		})
	}
}
