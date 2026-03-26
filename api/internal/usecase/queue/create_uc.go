package queue

import (
	"context"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/queue"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
)

type CreateQueueInput struct {
	Name    string
	IsFIFO  bool
	DLQName string
	Team    string
}

type CreateQueueOutput struct {
	Name string
}

type CreateQueueUC struct {
	repository domain.Repository
}

func NewCreateQueueUC(r domain.Repository) usecase.UseCase[CreateQueueInput, CreateQueueOutput] {
	return &CreateQueueUC{repository: r}
}

func (uc *CreateQueueUC) Invoke(ctx context.Context, input CreateQueueInput) (CreateQueueOutput, error) {
	exists, err := uc.repository.Exists(ctx, input.Name, input.Team)
	if err != nil {
		return CreateQueueOutput{}, err
	}
	if exists {
		return CreateQueueOutput{}, apperrors.ErrAlreadyExists(input.Name)
	}

	queue := domain.Queue{
		Name:    input.Name,
		IsFIFO:  input.IsFIFO,
		DLQName: input.DLQName,
		Team:    input.Team,
	}

	if err := uc.repository.Create(ctx, queue); err != nil {
		return CreateQueueOutput{}, err
	}

	return CreateQueueOutput{Name: input.Name}, nil
}
