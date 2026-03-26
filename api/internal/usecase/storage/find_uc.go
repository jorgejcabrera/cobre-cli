package storage

import (
	"context"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/storage"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
)

type FindBucketInput struct {
	Name string
	Team string
}

type FindBucketOutput struct {
	Exists bool
}

type FindBucketUC struct {
	repository domain.Repository
}

func NewFindBucketUC(r domain.Repository) usecase.UseCase[FindBucketInput, FindBucketOutput] {
	return &FindBucketUC{repository: r}
}

func (uc *FindBucketUC) Invoke(ctx context.Context, input FindBucketInput) (FindBucketOutput, error) {
	exists, err := uc.repository.Exists(ctx, input.Name, input.Team)
	if err != nil {
		return FindBucketOutput{}, err
	}
	return FindBucketOutput{Exists: exists}, nil
}
