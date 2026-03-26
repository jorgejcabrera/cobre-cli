package database

import (
	"context"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/database"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
)

type ListDatabasesInput struct{}

type DatabaseItem struct {
	Name string
	Team string
}

type ListDatabasesOutput struct {
	Items []DatabaseItem
}

type ListDatabasesUC struct {
	repository domain.Repository
}

func NewListDatabasesUC(r domain.Repository) usecase.UseCase[ListDatabasesInput, ListDatabasesOutput] {
	return &ListDatabasesUC{repository: r}
}

func (uc *ListDatabasesUC) Invoke(ctx context.Context, input ListDatabasesInput) (ListDatabasesOutput, error) {
	tables, err := uc.repository.List(ctx)
	if err != nil {
		return ListDatabasesOutput{}, err
	}

	items := make([]DatabaseItem, len(tables))
	for i, t := range tables {
		items[i] = DatabaseItem{Name: t.Name, Team: t.Team}
	}

	return ListDatabasesOutput{Items: items}, nil
}
