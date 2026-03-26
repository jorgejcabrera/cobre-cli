package queue_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jorgecabrera/cobre-cli/cli/internal/usecase/queue"
)

// ---- CreateQueue ----

func TestCreateQueue_Success(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/queue/sqs", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"workflow_id":"create-queue-platform-notifications","run_id":"run-xyz"}`))
	}))
	defer srv.Close()

	uc := queue.NewProvisionUseCase(srv.URL)
	wf, err := uc.CreateQueue(queue.CreateQueueRequest{
		Name: "notifications",
		Team: "platform",
	})
	require.NoError(t, err)
	assert.Equal(t, "create-queue-platform-notifications", wf.WorkflowID)
	assert.Equal(t, "run-xyz", wf.RunID)
}

func TestCreateQueue_WithFIFOAndDLQ(t *testing.T) {
	t.Parallel()

	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"workflow_id":"create-queue-payments-orders","run_id":"run-xyz"}`))
	}))
	defer srv.Close()

	uc := queue.NewProvisionUseCase(srv.URL)
	_, err := uc.CreateQueue(queue.CreateQueueRequest{
		Name:    "orders",
		IsFIFO:  true,
		DLQName: "orders-dlq",
		Team:    "payments",
	})
	require.NoError(t, err)
	assert.Equal(t, true, gotBody["is_fifo"])
	assert.Equal(t, "orders-dlq", gotBody["dlq_name"])
}

func TestCreateQueue_UnexpectedStatus(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	uc := queue.NewProvisionUseCase(srv.URL)
	_, err := uc.CreateQueue(queue.CreateQueueRequest{Name: "notifications"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestCreateQueue_NetworkError(t *testing.T) {
	t.Parallel()

	uc := queue.NewProvisionUseCase("http://127.0.0.1:1")
	_, err := uc.CreateQueue(queue.CreateQueueRequest{Name: "notifications"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to reach cobre API")
}

// ---- ListQueues ----

func TestListQueues_Success(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/queue/sqs", r.URL.Path)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"items": []map[string]string{
				{"name": "notifications", "team": "platform"},
				{"name": "orders", "team": "payments"},
			},
		})
	}))
	defer srv.Close()

	uc := queue.NewProvisionUseCase(srv.URL)
	items, err := uc.ListQueues()
	require.NoError(t, err)
	assert.Equal(t, []queue.QueueItem{
		{Name: "notifications", Team: "platform"},
		{Name: "orders", Team: "payments"},
	}, items)
}

func TestListQueues_Empty(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{"items": []map[string]string{}})
	}))
	defer srv.Close()

	uc := queue.NewProvisionUseCase(srv.URL)
	items, err := uc.ListQueues()
	require.NoError(t, err)
	assert.Empty(t, items)
}

func TestListQueues_UnexpectedStatus(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	uc := queue.NewProvisionUseCase(srv.URL)
	_, err := uc.ListQueues()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestListQueues_InvalidJSON(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not-json"))
	}))
	defer srv.Close()

	uc := queue.NewProvisionUseCase(srv.URL)
	_, err := uc.ListQueues()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to decode response")
}

func TestListQueues_NetworkError(t *testing.T) {
	t.Parallel()

	uc := queue.NewProvisionUseCase("http://127.0.0.1:1")
	_, err := uc.ListQueues()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to reach cobre API")
}

// ---- DeleteQueue ----

func TestDeleteQueue_Success(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/v1/queue/sqs/notifications", r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	uc := queue.NewProvisionUseCase(srv.URL)
	err := uc.DeleteQueue("notifications")
	assert.NoError(t, err)
}

func TestDeleteQueue_UnexpectedStatus(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	uc := queue.NewProvisionUseCase(srv.URL)
	err := uc.DeleteQueue("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "404")
}

func TestDeleteQueue_NetworkError(t *testing.T) {
	t.Parallel()

	uc := queue.NewProvisionUseCase("http://127.0.0.1:1")
	err := uc.DeleteQueue("notifications")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to reach cobre API")
}
