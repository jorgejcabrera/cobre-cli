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

func TestStorageCommand_HasSubcommands(t *testing.T) {
	cmd := commands.NewStorageCommand()
	names := make(map[string]bool)
	for _, sub := range cmd.Commands() {
		names[sub.Name()] = true
	}
	assert.True(t, names["create"])
	assert.True(t, names["list"])
	assert.True(t, names["delete"])
}

// ---- create ----

func TestStorageCreate_Success(t *testing.T) {
	setWorkspace(t, "platform")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/storage/s3", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"workflow_id":"create-bucket-platform-media-assets","run_id":"run-abc"}`))
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewStorageCommand()
	cmd.SetArgs([]string{"create", "media-assets"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, `bucket "media-assets" provisioning started`)
	assert.Contains(t, out, "track workflow:")
	assert.Contains(t, out, "create-bucket-platform-media-assets")
}

func TestStorageCreate_SendsTeamFromWorkspace(t *testing.T) {
	setWorkspace(t, "payments")

	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"workflow_id":"create-bucket-payments-invoices","run_id":"run-xyz"}`))
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewStorageCommand()
	cmd.SetArgs([]string{"create", "invoices"})

	captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Equal(t, "invoices", gotBody["name"])
	assert.Equal(t, "payments", gotBody["team"])
}

func TestStorageCreate_RequiresNameArg(t *testing.T) {
	setWorkspace(t, "platform")
	t.Setenv("COBRE_API_URL", "http://127.0.0.1:1")

	cmd := commands.NewStorageCommand()
	cmd.SetArgs([]string{"create"})
	err := cmd.Execute()
	assert.Error(t, err)
}

func TestStorageCreate_WorkspaceNotSet(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp) // no workspace file written
	t.Setenv("COBRE_API_URL", "http://127.0.0.1:1")

	cmd := commands.NewStorageCommand()
	cmd.SetArgs([]string{"create", "media-assets"})
	err := cmd.Execute()
	assert.Error(t, err)
}

func TestStorageCreate_APIError(t *testing.T) {
	setWorkspace(t, "platform")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewStorageCommand()
	cmd.SetArgs([]string{"create", "media-assets"})
	err := cmd.Execute()
	assert.Error(t, err)
}

// ---- list ----

func TestStorageList_Success(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"items": []map[string]string{
				{"name": "media-assets", "team": "platform"},
				{"name": "logs", "team": "infra"},
			},
		})
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewStorageCommand()
	cmd.SetArgs([]string{"list"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, "media-assets")
	assert.Contains(t, out, "logs")
	assert.Contains(t, out, "platform")
	assert.Contains(t, out, "infra")
}

func TestStorageList_Empty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{"items": []map[string]string{}})
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewStorageCommand()
	cmd.SetArgs([]string{"list"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, "no buckets found")
}

// ---- delete ----

func TestStorageDelete_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/v1/storage/s3/media-assets", r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	t.Setenv("COBRE_API_URL", srv.URL)

	cmd := commands.NewStorageCommand()
	cmd.SetArgs([]string{"delete", "media-assets"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, `bucket "media-assets" deleted`)
}

func TestStorageDelete_RequiresNameArg(t *testing.T) {
	t.Setenv("COBRE_API_URL", "http://127.0.0.1:1")

	cmd := commands.NewStorageCommand()
	cmd.SetArgs([]string{"delete"})
	err := cmd.Execute()
	assert.Error(t, err)
}
