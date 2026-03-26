package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// CreateBucketRequest holds the parameters sent to the cobre API.
type CreateBucketRequest struct {
	Name string `json:"name"`
	Team string `json:"team"`
}

// ProvisionUseCase calls the cobre API to provision storage resources.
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

func (uc *ProvisionUseCase) CreateBucket(req CreateBucketRequest) (*WorkflowResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	resp, err := uc.client.Post(
		uc.apiURL+"/v1/storage/s3",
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

// BucketItem holds the name and team of a storage bucket resource.
type BucketItem struct {
	Name string `json:"name"`
	Team string `json:"team"`
}

type listBucketsResponse struct {
	Items []BucketItem `json:"items"`
}

func (uc *ProvisionUseCase) ListBuckets() ([]BucketItem, error) {
	resp, err := uc.client.Get(uc.apiURL + "/v1/storage/s3")
	if err != nil {
		return nil, fmt.Errorf("failed to reach cobre API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned unexpected status %d", resp.StatusCode)
	}

	var result listBucketsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Items, nil
}

func (uc *ProvisionUseCase) DeleteBucket(name string) error {
	req, err := http.NewRequest(http.MethodDelete, uc.apiURL+"/v1/storage/s3/"+name, nil)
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
