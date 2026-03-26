package commands_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jorgecabrera/cobre-cli/cli/commands"
)

// ---- Command structure ----

func TestQueueCommand_HasSubcommands(t *testing.T) {
	cmd := commands.NewQueueCommand()
	names := make(map[string]bool)
	for _, sub := range cmd.Commands() {
		names[sub.Name()] = true
	}
	assert.True(t, names["create"])
	assert.True(t, names["list"])
	assert.True(t, names["delete"])
}

// ---- create ----

func TestQueueCreate_Success(t *testing.T) {
	setWorkspace(t, "platform")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/queue/sqs", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"workflow_id":"create-queue-platform-notifications","run_id":"run-xyz"}`))
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewQueueCommand()
	cmd.SetArgs([]string{"create", "notifications"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, `queue "notifications" provisioning started`)
	assert.Contains(t, out, "track workflow:")
	assert.Contains(t, out, "create-queue-platform-notifications")
}

func TestQueueCreate_WithFIFOAndDLQ(t *testing.T) {
	setWorkspace(t, "payments")

	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"workflow_id":"create-queue-payments-orders","run_id":"run-xyz"}`))
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewQueueCommand()
	cmd.SetArgs([]string{"create", "orders", "--fifo", "--dlq", "orders-dlq"})

	captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Equal(t, true, gotBody["is_fifo"])
	assert.Equal(t, "orders-dlq", gotBody["dlq_name"])
}

func TestQueueCreate_RequiresNameArg(t *testing.T) {
	setWorkspace(t, "platform")
	t.Setenv("COBRE_API_URL", "http://127.0.0.1:1")

	cmd := commands.NewQueueCommand()
	cmd.SetArgs([]string{"create"})
	err := cmd.Execute()
	assert.Error(t, err)
}

func TestQueueCreate_WorkspaceNotSet(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp) // no workspace file written
	t.Setenv("COBRE_API_URL", "http://127.0.0.1:1")

	cmd := commands.NewQueueCommand()
	cmd.SetArgs([]string{"create", "notifications"})
	err := cmd.Execute()
	assert.Error(t, err)
}

func TestQueueCreate_APIError(t *testing.T) {
	setWorkspace(t, "platform")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewQueueCommand()
	cmd.SetArgs([]string{"create", "notifications"})
	err := cmd.Execute()
	assert.Error(t, err)
}

// ---- list ----

func TestQueueList_Success(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"items": []map[string]string{
				{"name": "notifications", "team": "platform"},
				{"name": "orders", "team": "payments"},
			},
		})
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewQueueCommand()
	cmd.SetArgs([]string{"list"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, "notifications")
	assert.Contains(t, out, "orders")
	assert.Contains(t, out, "platform")
	assert.Contains(t, out, "payments")
}

func TestQueueList_Empty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{"items": []map[string]string{}})
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewQueueCommand()
	cmd.SetArgs([]string{"list"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, "no queues found")
}

// ---- delete ----

func TestQueueDelete_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/v1/queue/sqs/notifications", r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewQueueCommand()
	cmd.SetArgs([]string{"delete", "notifications"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, `queue "notifications" deleted`)
}

func TestQueueDelete_RequiresNameArg(t *testing.T) {
	t.Setenv("COBRE_API_URL", "http://127.0.0.1:1")

	cmd := commands.NewQueueCommand()
	cmd.SetArgs([]string{"delete"})
	err := cmd.Execute()
	assert.Error(t, err)
}
