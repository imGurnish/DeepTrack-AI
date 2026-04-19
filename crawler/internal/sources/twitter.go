package sources

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/deeptrack/crawler/internal/types"
)

// TwitterSource implements Source for Twitter/X
type TwitterSource struct {
	bearerToken string
	maxResults  int
	apiVersion  string // v2
}

// NewTwitterSource creates a new Twitter source
func NewTwitterSource(bearerToken string, maxResults int) *TwitterSource {
	return &TwitterSource{
		bearerToken: bearerToken,
		maxResults:  maxResults,
		apiVersion:  "v2",
	}
}

// Name returns the source name
func (ts *TwitterSource) Name() string {
	return "twitter"
}

// Search queries Twitter for posts matching the query
func (ts *TwitterSource) Search(ctx context.Context, query string, maxResults int) ([]*types.Candidate, error) {
	if maxResults > ts.maxResults {
		maxResults = ts.maxResults
	}

	// This is a placeholder implementation.
	// In production, use the official Twitter API v2 client.
	// For now, return empty results to show the interface works.

	// Example of what a real implementation would do:
	// 1. Make authenticated request to /tweets/search/recent with query
	// 2. Parse response to find tweets with video attachments
	// 3. Extract video URLs and metadata
	// 4. Return candidates

	return make([]*types.Candidate, 0), nil
}

// GetDetails fetches full details for a Twitter post
func (ts *TwitterSource) GetDetails(ctx context.Context, candidate *types.Candidate) error {
	// Placeholder implementation
	// In production:
	// 1. Fetch tweet details including media information
	// 2. Resolve shortened URLs
	// 3. Get view/engagement counts

	candidate.FetchedAt = time.Now()
	return nil
}

// DownloadMedia downloads a Twitter video
func (ts *TwitterSource) DownloadMedia(ctx context.Context, candidate *types.Candidate, outputPath string) error {
	// Twitter videos are typically embedded. In production:
	// 1. Extract video URL from tweet media
	// 2. Use ffmpeg or yt-dlp to download
	// 3. Store locally

	// For now, return placeholder
	return fmt.Errorf("Twitter video download not yet implemented (requires media extraction)")
}

// IsOwned checks if the candidate belongs to the owner
func (ts *TwitterSource) IsOwned(ctx context.Context, candidate *types.Candidate, ownerFilter *types.OwnerFilter) bool {
	if ownerFilter == nil {
		return false
	}

	// Check channel IDs (Twitter user IDs)
	for _, channelID := range ownerFilter.ChannelIDs {
		if candidate.ChannelID == channelID {
			return true
		}
	}

	// Check URLs
	for _, url := range ownerFilter.URLs {
		if strings.Contains(candidate.URL, url) {
			return true
		}
	}

	// Check handles/usernames
	for _, publisher := range ownerFilter.Publishers {
		if strings.EqualFold(candidate.Channel, publisher) {
			return true
		}
	}

	return false
}
