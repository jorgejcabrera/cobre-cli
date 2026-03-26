package queue

import (
	"context"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/queue"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
)

type ListQueuesInput struct{}

type QueueItem struct {
	Name string
	Team string
}

type ListQueuesOutput struct {
	Items []QueueItem
}

type ListQueuesUC struct {
	repository domain.Repository
}

func NewListQueuesUC(r domain.Repository) usecase.UseCase[ListQueuesInput, ListQueuesOutput] {
	return &ListQueuesUC{repository: r}
}

func (uc *ListQueuesUC) Invoke(ctx context.Context, input ListQueuesInput) (ListQueuesOutput, error) {
	queues, err := uc.repository.List(ctx)
	if err != nil {
		return ListQueuesOutput{}, err
	}

	items := make([]QueueItem, len(queues))
	for i, q := range queues {
		items[i] = QueueItem{Name: q.Name, Team: q.Team}
	}

	return ListQueuesOutput{Items: items}, nil
}
