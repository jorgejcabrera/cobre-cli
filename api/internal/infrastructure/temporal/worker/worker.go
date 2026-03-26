package temporalworker

import (
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	temporalpkg "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal"
	databaseactivity "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/activity/database"
	queueactivity    "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/activity/queue"
	storageactivity  "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/activity/storage"
	databaseworkflow "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/workflow/database"
	queueworkflow    "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/workflow/queue"
	storageworkflow  "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/workflow/storage"
	domaindatabase "github.com/jorgecabrera/cobre-cli/api/internal/domain/database"
	domainqueue    "github.com/jorgecabrera/cobre-cli/api/internal/domain/queue"
	domainstorage  "github.com/jorgecabrera/cobre-cli/api/internal/domain/storage"
	ucdb           "github.com/jorgecabrera/cobre-cli/api/internal/usecase/database"
	ucqueue        "github.com/jorgecabrera/cobre-cli/api/internal/usecase/queue"
	ucstorage      "github.com/jorgecabrera/cobre-cli/api/internal/usecase/storage"
)

// Worker wraps a Temporal worker with its registered workflows and activities.
type Worker struct {
	w worker.Worker
}

func New(
	c      client.Client,
	dbRepo domaindatabase.Repository,
	qRepo  domainqueue.Repository,
	sRepo  domainstorage.Repository,
) *Worker {
	w := worker.New(c, temporalpkg.TaskQueue, worker.Options{})

	w.RegisterWorkflow(databaseworkflow.CreateDatabase)
	w.RegisterWorkflow(queueworkflow.CreateQueue)
	w.RegisterWorkflow(storageworkflow.CreateBucket)

	w.RegisterActivity(databaseactivity.New(
		ucdb.NewCreateDatabaseUC(dbRepo),
		ucdb.NewFindDatabaseUC(dbRepo),
	))
	w.RegisterActivity(queueactivity.New(
		ucqueue.NewCreateQueueUC(qRepo),
		ucqueue.NewFindQueueUC(qRepo),
	))
	w.RegisterActivity(storageactivity.New(
		ucstorage.NewCreateBucketUC(sRepo),
		ucstorage.NewFindBucketUC(sRepo),
	))

	return &Worker{w: w}
}

func (w *Worker) Start() error {
	return w.w.Start()
}

func (w *Worker) Stop() {
	w.w.Stop()
}
