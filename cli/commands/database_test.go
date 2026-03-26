package commands_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jorgecabrera/cobre-cli/cli/commands"
)

// setWorkspace writes the team name to the temp HOME directory.
func setWorkspace(t *testing.T, team string) {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	dir := filepath.Join(tmp, ".cobre")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "workspace"), []byte(team), 0o644))
}

// ---- Command structure ----

func TestDatabaseCommand_HasSubcommands(t *testing.T) {
	cmd := commands.NewDatabaseCommand()
	names := make(map[string]bool)
	for _, sub := range cmd.Commands() {
		names[sub.Name()] = true
	}
	assert.True(t, names["create"])
	assert.True(t, names["list"])
	assert.True(t, names["delete"])
}

// ---- create ----

func TestDatabaseCreate_Success(t *testing.T) {
	setWorkspace(t, "platform")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"workflow_id":"create-database-platform-users","run_id":"run-abc"}`))
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewDatabaseCommand()
	cmd.SetArgs([]string{"create", "users"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, `database "users" provisioning started`)
	assert.Contains(t, out, "track workflow:")
	assert.Contains(t, out, "create-database-platform-users")
}

func TestDatabaseCreate_WithCustomPartitionKey(t *testing.T) {
	setWorkspace(t, "payments")

	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"workflow_id":"create-database-payments-orders","run_id":"run-xyz"}`))
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewDatabaseCommand()
	cmd.SetArgs([]string{"create", "orders", "--partition-key", "order_id"})

	captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Equal(t, "order_id", gotBody["partition_key"])
}

func TestDatabaseCreate_RequiresNameArg(t *testing.T) {
	setWorkspace(t, "platform")
	t.Setenv("COBRE_API_URL", "http://127.0.0.1:1")

	cmd := commands.NewDatabaseCommand()
	cmd.SetArgs([]string{"create"})
	err := cmd.Execute()
	assert.Error(t, err)
}

func TestDatabaseCreate_WorkspaceNotSet(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp) // no workspace file written
	t.Setenv("COBRE_API_URL", "http://127.0.0.1:1")

	cmd := commands.NewDatabaseCommand()
	cmd.SetArgs([]string{"create", "users"})
	err := cmd.Execute()
	assert.Error(t, err)
}

func TestDatabaseCreate_APIError(t *testing.T) {
	setWorkspace(t, "platform")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewDatabaseCommand()
	cmd.SetArgs([]string{"create", "users"})
	err := cmd.Execute()
	assert.Error(t, err)
}

// ---- list ----

func TestDatabaseList_Success(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"items": []map[string]string{
				{"name": "users", "team": "balances"},
				{"name": "orders", "team": "payments"},
			},
		})
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewDatabaseCommand()
	cmd.SetArgs([]string{"list"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, "users")
	assert.Contains(t, out, "orders")
	assert.Contains(t, out, "balances")
	assert.Contains(t, out, "payments")
}

func TestDatabaseList_Empty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{"items": []map[string]string{}})
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewDatabaseCommand()
	cmd.SetArgs([]string{"list"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, "no databases found")
}

// ---- delete ----

func TestDatabaseDelete_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/v1/database/dynamodb/users", r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewDatabaseCommand()
	cmd.SetArgs([]string{"delete", "users"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, `database "users" deleted`)
}

func TestDatabaseDelete_RequiresNameArg(t *testing.T) {
	t.Setenv("COBRE_API_URL", "http://127.0.0.1:1")

	cmd := commands.NewDatabaseCommand()
	cmd.SetArgs([]string{"delete"})
	err := cmd.Execute()
	assert.Error(t, err)
}
