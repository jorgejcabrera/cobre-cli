package database

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// CreateDatabaseRequest holds the parameters sent to the cobre API.
type CreateDatabaseRequest struct {
	Name         string `json:"name"`
	PartitionKey string `json:"partition_key"`
	Team         string `json:"team"`
}

// ProvisionUseCase calls the cobre API to provision database resources.
type ProvisionUseCase struct {
	apiURL string
	client *http.Client
}

func NewProvisionUseCase(apiURL string) *ProvisionUseCase {
	return &ProvisionUseCase{
		apiURL: apiURL,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// WorkflowResponse holds the async workflow identifiers returned by the API.
type WorkflowResponse struct {
	WorkflowID string `json:"workflow_id"`
	RunID      string `json:"run_id"`
}

func (uc *ProvisionUseCase) CreateDatabase(req CreateDatabaseRequest) (*WorkflowResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	resp, err := uc.client.Post(
		uc.apiURL+"/v1/database/dynamodb",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to reach cobre API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		return nil, fmt.Errorf("API returned unexpected status %d", resp.StatusCode)
	}

	var wf WorkflowResponse
	if err := json.NewDecoder(resp.Body).Decode(&wf); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &wf, nil
}

// DatabaseItem holds the name and team of a database resource.
type DatabaseItem struct {
	Name string `json:"name"`
	Team string `json:"team"`
}

type listDatabasesResponse struct {
	Items []DatabaseItem `json:"items"`
}

func (uc *ProvisionUseCase) ListDatabases() ([]DatabaseItem, error) {
	resp, err := uc.client.Get(uc.apiURL + "/v1/database/dynamodb")
	if err != nil {
		return nil, fmt.Errorf("failed to reach cobre API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned unexpected status %d", resp.StatusCode)
	}

	var result listDatabasesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Items, nil
}

func (uc *ProvisionUseCase) DeleteDatabase(name string) error {
	req, err := http.NewRequest(http.MethodDelete, uc.apiURL+"/v1/database/dynamodb/"+name, nil)
	if err != nil {
		return err
	}

	resp, err := uc.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach cobre API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("API returned unexpected status %d", resp.StatusCode)
	}

	return nil
}
