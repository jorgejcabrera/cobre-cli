package application

import (
	"fmt"
	"net/http"

	"go.temporal.io/sdk/client"

	temporalworker "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/worker"
)

// App manages the HTTP server and Temporal worker lifecycle.
type App struct {
	server         *http.Server
	temporalClient client.Client
	worker         *temporalworker.Worker
}

// New builds the application by wiring infrastructure, use cases, routes, and the Temporal worker.
func New(cfg Config) (*App, error) {
	deps, err := newDependencies(cfg)
	if err != nil {
		return nil, err
	}

	w := temporalworker.New(deps.temporalClient, deps.database, deps.queue, deps.storage)

	return &App{
		server: &http.Server{
			Addr:    cfg.Addr,
			Handler: newRouter(deps),
		},
		temporalClient: deps.temporalClient,
		worker:         w,
	}, nil
}

// Run starts the Temporal worker and then the HTTP server. It blocks until the server stops.
func (a *App) Run() error {
	if err := a.worker.Start(); err != nil {
		return fmt.Errorf("failed to start Temporal worker: %w", err)
	}
	defer a.worker.Stop()
	defer a.temporalClient.Close()

	fmt.Printf("cobre API listening on %s\n", a.server.Addr)
	return a.server.ListenAndServe()
}
