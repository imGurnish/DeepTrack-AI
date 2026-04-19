package sources

import (
	"context"
	"github.com/deeptrack/crawler/internal/types"
)

// Source defines the interface for media sources
type Source interface {
	// Search queries the source for matching media
	Search(ctx context.Context, query string, maxResults int) ([]*types.Candidate, error)
	
	// GetDetails fetches full details for a candidate
	GetDetails(ctx context.Context, candidate *types.Candidate) error
	
	// DownloadMedia retrieves and stores the media locally
	DownloadMedia(ctx context.Context, candidate *types.Candidate, outputPath string) error
	
	// IsOwned checks if this candidate belongs to owner
	IsOwned(ctx context.Context, candidate *types.Candidate, ownerFilter *types.OwnerFilter) bool
	
	// Name returns the source name
	Name() string
}
