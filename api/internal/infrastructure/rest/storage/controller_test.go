package storage_test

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
	rests3 "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/rest/storage"
	mockstorage "github.com/jorgecabrera/cobre-cli/api/mocks/usecase/storage"
	ucstorage "github.com/jorgecabrera/cobre-cli/api/internal/usecase/storage"
)

func TestHandler_Create(t *testing.T) {
	testCases := []struct {
		name  string
		body  string
		given func(t *testing.T, tc *temporalmocks.Client)
		then  func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			name: "given a valid request, when creating a bucket, then it must start the workflow and return 202",
			body: `{"name":"media-assets","team":"platform"}`,
			given: func(t *testing.T, tc *temporalmocks.Client) {
				run := &temporalmocks.WorkflowRun{}
				run.On("GetID").Return("create-bucket-platform-media-assets")
				run.On("GetRunID").Return("test-run-id")
				tc.On("ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(run, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusAccepted, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "create-bucket-platform-media-assets", body["workflow_id"])
				assert.Equal(t, "test-run-id", body["run_id"])
			},
		},
		{
			name:  "given a malformed JSON body, when creating a bucket, then it must return a bad request error",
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
			name:  "given a request without a bucket name, when creating, then it must return a bad request error",
			body:  `{"team":"platform"}`,
			given: func(t *testing.T, tc *temporalmocks.Client) {},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "missing_field", body["code"])
			},
		},
		{
			name:  "given a request without a team, when creating, then it must return a bad request error",
			body:  `{"name":"media-assets"}`,
			given: func(t *testing.T, tc *temporalmocks.Client) {},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "missing_field", body["code"])
			},
		},
		{
			name: "given Temporal is unavailable, when creating a bucket, then it must return an internal server error",
			body: `{"name":"media-assets","team":"platform"}`,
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
			handler := rests3.NewStorageHandler(temporalClient, nil, nil)

			// given
			tc.given(t, temporalClient)

			// when
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/v1/storage/s3", strings.NewReader(tc.body))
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
		given func(t *testing.T, uc *mockstorage.MockListBucketsUC)
		then  func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			name: "given existing buckets, when listing, then it must return items with name and team",
			given: func(t *testing.T, uc *mockstorage.MockListBucketsUC) {
				uc.On("Invoke", mock.Anything, ucstorage.ListBucketsInput{}).
					Return(ucstorage.ListBucketsOutput{Items: []ucstorage.BucketItem{
						{Name: "media-assets", Team: "platform"},
						{Name: "logs", Team: "infra"},
					}}, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, rec.Code)
				var body map[string][]map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "media-assets", body["items"][0]["name"])
				assert.Equal(t, "platform", body["items"][0]["team"])
			},
		},
		{
			name: "given no buckets exist, when listing, then it must return an empty list",
			given: func(t *testing.T, uc *mockstorage.MockListBucketsUC) {
				uc.On("Invoke", mock.Anything, ucstorage.ListBucketsInput{}).
					Return(ucstorage.ListBucketsOutput{Items: []ucstorage.BucketItem{}}, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, rec.Code)
				var body map[string][]map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Empty(t, body["items"])
			},
		},
		{
			name: "given the provisioning backend is unavailable, when listing, then it must return an unprocessable entity error",
			given: func(t *testing.T, uc *mockstorage.MockListBucketsUC) {
				uc.On("Invoke", mock.Anything, ucstorage.ListBucketsInput{}).
					Return(ucstorage.ListBucketsOutput{}, errors.New("aws connection failed"))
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
			listUC := mockstorage.NewMockListBucketsUC(t)
			handler := rests3.NewStorageHandler(nil, listUC, nil)

			// given
			tc.given(t, listUC)

			// when
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/v1/storage/s3", nil)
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
		given    func(t *testing.T, uc *mockstorage.MockDeleteBucketUC)
		then     func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			name:     "given an existing bucket, when deleting it, then it must be deleted successfully",
			pathName: "media-assets",
			given: func(t *testing.T, uc *mockstorage.MockDeleteBucketUC) {
				uc.On("Invoke", mock.Anything, mock.MatchedBy(func(in ucstorage.DeleteBucketInput) bool {
					return in.Name == "media-assets"
				})).Return(ucstorage.DeleteBucketOutput{}, nil)
			},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNoContent, rec.Code)
			},
		},
		{
			name:     "given a request without a bucket name, when deleting, then it must return a bad request error",
			pathName: "",
			given:    func(t *testing.T, uc *mockstorage.MockDeleteBucketUC) {},
			then: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				var body map[string]string
				json.NewDecoder(rec.Body).Decode(&body)
				assert.Equal(t, "missing_field", body["code"])
			},
		},
		{
			name:     "given the provisioning backend is unavailable, when deleting, then it must return an unprocessable entity error",
			pathName: "media-assets",
			given: func(t *testing.T, uc *mockstorage.MockDeleteBucketUC) {
				uc.On("Invoke", mock.Anything, ucstorage.DeleteBucketInput{Name: "media-assets"}).
					Return(ucstorage.DeleteBucketOutput{}, errors.New("aws connection failed"))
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
			deleteUC := mockstorage.NewMockDeleteBucketUC(t)
			handler := rests3.NewStorageHandler(nil, nil, deleteUC)

			// given
			tc.given(t, deleteUC)

			// when
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodDelete, "/v1/storage/s3/"+tc.pathName, nil)
			req.SetPathValue("name", tc.pathName)
			middleware.Catch(handler.Delete)(rec, req)

			// then
			tc.then(t, rec)
			deleteUC.AssertExpectations(t)
		})
	}
}
