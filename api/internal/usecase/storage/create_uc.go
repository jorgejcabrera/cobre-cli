package storage

import (
	"context"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/storage"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
)

type CreateBucketInput struct {
	Name string
	Team string
}

type CreateBucketOutput struct {
	Name string
}

type CreateBucketUC struct {
	repository domain.Repository
}

func NewCreateBucketUC(r domain.Repository) usecase.UseCase[CreateBucketInput, CreateBucketOutput] {
	return &CreateBucketUC{repository: r}
}

func (uc *CreateBucketUC) Invoke(ctx context.Context, input CreateBucketInput) (CreateBucketOutput, error) {
	exists, err := uc.repository.Exists(ctx, input.Name, input.Team)
	if err != nil {
		return CreateBucketOutput{}, err
	}
	if exists {
		return CreateBucketOutput{}, apperrors.ErrAlreadyExists(input.Name)
	}

	bucket := domain.Bucket{
		Name: input.Name,
		Team: input.Team,
	}

	if err := uc.repository.Create(ctx, bucket); err != nil {
		return CreateBucketOutput{}, err
	}

	return CreateBucketOutput{Name: input.Name}, nil
}
