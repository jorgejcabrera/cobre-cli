package database_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jorgecabrera/cobre-cli/cli/internal/usecase/database"
)

// ---- CreateDatabase ----

func TestCreateDatabase_Success(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/database/dynamodb", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"workflow_id":"create-database-platform-users","run_id":"run-abc"}`))
	}))
	defer srv.Close()

	uc := database.NewProvisionUseCase(srv.URL)
	wf, err := uc.CreateDatabase(database.CreateDatabaseRequest{
		Name:         "users",
		PartitionKey: "id",
		Team:         "platform",
	})
	require.NoError(t, err)
	assert.Equal(t, "create-database-platform-users", wf.WorkflowID)
	assert.Equal(t, "run-abc", wf.RunID)
}

func TestCreateDatabase_UnexpectedStatus(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	uc := database.NewProvisionUseCase(srv.URL)
	_, err := uc.CreateDatabase(database.CreateDatabaseRequest{Name: "users"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestCreateDatabase_NetworkError(t *testing.T) {
	t.Parallel()

	uc := database.NewProvisionUseCase("http://127.0.0.1:1")
	_, err := uc.CreateDatabase(database.CreateDatabaseRequest{Name: "users"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to reach cobre API")
}

// ---- ListDatabases ----

func TestListDatabases_Success(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/database/dynamodb", r.URL.Path)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"items": []map[string]string{
				{"name": "users", "team": "balances"},
				{"name": "orders", "team": "payments"},
			},
		})
	}))
	defer srv.Close()

	uc := database.NewProvisionUseCase(srv.URL)
	items, err := uc.ListDatabases()
	require.NoError(t, err)
	assert.Equal(t, []database.DatabaseItem{
		{Name: "users", Team: "balances"},
		{Name: "orders", Team: "payments"},
	}, items)
}

func TestListDatabases_Empty(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{"items": []map[string]string{}})
	}))
	defer srv.Close()

	uc := database.NewProvisionUseCase(srv.URL)
	items, err := uc.ListDatabases()
	require.NoError(t, err)
	assert.Empty(t, items)
}

func TestListDatabases_UnexpectedStatus(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	uc := database.NewProvisionUseCase(srv.URL)
	_, err := uc.ListDatabases()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestListDatabases_InvalidJSON(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not-json"))
	}))
	defer srv.Close()

	uc := database.NewProvisionUseCase(srv.URL)
	_, err := uc.ListDatabases()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to decode response")
}

func TestListDatabases_NetworkError(t *testing.T) {
	t.Parallel()

	uc := database.NewProvisionUseCase("http://127.0.0.1:1")
	_, err := uc.ListDatabases()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to reach cobre API")
}

// ---- DeleteDatabase ----

func TestDeleteDatabase_Success(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/v1/database/dynamodb/users", r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	uc := database.NewProvisionUseCase(srv.URL)
	err := uc.DeleteDatabase("users")
	assert.NoError(t, err)
}

func TestDeleteDatabase_UnexpectedStatus(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	uc := database.NewProvisionUseCase(srv.URL)
	err := uc.DeleteDatabase("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "404")
}

func TestDeleteDatabase_NetworkError(t *testing.T) {
	t.Parallel()

	uc := database.NewProvisionUseCase("http://127.0.0.1:1")
	err := uc.DeleteDatabase("users")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to reach cobre API")
}
