package queue

import (
	"context"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/queue"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
)

type DeleteQueueInput struct {
	Name string
}

type DeleteQueueOutput struct{}

type DeleteQueueUC struct {
	repository domain.Repository
}

func NewDeleteQueueUC(r domain.Repository) usecase.UseCase[DeleteQueueInput, DeleteQueueOutput] {
	return &DeleteQueueUC{repository: r}
}

func (uc *DeleteQueueUC) Invoke(ctx context.Context, input DeleteQueueInput) (DeleteQueueOutput, error) {
	err := uc.repository.Delete(ctx, input.Name)
	return DeleteQueueOutput{}, err
}
