package databaseworkflow

import (
	"fmt"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	databaseactivity "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/activity/database"
	ucdb "github.com/jorgecabrera/cobre-cli/api/internal/usecase/database"
)

func CreateDatabase(ctx workflow.Context, input ucdb.CreateDatabaseInput) (ucdb.CreateDatabaseOutput, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3},
	})

	var out ucdb.CreateDatabaseOutput
	if err := workflow.ExecuteActivity(ctx, (*databaseactivity.Activities).CreateDatabase, input).Get(ctx, &out); err != nil {
		return ucdb.CreateDatabaseOutput{}, err
	}

	var findOut ucdb.FindDatabaseOutput
	findInput := ucdb.FindDatabaseInput{Name: input.Name, Team: input.Team}
	if err := workflow.ExecuteActivity(ctx, (*databaseactivity.Activities).FindDatabase, findInput).Get(ctx, &findOut); err != nil {
		return ucdb.CreateDatabaseOutput{}, err
	}

	if !findOut.Exists {
		return ucdb.CreateDatabaseOutput{}, temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("database %q was not found after creation", input.Name),
			"NotFoundAfterCreate",
			nil,
		)
	}

	return out, nil
}
