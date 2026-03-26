package storageworkflow

import (
	"fmt"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	storageactivity "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/activity/storage"
	ucstorage "github.com/jorgecabrera/cobre-cli/api/internal/usecase/storage"
)

func CreateBucket(ctx workflow.Context, input ucstorage.CreateBucketInput) (ucstorage.CreateBucketOutput, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3},
	})

	var out ucstorage.CreateBucketOutput
	if err := workflow.ExecuteActivity(ctx, (*storageactivity.Activities).CreateBucket, input).Get(ctx, &out); err != nil {
		return ucstorage.CreateBucketOutput{}, err
	}

	var findOut ucstorage.FindBucketOutput
	findInput := ucstorage.FindBucketInput{Name: input.Name, Team: input.Team}
	if err := workflow.ExecuteActivity(ctx, (*storageactivity.Activities).FindBucket, findInput).Get(ctx, &findOut); err != nil {
		return ucstorage.CreateBucketOutput{}, err
	}

	if !findOut.Exists {
		return ucstorage.CreateBucketOutput{}, temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("bucket %q was not found after creation", input.Name),
			"NotFoundAfterCreate",
			nil,
		)
	}

	return out, nil
}
