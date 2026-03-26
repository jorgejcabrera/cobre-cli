package storageactivity

import (
	"context"

	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
	ucstorage "github.com/jorgecabrera/cobre-cli/api/internal/usecase/storage"
)

// Activities holds the use cases executed as Temporal activities.
type Activities struct {
	createUC usecase.UseCase[ucstorage.CreateBucketInput, ucstorage.CreateBucketOutput]
	findUC   usecase.UseCase[ucstorage.FindBucketInput, ucstorage.FindBucketOutput]
}

func New(
	createUC usecase.UseCase[ucstorage.CreateBucketInput, ucstorage.CreateBucketOutput],
	findUC usecase.UseCase[ucstorage.FindBucketInput, ucstorage.FindBucketOutput],
) *Activities {
	return &Activities{createUC: createUC, findUC: findUC}
}

func (a *Activities) CreateBucket(ctx context.Context, input ucstorage.CreateBucketInput) (ucstorage.CreateBucketOutput, error) {
	return a.createUC.Invoke(ctx, input)
}

func (a *Activities) FindBucket(ctx context.Context, input ucstorage.FindBucketInput) (ucstorage.FindBucketOutput, error) {
	return a.findUC.Invoke(ctx, input)
}
