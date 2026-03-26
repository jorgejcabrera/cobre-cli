package queueworkflow

import (
	"fmt"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	queueactivity "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/activity/queue"
	ucqueue "github.com/jorgecabrera/cobre-cli/api/internal/usecase/queue"
)

func CreateQueue(ctx workflow.Context, input ucqueue.CreateQueueInput) (ucqueue.CreateQueueOutput, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3},
	})

	var out ucqueue.CreateQueueOutput
	if err := workflow.ExecuteActivity(ctx, (*queueactivity.Activities).CreateQueue, input).Get(ctx, &out); err != nil {
		return ucqueue.CreateQueueOutput{}, err
	}

	var findOut ucqueue.FindQueueOutput
	findInput := ucqueue.FindQueueInput{Name: input.Name, Team: input.Team}
	if err := workflow.ExecuteActivity(ctx, (*queueactivity.Activities).FindQueue, findInput).Get(ctx, &findOut); err != nil {
		return ucqueue.CreateQueueOutput{}, err
	}

	if !findOut.Exists {
		return ucqueue.CreateQueueOutput{}, temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("queue %q was not found after creation", input.Name),
			"NotFoundAfterCreate",
			nil,
		)
	}

	return out, nil
}
