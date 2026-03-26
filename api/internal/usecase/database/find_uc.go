package database

import (
	"context"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/database"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
)

type FindDatabaseInput struct {
	Name string
	Team string
}

type FindDatabaseOutput struct {
	Exists bool
}

type FindDatabaseUC struct {
	repository domain.Repository
}

func NewFindDatabaseUC(r domain.Repository) usecase.UseCase[FindDatabaseInput, FindDatabaseOutput] {
	return &FindDatabaseUC{repository: r}
}

func (uc *FindDatabaseUC) Invoke(ctx context.Context, input FindDatabaseInput) (FindDatabaseOutput, error) {
	exists, err := uc.repository.Exists(ctx, input.Name, input.Team)
	if err != nil {
		return FindDatabaseOutput{}, err
	}
	return FindDatabaseOutput{Exists: exists}, nil
}
