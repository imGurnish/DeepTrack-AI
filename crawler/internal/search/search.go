package search

import (
	"fmt"
	"math"
	"time"

	"github.com/deeptrack/crawler/internal/types"
)

// SearchEngine performs similarity matching
type SearchEngine interface {
	// Index adds embeddings to the search index
	Index(id string, embedding []float32) error

	// Search finds similar embeddings
	Search(embedding []float32, k int) ([]SearchResult, error)

	// Clear removes all indexed embeddings
	Clear() error
}

// SearchResult represents a search match
type SearchResult struct {
	ID        string
	Distance  float32
	Similarity float32
}

// SimpleFAISSEngine is a basic FAISS-like search implementation
// In production, use the actual FAISS library
type SimpleFAISSEngine struct {
	embeddings map[string][]float32
	dimension  int
	metric     string // cosine, euclidean, dot
}

// NewSimpleFAISSEngine creates a simple search engine
func NewSimpleFAISSEngine(dimension int, metric string) *SimpleFAISSEngine {
	return &SimpleFAISSEngine{
		embeddings: make(map[string][]float32),
		dimension:  dimension,
		metric:     metric,
	}
}

// Index adds an embedding to the index
func (sfe *SimpleFAISSEngine) Index(id string, embedding []float32) error {
	if len(embedding) != sfe.dimension {
		return fmt.Errorf("embedding dimension mismatch: expected %d, got %d", sfe.dimension, len(embedding))
	}

	sfe.embeddings[id] = embedding
	return nil
}

// Search finds the top-k most similar embeddings
func (sfe *SimpleFAISSEngine) Search(queryEmbedding []float32, k int) ([]SearchResult, error) {
	if len(queryEmbedding) != sfe.dimension {
		return nil, fmt.Errorf("query embedding dimension mismatch")
	}

	if k > len(sfe.embeddings) {
		k = len(sfe.embeddings)
	}

	// Compute distances to all indexed embeddings
	distances := make([]SearchResult, 0, len(sfe.embeddings))

	for id, embedding := range sfe.embeddings {
		var distance float32
		var similarity float32

		switch sfe.metric {
		case "cosine":
			similarity = cosineSimilarity(queryEmbedding, embedding)
			distance = 1.0 - similarity
		case "euclidean":
			distance = euclideanDistance(queryEmbedding, embedding)
			similarity = 1.0 / (1.0 + distance)
		case "dot":
			distance = -dotProduct(queryEmbedding, embedding)
			similarity = -distance
		default:
			similarity = cosineSimilarity(queryEmbedding, embedding)
			distance = 1.0 - similarity
		}

		distances = append(distances, SearchResult{
			ID:         id,
			Distance:   distance,
			Similarity: similarity,
		})
	}

	// Sort by distance (ascending) and take top-k
	// Simple bubble sort for k smallest (in production, use better sorting)
	for i := 0; i < k && i < len(distances); i++ {
		for j := i + 1; j < len(distances); j++ {
			if distances[j].Distance < distances[i].Distance {
				distances[i], distances[j] = distances[j], distances[i]
			}
		}
	}

	return distances[:k], nil
}

// Clear removes all embeddings
func (sfe *SimpleFAISSEngine) Clear() error {
	sfe.embeddings = make(map[string][]float32)
	return nil
}

// Matcher performs similarity matching for cases
type Matcher struct {
	searchEngine SearchEngine
	similarityThreshold float32
}

// NewMatcher creates a new matcher
func NewMatcher(searchEngine SearchEngine, similarityThreshold float32) *Matcher {
	return &Matcher{
		searchEngine:        searchEngine,
		similarityThreshold: similarityThreshold,
	}
}

// MatchSegmentToAssets finds matching assets for a segment
func (m *Matcher) MatchSegmentToAssets(segment *types.Segment, assets []*types.Asset, topK int) ([]*types.MatchResult, error) {
	if len(segment.Embeddings) == 0 {
		return nil, fmt.Errorf("segment has no embeddings")
	}

	// Clear and index all assets
	m.searchEngine.Clear()
	for _, asset := range assets {
		if len(asset.Embeddings) > 0 {
			assetKey := fmt.Sprintf("asset_%s", asset.ID)
			m.searchEngine.Index(assetKey, asset.Embeddings)
		}
	}

	// Search for similar assets
	results, err := m.searchEngine.Search(segment.Embeddings, topK)
	if err != nil {
		return nil, err
	}

	// Convert to match results, filtering by threshold
	matches := make([]*types.MatchResult, 0)
	for _, result := range results {
		if result.Similarity >= m.similarityThreshold {
			match := &types.MatchResult{
				AssetID:     extractAssetID(result.ID),
				SegmentID:   segment.ID,
				CandidateID: segment.CandidateID,
				Similarity:  result.Similarity,
				Distance:    result.Distance,
				Confidence:  result.Similarity, // Simplified confidence
				MatchedAt:   time.Now(),
				TamperingSignals: make(map[string]interface{}),
			}
			matches = append(matches, match)
		}
	}

	return matches, nil
}

// Utility functions

// cosineSimilarity computes cosine similarity between two embeddings
func cosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}

	dotProd := float64(0)
	normA := float64(0)
	normB := float64(0)

	for i := range a {
		dotProd += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return float32(dotProd / (math.Sqrt(normA) * math.Sqrt(normB)))
}

// euclideanDistance computes Euclidean distance between two embeddings
func euclideanDistance(a, b []float32) float32 {
	if len(a) != len(b) {
		return math.MaxFloat32
	}

	sum := float64(0)
	for i := range a {
		diff := float64(a[i]) - float64(b[i])
		sum += diff * diff
	}

	return float32(math.Sqrt(sum))
}

// dotProduct computes dot product of two embeddings
func dotProduct(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}

	sum := float32(0)
	for i := range a {
		sum += a[i] * b[i]
	}

	return sum
}

// extractAssetID extracts asset ID from search result ID
func extractAssetID(resultID string) string {
	// Assumes format "asset_{id}"
	if len(resultID) > 6 {
		return resultID[6:] // Skip "asset_" prefix
	}
	return resultID
}
