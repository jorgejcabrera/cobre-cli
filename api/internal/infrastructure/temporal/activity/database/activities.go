package databaseactivity

import (
	"context"

	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
	ucdb "github.com/jorgecabrera/cobre-cli/api/internal/usecase/database"
)

// Activities holds the use cases executed as Temporal activities.
type Activities struct {
	createUC usecase.UseCase[ucdb.CreateDatabaseInput, ucdb.CreateDatabaseOutput]
	findUC   usecase.UseCase[ucdb.FindDatabaseInput, ucdb.FindDatabaseOutput]
}

func New(
	createUC usecase.UseCase[ucdb.CreateDatabaseInput, ucdb.CreateDatabaseOutput],
	findUC usecase.UseCase[ucdb.FindDatabaseInput, ucdb.FindDatabaseOutput],
) *Activities {
	return &Activities{createUC: createUC, findUC: findUC}
}

func (a *Activities) CreateDatabase(ctx context.Context, input ucdb.CreateDatabaseInput) (ucdb.CreateDatabaseOutput, error) {
	return a.createUC.Invoke(ctx, input)
}

func (a *Activities) FindDatabase(ctx context.Context, input ucdb.FindDatabaseInput) (ucdb.FindDatabaseOutput, error) {
	return a.findUC.Invoke(ctx, input)
}
