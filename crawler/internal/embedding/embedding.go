package embedding

import (
	"context"
	"fmt"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"

	"github.com/deeptrack/crawler/internal/types"
)

// EmbeddingService generates embeddings for images/frames
type EmbeddingService interface {
	// Embed generates embeddings for an image file
	Embed(ctx context.Context, imagePath string) ([]float32, error)

	// EmbedBatch generates embeddings for multiple images
	EmbedBatch(ctx context.Context, imagePaths []string) ([][]float32, error)

	// Dimension returns the embedding dimension
	Dimension() int
}

// SegmentEmbedder handles embedding for video segments
type SegmentEmbedder struct {
	embeddingService EmbeddingService
	workDir          string
}

// NewSegmentEmbedder creates a new segment embedder
func NewSegmentEmbedder(embeddingService EmbeddingService, workDir string) *SegmentEmbedder {
	return &SegmentEmbedder{
		embeddingService: embeddingService,
		workDir:          workDir,
	}
}

// EmbedSegment generates embeddings for all frames in a segment
func (se *SegmentEmbedder) EmbedSegment(ctx context.Context, segment *types.Segment) error {
	if segment.StoragePath == "" {
		return fmt.Errorf("segment has no storage path")
	}

	// Read all frame files from the segment directory
	framePaths, err := se.getFrameFiles(segment.StoragePath)
	if err != nil {
		return fmt.Errorf("failed to get frame files: %w", err)
	}

	if len(framePaths) == 0 {
		return fmt.Errorf("no frames found in segment")
	}

	// Generate embeddings for all frames
	embeddings, err := se.embeddingService.EmbedBatch(ctx, framePaths)
	if err != nil {
		return fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// Average embeddings across frames to get segment embedding
	segmentEmbedding := se.averageEmbeddings(embeddings)
	segment.Embeddings = segmentEmbedding

	return nil
}

// EmbedAsset generates embeddings for an asset
func (se *SegmentEmbedder) EmbedAsset(ctx context.Context, asset *types.Asset, imagePath string) error {
	if imagePath == "" {
		return fmt.Errorf("asset has no image path")
	}

	embedding, err := se.embeddingService.Embed(ctx, imagePath)
	if err != nil {
		return fmt.Errorf("failed to generate embedding: %w", err)
	}

	asset.Embeddings = embedding
	return nil
}

// getFrameFiles returns all frame files in a directory
func (se *SegmentEmbedder) getFrameFiles(dirPath string) ([]string, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	paths := make([]string, 0)
	for _, entry := range entries {
		if !entry.IsDir() {
			ext := filepath.Ext(entry.Name())
			if ext == ".jpg" || ext == ".jpeg" || ext == ".png" {
				paths = append(paths, filepath.Join(dirPath, entry.Name()))
			}
		}
	}

	return paths, nil
}

// averageEmbeddings computes the average of multiple embeddings
func (se *SegmentEmbedder) averageEmbeddings(embeddings [][]float32) []float32 {
	if len(embeddings) == 0 {
		return nil
	}

	dimension := len(embeddings[0])
	avgEmbedding := make([]float32, dimension)

	for _, embedding := range embeddings {
		for i := 0; i < dimension; i++ {
			avgEmbedding[i] += embedding[i]
		}
	}

	for i := 0; i < dimension; i++ {
		avgEmbedding[i] /= float32(len(embeddings))
	}

	return avgEmbedding
}

// LocalEmbeddingService is a placeholder for local embedding generation
type LocalEmbeddingService struct {
	modelPath string
	dimension int
}

// NewLocalEmbeddingService creates a local embedding service
func NewLocalEmbeddingService(modelPath string, dimension int) *LocalEmbeddingService {
	return &LocalEmbeddingService{
		modelPath: modelPath,
		dimension: dimension,
	}
}

// Embed generates a local embedding (placeholder)
func (les *LocalEmbeddingService) Embed(ctx context.Context, imagePath string) ([]float32, error) {
	// Placeholder: In production, load the image and pass through a model
	// For now, generate random embeddings for testing

	// Verify image exists
	_, err := os.Stat(imagePath)
	if err != nil {
		return nil, fmt.Errorf("image not found: %w", err)
	}

	// Generate placeholder embedding
	embedding := make([]float32, les.dimension)
	for i := 0; i < les.dimension; i++ {
		embedding[i] = 0.1 // Placeholder value
	}

	return embedding, nil
}

// EmbedBatch generates embeddings for multiple images (placeholder)
func (les *LocalEmbeddingService) EmbedBatch(ctx context.Context, imagePaths []string) ([][]float32, error) {
	embeddings := make([][]float32, len(imagePaths))

	for i, imagePath := range imagePaths {
		emb, err := les.Embed(ctx, imagePath)
		if err != nil {
			return nil, err
		}
		embeddings[i] = emb
	}

	return embeddings, nil
}

// Dimension returns the embedding dimension
func (les *LocalEmbeddingService) Dimension() int {
	return les.dimension
}
