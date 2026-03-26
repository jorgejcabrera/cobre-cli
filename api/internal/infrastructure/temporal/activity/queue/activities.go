package queueactivity

import (
	"context"

	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
	ucqueue "github.com/jorgecabrera/cobre-cli/api/internal/usecase/queue"
)

// Activities holds the use cases executed as Temporal activities.
type Activities struct {
	createUC usecase.UseCase[ucqueue.CreateQueueInput, ucqueue.CreateQueueOutput]
	findUC   usecase.UseCase[ucqueue.FindQueueInput, ucqueue.FindQueueOutput]
}

func New(
	createUC usecase.UseCase[ucqueue.CreateQueueInput, ucqueue.CreateQueueOutput],
	findUC usecase.UseCase[ucqueue.FindQueueInput, ucqueue.FindQueueOutput],
) *Activities {
	return &Activities{createUC: createUC, findUC: findUC}
}

func (a *Activities) CreateQueue(ctx context.Context, input ucqueue.CreateQueueInput) (ucqueue.CreateQueueOutput, error) {
	return a.createUC.Invoke(ctx, input)
}

func (a *Activities) FindQueue(ctx context.Context, input ucqueue.FindQueueInput) (ucqueue.FindQueueOutput, error) {
	return a.findUC.Invoke(ctx, input)
}
