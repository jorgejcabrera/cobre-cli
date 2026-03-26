package storage

import (
	"encoding/json"
	"fmt"
	"net/http"

	"go.temporal.io/sdk/client"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
	"github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/middleware"
	"github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/rest"
	temporalpkg "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal"
	storageworkflow "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/workflow/storage"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
	ucstorage "github.com/jorgecabrera/cobre-cli/api/internal/usecase/storage"
)

type createBucketRequest struct {
	Name string `json:"name"`
	Team string `json:"team"`
}

type asyncCreateResponse struct {
	WorkflowID string `json:"workflow_id"`
	RunID      string `json:"run_id"`
}

type bucketItem struct {
	Name string `json:"name"`
	Team string `json:"team"`
}

type listBucketsResponse struct {
	Items []bucketItem `json:"items"`
}

// Handler handles HTTP requests for storage provisioning.
type Handler struct {
	temporalClient client.Client
	list           usecase.UseCase[ucstorage.ListBucketsInput, ucstorage.ListBucketsOutput]
	delete         usecase.UseCase[ucstorage.DeleteBucketInput, ucstorage.DeleteBucketOutput]
}

func NewStorageHandler(
	tc     client.Client,
	list   usecase.UseCase[ucstorage.ListBucketsInput, ucstorage.ListBucketsOutput],
	del    usecase.UseCase[ucstorage.DeleteBucketInput, ucstorage.DeleteBucketOutput],
) *Handler {
	return &Handler{temporalClient: tc, list: list, delete: del}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createBucketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.Error(r, apperrors.ErrInvalidJSON())
		return
	}

	if err := validateCreateRequest(req); err != nil {
		middleware.Error(r, err)
		return
	}

	workflowID := fmt.Sprintf("create-bucket-%s-%s", req.Team, req.Name)

	run, err := h.temporalClient.ExecuteWorkflow(
		r.Context(),
		client.StartWorkflowOptions{
			ID:        workflowID,
			TaskQueue: temporalpkg.TaskQueue,
		},
		storageworkflow.CreateBucket,
		ucstorage.CreateBucketInput{
			Name: req.Name,
			Team: req.Team,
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
	out, err := h.list.Invoke(r.Context(), ucstorage.ListBucketsInput{})
	if err != nil {
		middleware.Error(r, apperrors.ErrUseCaseExecution(err.Error()))
		return
	}

	items := make([]bucketItem, len(out.Items))
	for i, item := range out.Items {
		items[i] = bucketItem{Name: item.Name, Team: item.Team}
	}
	rest.WriteJSON(w, http.StatusOK, listBucketsResponse{Items: items})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		middleware.Error(r, apperrors.ErrMissingField("name"))
		return
	}

	if _, err := h.delete.Invoke(r.Context(), ucstorage.DeleteBucketInput{
		Name: name,
	}); err != nil {
		middleware.Error(r, apperrors.ErrUseCaseExecution(err.Error()))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
