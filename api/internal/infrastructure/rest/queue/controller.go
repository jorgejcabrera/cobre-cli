package queue

import (
	"encoding/json"
	"fmt"
	"net/http"

	"go.temporal.io/sdk/client"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
	"github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/middleware"
	"github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/rest"
	temporalpkg "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal"
	queueworkflow "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/workflow/queue"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
	ucqueue "github.com/jorgecabrera/cobre-cli/api/internal/usecase/queue"
)

type createQueueRequest struct {
	Name    string `json:"name"`
	IsFIFO  bool   `json:"is_fifo,omitempty"`
	DLQName string `json:"dlq_name,omitempty"`
	Team    string `json:"team"`
}

type asyncCreateResponse struct {
	WorkflowID string `json:"workflow_id"`
	RunID      string `json:"run_id"`
}

type queueItem struct {
	Name string `json:"name"`
	Team string `json:"team"`
}

type listQueuesResponse struct {
	Items []queueItem `json:"items"`
}

// Handler handles HTTP requests for queue provisioning.
type Handler struct {
	temporalClient client.Client
	list           usecase.UseCase[ucqueue.ListQueuesInput, ucqueue.ListQueuesOutput]
	delete         usecase.UseCase[ucqueue.DeleteQueueInput, ucqueue.DeleteQueueOutput]
}

func NewQueueHandler(
	tc     client.Client,
	list   usecase.UseCase[ucqueue.ListQueuesInput, ucqueue.ListQueuesOutput],
	del    usecase.UseCase[ucqueue.DeleteQueueInput, ucqueue.DeleteQueueOutput],
) *Handler {
	return &Handler{temporalClient: tc, list: list, delete: del}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createQueueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.Error(r, apperrors.ErrInvalidJSON())
		return
	}

	if err := validateCreateRequest(req); err != nil {
		middleware.Error(r, err)
		return
	}

	workflowID := fmt.Sprintf("create-queue-%s-%s", req.Team, req.Name)

	run, err := h.temporalClient.ExecuteWorkflow(
		r.Context(),
		client.StartWorkflowOptions{
			ID:        workflowID,
			TaskQueue: temporalpkg.TaskQueue,
		},
		queueworkflow.CreateQueue,
		ucqueue.CreateQueueInput{
			Name:    req.Name,
			IsFIFO:  req.IsFIFO,
			DLQName: req.DLQName,
			Team:    req.Team,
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
	out, err := h.list.Invoke(r.Context(), ucqueue.ListQueuesInput{})
	if err != nil {
		middleware.Error(r, apperrors.ErrUseCaseExecution(err.Error()))
		return
	}

	items := make([]queueItem, len(out.Items))
	for i, item := range out.Items {
		items[i] = queueItem{Name: item.Name, Team: item.Team}
	}
	rest.WriteJSON(w, http.StatusOK, listQueuesResponse{Items: items})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		middleware.Error(r, apperrors.ErrMissingField("name"))
		return
	}

	if _, err := h.delete.Invoke(r.Context(), ucqueue.DeleteQueueInput{
		Name: name,
	}); err != nil {
		middleware.Error(r, apperrors.ErrUseCaseExecution(err.Error()))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
