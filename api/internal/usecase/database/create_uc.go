package database

import (
	"context"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/database"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
)

type CreateDatabaseInput struct {
	Name         string
	PartitionKey string
	SortKey      string
	BillingMode  string
	Team         string
}

type CreateDatabaseOutput struct {
	Name string
}

type CreateDatabaseUC struct {
	repository domain.Repository
}

func NewCreateDatabaseUC(r domain.Repository) usecase.UseCase[CreateDatabaseInput, CreateDatabaseOutput] {
	return &CreateDatabaseUC{repository: r}
}

func (uc *CreateDatabaseUC) Invoke(ctx context.Context, input CreateDatabaseInput) (CreateDatabaseOutput, error) {
	exists, err := uc.repository.Exists(ctx, input.Name, input.Team)
	if err != nil {
		return CreateDatabaseOutput{}, err
	}
	if exists {
		return CreateDatabaseOutput{}, apperrors.ErrAlreadyExists(input.Name)
	}

	billingMode := input.BillingMode
	if billingMode == "" {
		billingMode = "PAY_PER_REQUEST"
	}

	table := domain.Table{
		Name:         input.Name,
		PartitionKey: input.PartitionKey,
		SortKey:      input.SortKey,
		BillingMode:  billingMode,
		Team:         input.Team,
	}

	if err := uc.repository.Create(ctx, table); err != nil {
		return CreateDatabaseOutput{}, err
	}

	return CreateDatabaseOutput{Name: input.Name}, nil
}
