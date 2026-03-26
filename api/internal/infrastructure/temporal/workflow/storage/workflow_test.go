package storageworkflow_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	storageactivity "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/activity/storage"
	storageworkflow "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/workflow/storage"
	ucstorage "github.com/jorgecabrera/cobre-cli/api/internal/usecase/storage"
)

func TestCreateBucket(t *testing.T) {
	testCases := []struct {
		name  string
		input ucstorage.CreateBucketInput
		given func(t *testing.T, env *testsuite.TestWorkflowEnvironment)
		then  func(t *testing.T, out ucstorage.CreateBucketOutput, err error)
	}{
		{
			name:  "given create succeeds and resource is found, when workflow executes, then it must return the created bucket name",
			input: ucstorage.CreateBucketInput{Name: "assets", Team: "media"},
			given: func(t *testing.T, env *testsuite.TestWorkflowEnvironment) {
				acts := storageactivity.New(nil, nil)
				env.OnActivity(acts.CreateBucket, mock.Anything, ucstorage.CreateBucketInput{Name: "assets", Team: "media"}).
					Return(ucstorage.CreateBucketOutput{Name: "assets"}, nil)
				env.OnActivity(acts.FindBucket, mock.Anything, ucstorage.FindBucketInput{Name: "assets", Team: "media"}).
					Return(ucstorage.FindBucketOutput{Exists: true}, nil)
			},
			then: func(t *testing.T, out ucstorage.CreateBucketOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "assets", out.Name)
			},
		},
		{
			name:  "given the create activity fails, when workflow executes, then it must propagate the error",
			input: ucstorage.CreateBucketInput{Name: "assets", Team: "media"},
			given: func(t *testing.T, env *testsuite.TestWorkflowEnvironment) {
				acts := storageactivity.New(nil, nil)
				env.OnActivity(acts.CreateBucket, mock.Anything, ucstorage.CreateBucketInput{Name: "assets", Team: "media"}).
					Return(ucstorage.CreateBucketOutput{}, errors.New("provision failed"))
			},
			then: func(t *testing.T, out ucstorage.CreateBucketOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Name)
			},
		},
		{
			name:  "given the find activity fails, when workflow executes, then it must propagate the error",
			input: ucstorage.CreateBucketInput{Name: "assets", Team: "media"},
			given: func(t *testing.T, env *testsuite.TestWorkflowEnvironment) {
				acts := storageactivity.New(nil, nil)
				env.OnActivity(acts.CreateBucket, mock.Anything, ucstorage.CreateBucketInput{Name: "assets", Team: "media"}).
					Return(ucstorage.CreateBucketOutput{Name: "assets"}, nil)
				env.OnActivity(acts.FindBucket, mock.Anything, ucstorage.FindBucketInput{Name: "assets", Team: "media"}).
					Return(ucstorage.FindBucketOutput{}, errors.New("aws error"))
			},
			then: func(t *testing.T, out ucstorage.CreateBucketOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Name)
			},
		},
		{
			name:  "given the resource is not found after creation, when workflow executes, then it must return a non-retryable error",
			input: ucstorage.CreateBucketInput{Name: "assets", Team: "media"},
			given: func(t *testing.T, env *testsuite.TestWorkflowEnvironment) {
				acts := storageactivity.New(nil, nil)
				env.OnActivity(acts.CreateBucket, mock.Anything, ucstorage.CreateBucketInput{Name: "assets", Team: "media"}).
					Return(ucstorage.CreateBucketOutput{Name: "assets"}, nil)
				env.OnActivity(acts.FindBucket, mock.Anything, ucstorage.FindBucketInput{Name: "assets", Team: "media"}).
					Return(ucstorage.FindBucketOutput{Exists: false}, nil)
			},
			then: func(t *testing.T, out ucstorage.CreateBucketOutput, err error) {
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
			env.ExecuteWorkflow(storageworkflow.CreateBucket, tc.input)

			// then
			assert.True(t, env.IsWorkflowCompleted())
			var out ucstorage.CreateBucketOutput
			err := env.GetWorkflowResult(&out)
			tc.then(t, out, err)
			env.AssertExpectations(t)
		})
	}
}
