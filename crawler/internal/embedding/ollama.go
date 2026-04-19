package embedding

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// OllamaEmbeddingService generates local embeddings using Ollama.
type OllamaEmbeddingService struct {
	baseURL   string
	modelName string
	dimension int
	client    *http.Client
}

// NewOllamaEmbeddingService creates a new Ollama embedding service.
func NewOllamaEmbeddingService(baseURL, modelName string, dimension int) *OllamaEmbeddingService {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}

	return &OllamaEmbeddingService{
		baseURL:   strings.TrimRight(baseURL, "/"),
		modelName: modelName,
		dimension: dimension,
		client:    &http.Client{},
	}
}

// Embed generates an embedding for an image file path.
// Ollama embeddings are text-based, so we derive a deterministic fingerprint prompt from file content.
func (s *OllamaEmbeddingService) Embed(ctx context.Context, imagePath string) ([]float32, error) {
	content, err := os.ReadFile(imagePath)
	if err != nil {
		return nil, fmt.Errorf("ollama embedding: failed to read image file: %w", err)
	}

	h := sha256.Sum256(content)
	prompt := fmt.Sprintf("deeptrack-media-fingerprint:%s", hex.EncodeToString(h[:]))

	payload := map[string]interface{}{
		"model":  s.modelName,
		"prompt": prompt,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("ollama embedding: failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/api/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ollama embedding: failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ollama embedding: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ollama embedding: failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("ollama embedding: non-2xx status %d: %s", resp.StatusCode, string(respBytes))
	}

	var parsed struct {
		Embedding []float64 `json:"embedding"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("ollama embedding: invalid response JSON: %w", err)
	}

	if len(parsed.Embedding) == 0 {
		return nil, fmt.Errorf("ollama embedding: empty embedding returned")
	}

	emb := make([]float32, len(parsed.Embedding))
	for i, v := range parsed.Embedding {
		emb[i] = float32(v)
	}

	return emb, nil
}

// EmbedBatch embeds multiple image paths.
func (s *OllamaEmbeddingService) EmbedBatch(ctx context.Context, imagePaths []string) ([][]float32, error) {
	result := make([][]float32, len(imagePaths))
	for i, p := range imagePaths {
		emb, err := s.Embed(ctx, p)
		if err != nil {
			return nil, err
		}
		result[i] = emb
	}
	return result, nil
}

// Dimension returns configured preferred dimension.
func (s *OllamaEmbeddingService) Dimension() int {
	return s.dimension
}
