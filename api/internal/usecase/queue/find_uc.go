package queue

import (
	"context"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/queue"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
)

type FindQueueInput struct {
	Name string
	Team string
}

type FindQueueOutput struct {
	Exists bool
}

type FindQueueUC struct {
	repository domain.Repository
}

func NewFindQueueUC(r domain.Repository) usecase.UseCase[FindQueueInput, FindQueueOutput] {
	return &FindQueueUC{repository: r}
}

func (uc *FindQueueUC) Invoke(ctx context.Context, input FindQueueInput) (FindQueueOutput, error) {
	exists, err := uc.repository.Exists(ctx, input.Name, input.Team)
	if err != nil {
		return FindQueueOutput{}, err
	}
	return FindQueueOutput{Exists: exists}, nil
}
