package queue_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	temporalmocks "go.temporal.io/sdk/mocks"

	"github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/middleware"
	restqueue "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/rest/queue"
	mockqueue "github.com/jorgecabrera/cobre-cli/api/mocks/usecase/queue"
	ucqueue "github.com/jorgecabrera/cobre-cli/api/internal/usecase/queue"
)

func TestHandler_Create(t *testing.T) {
	testCases := []struct {
		name  string
		body  string
		given func(t *testing.T, tc *temporalmocks.Client)
		then  func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			name: "given a valid request, when creating a queue, then it must start the workflow and return 202",
			body: `{"name":"notifications","team":"balances"}`,
			given: func(t *testing.T, tc *temporalmocks.Client) {
				run := &temporalmocks.WorkflowRun{}
				run.On("GetID").Return("create-queue-balances-notifications")
				run.On("GetRunID").Return("test-run-id")
				tc.On("ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(run, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusAccepted, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "create-queue-balances-notifications", body["workflow_id"])
				assert.Equal(t, "test-run-id", body["run_id"])
			},
		},
		{
			name: "given a FIFO queue request, when creating a queue, then it must start the workflow and return 202",
			body: `{"name":"notifications.fifo","is_fifo":true,"team":"balances"}`,
			given: func(t *testing.T, tc *temporalmocks.Client) {
				run := &temporalmocks.WorkflowRun{}
				run.On("GetID").Return("create-queue-balances-notifications.fifo")
				run.On("GetRunID").Return("test-run-id")
				tc.On("ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(run, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusAccepted, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "create-queue-balances-notifications.fifo", body["workflow_id"])
			},
		},
		{
			name:  "given a malformed JSON body, when creating a queue, then it must return a bad request error",
			body:  `not-valid-json`,
			given: func(t *testing.T, tc *temporalmocks.Client) {},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "invalid_json", body["code"])
			},
		},
		{
			name:  "given a request without a queue name, when creating a queue, then it must return a bad request error",
			body:  `{"team":"balances"}`,
			given: func(t *testing.T, tc *temporalmocks.Client) {},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "missing_field", body["code"])
			},
		},
		{
			name:  "given a request without a team, when creating a queue, then it must return a bad request error",
			body:  `{"name":"notifications"}`,
			given: func(t *testing.T, tc *temporalmocks.Client) {},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "missing_field", body["code"])
			},
		},
		{
			name: "given Temporal is unavailable, when creating a queue, then it must return an internal server error",
			body: `{"name":"notifications","team":"balances"}`,
			given: func(t *testing.T, tc *temporalmocks.Client) {
				tc.On("ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil, errors.New("temporal unavailable"))
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "internal_error", body["code"])
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			temporalClient := &temporalmocks.Client{}
			handler := restqueue.NewQueueHandler(temporalClient, nil, nil)

			// given
			tc.given(t, temporalClient)

			// when
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/v1/queue/sqs", strings.NewReader(tc.body))
			middleware.Catch(handler.Create)(rec, req)

			// then
			tc.then(t, rec)
			temporalClient.AssertExpectations(t)
		})
	}
}

func TestHandler_List(t *testing.T) {
	testCases := []struct {
		name  string
		given func(t *testing.T, uc *mockqueue.MockListQueuesUC)
		then  func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			name: "given existing queues, when listing queues, then it must return items with name and team",
			given: func(t *testing.T, uc *mockqueue.MockListQueuesUC) {
				uc.On("Invoke", mock.Anything, ucqueue.ListQueuesInput{}).Return(ucqueue.ListQueuesOutput{Items: []ucqueue.QueueItem{
					{Name: "notifications", Team: "balances"},
					{Name: "orders", Team: "payments"},
				}}, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, rec.Code)
				var body map[string][]map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "notifications", body["items"][0]["name"])
				assert.Equal(t, "balances", body["items"][0]["team"])
			},
		},
		{
			name: "given no queues exist, when listing queues, then it must return an empty list",
			given: func(t *testing.T, uc *mockqueue.MockListQueuesUC) {
				uc.On("Invoke", mock.Anything, ucqueue.ListQueuesInput{}).Return(ucqueue.ListQueuesOutput{Items: []ucqueue.QueueItem{}}, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, rec.Code)
				var body map[string][]map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Empty(t, body["items"])
			},
		},
		{
			name: "given the provisioning backend is unavailable, when listing queues, then it must return an unprocessable entity error",
			given: func(t *testing.T, uc *mockqueue.MockListQueuesUC) {
				uc.On("Invoke", mock.Anything, ucqueue.ListQueuesInput{}).Return(ucqueue.ListQueuesOutput{}, errors.New("aws connection failed"))
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "use_case_execution_error", body["code"])
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			listUC := mockqueue.NewMockListQueuesUC(t)
			handler := restqueue.NewQueueHandler(nil, listUC, nil)

			// given
			tc.given(t, listUC)

			// when
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/v1/queue/sqs", nil)
			middleware.Catch(handler.List)(rec, req)

			// then
			tc.then(t, rec)
			listUC.AssertExpectations(t)
		})
	}
}

func TestHandler_Delete(t *testing.T) {
	testCases := []struct {
		name     string
		pathName string
		given    func(t *testing.T, uc *mockqueue.MockDeleteQueueUC)
		then     func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			name:     "given an existing queue, when deleting it, then it must be deleted successfully",
			pathName: "notifications",
			given: func(t *testing.T, uc *mockqueue.MockDeleteQueueUC) {
				uc.On("Invoke", mock.Anything, mock.MatchedBy(func(in ucqueue.DeleteQueueInput) bool {
					return in.Name == "notifications"
				})).Return(ucqueue.DeleteQueueOutput{}, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNoContent, rec.Code)
			},
		},
		{
			name:     "given a request without a queue name, when deleting a queue, then it must return a bad request error",
			pathName: "",
			given:    func(t *testing.T, uc *mockqueue.MockDeleteQueueUC) {},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "missing_field", body["code"])
			},
		},
		{
			name:     "given the provisioning backend is unavailable, when deleting a queue, then it must return an unprocessable entity error",
			pathName: "notifications",
			given: func(t *testing.T, uc *mockqueue.MockDeleteQueueUC) {
				uc.On("Invoke", mock.Anything, ucqueue.DeleteQueueInput{Name: "notifications"}).Return(ucqueue.DeleteQueueOutput{}, errors.New("aws connection failed"))
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "use_case_execution_error", body["code"])
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			deleteUC := mockqueue.NewMockDeleteQueueUC(t)
			handler := restqueue.NewQueueHandler(nil, nil, deleteUC)

			// given
			tc.given(t, deleteUC)

			// when
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodDelete, "/v1/queue/sqs/"+tc.pathName, nil)
			req.SetPathValue("name", tc.pathName)
			middleware.Catch(handler.Delete)(rec, req)

			// then
			tc.then(t, rec)
			deleteUC.AssertExpectations(t)
		})
	}
}
