package application

import (
	"net/http"

	"github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/middleware"
	"github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/rest"
	restdb "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/rest/database"
	restqueue "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/rest/queue"
	rests3 "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/rest/storage"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase/database"
	ucqueue "github.com/jorgecabrera/cobre-cli/api/internal/usecase/queue"
	ucstorage "github.com/jorgecabrera/cobre-cli/api/internal/usecase/storage"
)

// newRouter registers all HTTP routes and returns the configured mux.
// Every route is automatically wrapped with the error handler middleware.
func newRouter(d deps) http.Handler {
	mux := http.NewServeMux()
	handle := func(pattern string, h http.HandlerFunc) {
		mux.HandleFunc(pattern, middleware.Catch(h))
	}

	handle("GET /livez", rest.Livez)

	dbHandler := restdb.NewDatabaseHandler(
		d.temporalClient,
		database.NewListDatabasesUC(d.database),
		database.NewDeleteDatabaseUC(d.database),
	)
	handle("POST /v1/database/dynamodb", dbHandler.Create)
	handle("GET /v1/database/dynamodb", dbHandler.List)
	handle("DELETE /v1/database/dynamodb/{name}", dbHandler.Delete)

	queueHandler := restqueue.NewQueueHandler(
		d.temporalClient,
		ucqueue.NewListQueuesUC(d.queue),
		ucqueue.NewDeleteQueueUC(d.queue),
	)
	handle("POST /v1/queue/sqs", queueHandler.Create)
	handle("GET /v1/queue/sqs", queueHandler.List)
	handle("DELETE /v1/queue/sqs/{name}", queueHandler.Delete)

	storageHandler := rests3.NewStorageHandler(
		d.temporalClient,
		ucstorage.NewListBucketsUC(d.storage),
		ucstorage.NewDeleteBucketUC(d.storage),
	)
	handle("POST /v1/storage/s3", storageHandler.Create)
	handle("GET /v1/storage/s3", storageHandler.List)
	handle("DELETE /v1/storage/s3/{name}", storageHandler.Delete)

	return mux
}
