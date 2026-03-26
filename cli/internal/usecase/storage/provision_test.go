package storage_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jorgecabrera/cobre-cli/cli/internal/usecase/storage"
)

// ---- CreateBucket ----

func TestCreateBucket_Success(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/storage/s3", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"workflow_id":"create-bucket-platform-media-assets","run_id":"run-abc"}`))
	}))
	defer srv.Close()

	uc := storage.NewProvisionUseCase(srv.URL)
	wf, err := uc.CreateBucket(storage.CreateBucketRequest{
		Name: "media-assets",
		Team: "platform",
	})
	require.NoError(t, err)
	assert.Equal(t, "create-bucket-platform-media-assets", wf.WorkflowID)
	assert.Equal(t, "run-abc", wf.RunID)
}

func TestCreateBucket_SendsCorrectPayload(t *testing.T) {
	t.Parallel()

	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"workflow_id":"create-bucket-platform-media-assets","run_id":"run-abc"}`))
	}))
	defer srv.Close()

	uc := storage.NewProvisionUseCase(srv.URL)
	_, err := uc.CreateBucket(storage.CreateBucketRequest{
		Name: "media-assets",
		Team: "platform",
	})
	require.NoError(t, err)
	assert.Equal(t, "media-assets", gotBody["name"])
	assert.Equal(t, "platform", gotBody["team"])
}

func TestCreateBucket_UnexpectedStatus(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	uc := storage.NewProvisionUseCase(srv.URL)
	_, err := uc.CreateBucket(storage.CreateBucketRequest{Name: "media-assets"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestCreateBucket_NetworkError(t *testing.T) {
	t.Parallel()

	uc := storage.NewProvisionUseCase("http://127.0.0.1:1")
	_, err := uc.CreateBucket(storage.CreateBucketRequest{Name: "media-assets"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to reach cobre API")
}

// ---- ListBuckets ----

func TestListBuckets_Success(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/storage/s3", r.URL.Path)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"items": []map[string]string{
				{"name": "media-assets", "team": "platform"},
				{"name": "logs", "team": "infra"},
			},
		})
	}))
	defer srv.Close()

	uc := storage.NewProvisionUseCase(srv.URL)
	items, err := uc.ListBuckets()
	require.NoError(t, err)
	assert.Equal(t, []storage.BucketItem{
		{Name: "media-assets", Team: "platform"},
		{Name: "logs", Team: "infra"},
	}, items)
}

func TestListBuckets_Empty(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{"items": []map[string]string{}})
	}))
	defer srv.Close()

	uc := storage.NewProvisionUseCase(srv.URL)
	items, err := uc.ListBuckets()
	require.NoError(t, err)
	assert.Empty(t, items)
}

func TestListBuckets_UnexpectedStatus(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	uc := storage.NewProvisionUseCase(srv.URL)
	_, err := uc.ListBuckets()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestListBuckets_InvalidJSON(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not-json"))
	}))
	defer srv.Close()

	uc := storage.NewProvisionUseCase(srv.URL)
	_, err := uc.ListBuckets()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to decode response")
}

func TestListBuckets_NetworkError(t *testing.T) {
	t.Parallel()

	uc := storage.NewProvisionUseCase("http://127.0.0.1:1")
	_, err := uc.ListBuckets()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to reach cobre API")
}

// ---- DeleteBucket ----

func TestDeleteBucket_Success(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/v1/storage/s3/media-assets", r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	uc := storage.NewProvisionUseCase(srv.URL)
	err := uc.DeleteBucket("media-assets")
	assert.NoError(t, err)
}

func TestDeleteBucket_UnexpectedStatus(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	uc := storage.NewProvisionUseCase(srv.URL)
	err := uc.DeleteBucket("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "404")
}

func TestDeleteBucket_NetworkError(t *testing.T) {
	t.Parallel()

	uc := storage.NewProvisionUseCase("http://127.0.0.1:1")
	err := uc.DeleteBucket("media-assets")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to reach cobre API")
}
