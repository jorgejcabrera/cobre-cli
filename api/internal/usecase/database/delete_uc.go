package database

import (
	"context"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/database"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
)

type DeleteDatabaseInput struct {
	Name string
}

type DeleteDatabaseOutput struct{}

type DeleteDatabaseUC struct {
	repository domain.Repository
}

func NewDeleteDatabaseUC(r domain.Repository) usecase.UseCase[DeleteDatabaseInput, DeleteDatabaseOutput] {
	return &DeleteDatabaseUC{repository: r}
}

func (uc *DeleteDatabaseUC) Invoke(ctx context.Context, input DeleteDatabaseInput) (DeleteDatabaseOutput, error) {
	err := uc.repository.Delete(ctx, input.Name)
	return DeleteDatabaseOutput{}, err
}
