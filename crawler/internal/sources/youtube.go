package sources

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/deeptrack/crawler/internal/types"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

// YouTubeSource implements Source for YouTube
type YouTubeSource struct {
	apiKey     string
	ytdlpPath  string
	maxResults int64
	service    *youtube.Service
}

// NewYouTubeSource creates a new YouTube source
func NewYouTubeSource(apiKey, ytdlpPath string, maxResults int) (*YouTubeSource, error) {
	ctx := context.Background()
	service, err := youtube.NewService(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %w", err)
	}

	return &YouTubeSource{
		apiKey:     apiKey,
		ytdlpPath:  ytdlpPath,
		maxResults: int64(maxResults),
		service:    service,
	}, nil
}

// Name returns the source name
func (ys *YouTubeSource) Name() string {
	return "youtube"
}

// Search queries YouTube for videos matching the query
func (ys *YouTubeSource) Search(ctx context.Context, query string, maxResults int) ([]*types.Candidate, error) {
	if maxResults > int(ys.maxResults) {
		maxResults = int(ys.maxResults)
	}

	call := ys.service.Search.List([]string{"snippet"}).
		Q(query).
		MaxResults(int64(maxResults)).
		Type("video").
		Order("relevance")

	results, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("YouTube search failed: %w", err)
	}

	candidates := make([]*types.Candidate, 0, len(results.Items))
	for _, item := range results.Items {
		if item.Id.VideoId == "" {
			continue
		}

		candidate := &types.Candidate{
			ID:          item.Id.VideoId,
			Platform:    "youtube",
			URL:         fmt.Sprintf("https://www.youtube.com/watch?v=%s", item.Id.VideoId),
			Title:       item.Snippet.Title,
			Channel:     item.Snippet.ChannelTitle,
			ChannelID:   item.Snippet.ChannelId,
			Description: item.Snippet.Description,
			FetchedAt:   time.Now(),
		}
		candidates = append(candidates, candidate)
	}

	return candidates, nil
}

// GetDetails fetches full details for a YouTube video
func (ys *YouTubeSource) GetDetails(ctx context.Context, candidate *types.Candidate) error {
	videoID := candidate.ID
	call := ys.service.Videos.List([]string{"contentDetails", "statistics"}).Id(videoID)

	results, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to get video details: %w", err)
	}

	if len(results.Items) == 0 {
		return fmt.Errorf("video not found: %s", videoID)
	}

	item := results.Items[0]

	// Parse duration
	if item.ContentDetails != nil && item.ContentDetails.Duration != "" {
		// Parse ISO 8601 duration (e.g., PT1H30M20S)
		duration := parseISO8601Duration(item.ContentDetails.Duration)
		candidate.Duration = duration
	}

	// Get view count
	if item.Statistics != nil && item.Statistics.ViewCount > 0 {
		candidate.Views = int64(item.Statistics.ViewCount)
	}

	return nil
}

// DownloadMedia downloads a YouTube video using yt-dlp
func (ys *YouTubeSource) DownloadMedia(ctx context.Context, candidate *types.Candidate, outputPath string) error {
	if ys.ytdlpPath == "" {
		return fmt.Errorf("yt-dlp path not configured")
	}

	cmd := exec.CommandContext(ctx, ys.ytdlpPath, "-f", "best[ext=mp4]", "-o", outputPath, candidate.URL)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("yt-dlp download failed: %w", err)
	}

	candidate.RawPath = outputPath
	return nil
}

// IsOwned checks if the candidate belongs to the owner
func (ys *YouTubeSource) IsOwned(ctx context.Context, candidate *types.Candidate, ownerFilter *types.OwnerFilter) bool {
	if ownerFilter == nil {
		return false
	}

	// Check channel IDs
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

	// Check channel names (case-insensitive)
	for _, publisher := range ownerFilter.Publishers {
		if strings.EqualFold(candidate.Channel, publisher) {
			return true
		}
	}

	return false
}

// parseISO8601Duration parses ISO 8601 duration format (e.g., PT1H30M20S)
// Returns duration in seconds
func parseISO8601Duration(duration string) int {
	// Simple parser for common cases
	total := 0

	// Remove PT prefix
	duration = strings.TrimPrefix(duration, "PT")

	parts := strings.FieldsFunc(duration, func(r rune) bool {
		return r == 'H' || r == 'M' || r == 'S'
	})

	labels := strings.FieldsFunc(duration, func(r rune) bool {
		return r >= '0' && r <= '9' && r != '.'
	})

	for i, part := range parts {
		if part == "" {
			continue
		}
		var val int
		fmt.Sscanf(part, "%d", &val)

		if i < len(labels) {
			label := labels[i]
			if strings.Contains(label, "H") {
				total += val * 3600
			} else if strings.Contains(label, "M") {
				total += val * 60
			} else if strings.Contains(label, "S") {
				total += val
			}
		}
	}

	return total
}
