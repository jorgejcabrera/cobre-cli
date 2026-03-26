package storage

import (
	"context"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/storage"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
)

type DeleteBucketInput struct {
	Name string
}

type DeleteBucketOutput struct{}

type DeleteBucketUC struct {
	repository domain.Repository
}

func NewDeleteBucketUC(r domain.Repository) usecase.UseCase[DeleteBucketInput, DeleteBucketOutput] {
	return &DeleteBucketUC{repository: r}
}

func (uc *DeleteBucketUC) Invoke(ctx context.Context, input DeleteBucketInput) (DeleteBucketOutput, error) {
	err := uc.repository.Delete(ctx, input.Name)
	return DeleteBucketOutput{}, err
}
