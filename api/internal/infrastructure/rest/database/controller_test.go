package database_test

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
	restdb "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/rest/database"
	mockdb "github.com/jorgecabrera/cobre-cli/api/mocks/usecase/database"
	ucdb "github.com/jorgecabrera/cobre-cli/api/internal/usecase/database"
)

func TestHandler_Create(t *testing.T) {
	testCases := []struct {
		name  string
		body  string
		given func(t *testing.T, tc *temporalmocks.Client)
		then  func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			name: "given a valid request, when creating a database, then it must start the workflow and return 202",
			body: `{"name":"users","partition_key":"id","team":"balances"}`,
			given: func(t *testing.T, tc *temporalmocks.Client) {
				run := &temporalmocks.WorkflowRun{}
				run.On("GetID").Return("create-database-balances-users")
				run.On("GetRunID").Return("test-run-id")
				tc.On("ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(run, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusAccepted, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "create-database-balances-users", body["workflow_id"])
				assert.Equal(t, "test-run-id", body["run_id"])
			},
		},
		{
			name:  "given a malformed JSON body, when creating a database, then it must return a bad request error",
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
			name:  "given a request without a database name, when creating a database, then it must return a bad request error",
			body:  `{"partition_key":"id","team":"balances"}`,
			given: func(t *testing.T, tc *temporalmocks.Client) {},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "missing_field", body["code"])
			},
		},
		{
			name:  "given a request without a partition key, when creating a database, then it must return a bad request error",
			body:  `{"name":"users","team":"balances"}`,
			given: func(t *testing.T, tc *temporalmocks.Client) {},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "missing_field", body["code"])
			},
		},
		{
			name:  "given a request without a team, when creating a database, then it must return a bad request error",
			body:  `{"name":"users","partition_key":"id"}`,
			given: func(t *testing.T, tc *temporalmocks.Client) {},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "missing_field", body["code"])
			},
		},
		{
			name: "given Temporal is unavailable, when creating a database, then it must return an internal server error",
			body: `{"name":"users","partition_key":"id","team":"balances"}`,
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
			handler := restdb.NewDatabaseHandler(temporalClient, nil, nil)

			// given
			tc.given(t, temporalClient)

			// when
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/v1/database/dynamodb", strings.NewReader(tc.body))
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
		given func(t *testing.T, uc *mockdb.MockListDatabasesUC)
		then  func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			name: "given existing databases, when listing databases, then it must return items with name and team",
			given: func(t *testing.T, uc *mockdb.MockListDatabasesUC) {
				uc.On("Invoke", mock.Anything, ucdb.ListDatabasesInput{}).Return(ucdb.ListDatabasesOutput{Items: []ucdb.DatabaseItem{
					{Name: "users", Team: "balances"},
					{Name: "orders", Team: "payments"},
				}}, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, rec.Code)
				var body map[string][]map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "users", body["items"][0]["name"])
				assert.Equal(t, "balances", body["items"][0]["team"])
				assert.Equal(t, "orders", body["items"][1]["name"])
				assert.Equal(t, "payments", body["items"][1]["team"])
			},
		},
		{
			name: "given no databases exist, when listing databases, then it must return an empty list",
			given: func(t *testing.T, uc *mockdb.MockListDatabasesUC) {
				uc.On("Invoke", mock.Anything, ucdb.ListDatabasesInput{}).Return(ucdb.ListDatabasesOutput{Items: []ucdb.DatabaseItem{}}, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, rec.Code)
				var body map[string][]map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Empty(t, body["items"])
			},
		},
		{
			name: "given the provisioning backend is unavailable, when listing databases, then it must return an unprocessable entity error",
			given: func(t *testing.T, uc *mockdb.MockListDatabasesUC) {
				uc.On("Invoke", mock.Anything, ucdb.ListDatabasesInput{}).Return(ucdb.ListDatabasesOutput{}, errors.New("aws connection failed"))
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
			listUC := mockdb.NewMockListDatabasesUC(t)
			handler := restdb.NewDatabaseHandler(nil, listUC, nil)

			// given
			tc.given(t, listUC)

			// when
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/v1/database/dynamodb", nil)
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
		given    func(t *testing.T, uc *mockdb.MockDeleteDatabaseUC)
		then     func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			name:     "given an existing database, when deleting it, then it must be deleted successfully",
			pathName: "users",
			given: func(t *testing.T, uc *mockdb.MockDeleteDatabaseUC) {
				uc.On("Invoke", mock.Anything, mock.MatchedBy(func(in ucdb.DeleteDatabaseInput) bool {
					return in.Name == "users"
				})).Return(ucdb.DeleteDatabaseOutput{}, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNoContent, rec.Code)
			},
		},
		{
			name:     "given a request without a database name, when deleting a database, then it must return a bad request error",
			pathName: "",
			given:    func(t *testing.T, uc *mockdb.MockDeleteDatabaseUC) {},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "missing_field", body["code"])
			},
		},
		{
			name:     "given the provisioning backend is unavailable, when deleting a database, then it must return an unprocessable entity error",
			pathName: "users",
			given: func(t *testing.T, uc *mockdb.MockDeleteDatabaseUC) {
				uc.On("Invoke", mock.Anything, ucdb.DeleteDatabaseInput{Name: "users"}).Return(ucdb.DeleteDatabaseOutput{}, errors.New("aws connection failed"))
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
			deleteUC := mockdb.NewMockDeleteDatabaseUC(t)
			handler := restdb.NewDatabaseHandler(nil, nil, deleteUC)

			// given
			tc.given(t, deleteUC)

			// when
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodDelete, "/v1/database/dynamodb/"+tc.pathName, nil)
			req.SetPathValue("name", tc.pathName)
			middleware.Catch(handler.Delete)(rec, req)

			// then
			tc.then(t, rec)
			deleteUC.AssertExpectations(t)
		})
	}
}
