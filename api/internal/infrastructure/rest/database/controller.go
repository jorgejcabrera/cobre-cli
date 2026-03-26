package database

import (
	"encoding/json"
	"fmt"
	"net/http"

	"go.temporal.io/sdk/client"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
	"github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/middleware"
	"github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/rest"
	temporalpkg "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal"
	databaseworkflow "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/workflow/database"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase/database"
)

type createDatabaseRequest struct {
	Name         string `json:"name"`
	PartitionKey string `json:"partition_key"`
	SortKey      string `json:"sort_key,omitempty"`
	BillingMode  string `json:"billing_mode,omitempty"`
	Team         string `json:"team"`
}

type asyncCreateResponse struct {
	WorkflowID string `json:"workflow_id"`
	RunID      string `json:"run_id"`
}

type databaseItem struct {
	Name string `json:"name"`
	Team string `json:"team"`
}

type listDatabasesResponse struct {
	Items []databaseItem `json:"items"`
}

// Handler handles HTTP requests for database provisioning.
type Handler struct {
	temporalClient client.Client
	list           usecase.UseCase[database.ListDatabasesInput, database.ListDatabasesOutput]
	delete         usecase.UseCase[database.DeleteDatabaseInput, database.DeleteDatabaseOutput]
}

func NewDatabaseHandler(
	tc     client.Client,
	list   usecase.UseCase[database.ListDatabasesInput, database.ListDatabasesOutput],
	del    usecase.UseCase[database.DeleteDatabaseInput, database.DeleteDatabaseOutput],
) *Handler {
	return &Handler{temporalClient: tc, list: list, delete: del}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createDatabaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.Error(r, apperrors.ErrInvalidJSON())
		return
	}

	if err := validateCreateRequest(req); err != nil {
		middleware.Error(r, err)
		return
	}

	workflowID := fmt.Sprintf("create-database-%s-%s", req.Team, req.Name)

	run, err := h.temporalClient.ExecuteWorkflow(
		r.Context(),
		client.StartWorkflowOptions{
			ID:        workflowID,
			TaskQueue: temporalpkg.TaskQueue,
		},
		databaseworkflow.CreateDatabase,
		database.CreateDatabaseInput{
			Name:         req.Name,
			PartitionKey: req.PartitionKey,
			SortKey:      req.SortKey,
			BillingMode:  req.BillingMode,
			Team:         req.Team,
		},
	)
	if err != nil {
		middleware.Error(r, apperrors.ErrInternal())
		return
	}

	rest.WriteJSON(w, http.StatusAccepted, asyncCreateResponse{
		WorkflowID: run.GetID(),
		RunID:      run.GetRunID(),
	})
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	out, err := h.list.Invoke(r.Context(), database.ListDatabasesInput{})
	if err != nil {
		middleware.Error(r, apperrors.ErrUseCaseExecution(err.Error()))
		return
	}

	items := make([]databaseItem, len(out.Items))
	for i, item := range out.Items {
		items[i] = databaseItem{Name: item.Name, Team: item.Team}
	}
	rest.WriteJSON(w, http.StatusOK, listDatabasesResponse{Items: items})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		middleware.Error(r, apperrors.ErrMissingField("name"))
		return
	}

	if _, err := h.delete.Invoke(r.Context(), database.DeleteDatabaseInput{
		Name: name,
	}); err != nil {
		middleware.Error(r, apperrors.ErrUseCaseExecution(err.Error()))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
