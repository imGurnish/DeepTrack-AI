package search

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ChromaSearchEngine uses a local Chroma server via HTTP API.
type ChromaSearchEngine struct {
	baseURL      string
	collection   string
	collectionID string
	metric       string
	client       *http.Client
}

// NewChromaSearchEngine initializes a Chroma-backed search engine.
func NewChromaSearchEngine(baseURL, collection, metric string) (*ChromaSearchEngine, error) {
	if baseURL == "" {
		baseURL = "http://localhost:8000"
	}
	if collection == "" {
		collection = "deeptrack_segments"
	}

	engine := &ChromaSearchEngine{
		baseURL:    strings.TrimRight(baseURL, "/"),
		collection: collection,
		metric:     metric,
		client:     &http.Client{},
	}

	if err := engine.ensureCollection(); err != nil {
		return nil, err
	}

	return engine, nil
}

func (c *ChromaSearchEngine) ensureCollection() error {
	listReq, err := http.NewRequest(http.MethodGet, c.collectionsURL(), nil)
	if err != nil {
		return fmt.Errorf("chroma: failed to create collection list request: %w", err)
	}

	listResp, err := c.client.Do(listReq)
	if err != nil {
		return fmt.Errorf("chroma: collection list request failed: %w", err)
	}
	defer listResp.Body.Close()

	if listResp.StatusCode < 200 || listResp.StatusCode >= 300 {
		respBytes, _ := io.ReadAll(listResp.Body)
		return fmt.Errorf("chroma: collection list failed status %d: %s", listResp.StatusCode, string(respBytes))
	}

	listBytes, err := io.ReadAll(listResp.Body)
	if err != nil {
		return fmt.Errorf("chroma: failed to read collection list response: %w", err)
	}

	type collectionItem struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	var existing []collectionItem
	if err := json.Unmarshal(listBytes, &existing); err == nil {
		for _, col := range existing {
			if col.Name == c.collection && col.ID != "" {
				c.collectionID = col.ID
				return nil
			}
		}
	}

	payload := map[string]interface{}{
		"name": c.collection,
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, c.collectionsURL(), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("chroma: failed to create collection request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("chroma: collection create request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusConflict {
		// Another process may have created it between list and create; re-fetch id.
		return c.ensureCollection()
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var created struct {
			ID string `json:"id"`
		}
		respBytes, _ := io.ReadAll(resp.Body)
		if err := json.Unmarshal(respBytes, &created); err == nil && created.ID != "" {
			c.collectionID = created.ID
			return nil
		}
		return fmt.Errorf("chroma: collection created but collection id missing in response")
	}

	respBytes, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("chroma: collection create failed status %d: %s", resp.StatusCode, string(respBytes))
}

// Index adds one vector to Chroma.
func (c *ChromaSearchEngine) Index(id string, embedding []float32) error {
	vector := make([]float64, len(embedding))
	for i, v := range embedding {
		vector[i] = float64(v)
	}

	payload := map[string]interface{}{
		"ids":        []string{id},
		"embeddings": [][]float64{vector},
	}
	body, _ := json.Marshal(payload)

	url := fmt.Sprintf("%s/add", c.collectionBaseURL())
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("chroma: failed to create add request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("chroma: add request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("chroma: add failed status %d: %s", resp.StatusCode, string(respBytes))
	}

	return nil
}

// Search queries nearest neighbors from Chroma.
func (c *ChromaSearchEngine) Search(embedding []float32, k int) ([]SearchResult, error) {
	vector := make([]float64, len(embedding))
	for i, v := range embedding {
		vector[i] = float64(v)
	}

	payload := map[string]interface{}{
		"query_embeddings": [][]float64{vector},
		"n_results":        k,
	}
	body, _ := json.Marshal(payload)

	url := fmt.Sprintf("%s/query", c.collectionBaseURL())
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("chroma: failed to create query request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chroma: query request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("chroma: failed to read query response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("chroma: query failed status %d: %s", resp.StatusCode, string(respBytes))
	}

	var parsed struct {
		IDs       [][]string  `json:"ids"`
		Distances [][]float64 `json:"distances"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("chroma: invalid query response: %w", err)
	}

	if len(parsed.IDs) == 0 {
		return []SearchResult{}, nil
	}

	results := make([]SearchResult, 0, len(parsed.IDs[0]))
	for i, id := range parsed.IDs[0] {
		distance := float32(0)
		if len(parsed.Distances) > 0 && len(parsed.Distances[0]) > i {
			distance = float32(parsed.Distances[0][i])
		}

		similarity := float32(0)
		switch c.metric {
		case "cosine":
			similarity = 1.0 - distance
		case "dot":
			similarity = -distance
		default:
			similarity = 1.0 / (1.0 + distance)
		}

		results = append(results, SearchResult{
			ID:         id,
			Distance:   distance,
			Similarity: similarity,
		})
	}

	return results, nil
}

// Clear resets the Chroma collection by deleting and re-creating it.
func (c *ChromaSearchEngine) Clear() error {
	url := c.collectionBaseURL()
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("chroma: failed to create delete request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("chroma: delete request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound && (resp.StatusCode < 200 || resp.StatusCode >= 300) {
		respBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("chroma: delete failed status %d: %s", resp.StatusCode, string(respBytes))
	}

	c.collectionID = ""
	return c.ensureCollection()
}

func (c *ChromaSearchEngine) collectionsURL() string {
	return fmt.Sprintf("%s/api/v2/tenants/default_tenant/databases/default_database/collections", c.baseURL)
}

func (c *ChromaSearchEngine) collectionBaseURL() string {
	return fmt.Sprintf("%s/%s", c.collectionsURL(), c.collectionID)
}
