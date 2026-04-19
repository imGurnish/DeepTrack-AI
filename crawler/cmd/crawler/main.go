package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/deeptrack/crawler/internal/embedding"
	"github.com/deeptrack/crawler/internal/processor"
	"github.com/deeptrack/crawler/internal/search"
	"github.com/deeptrack/crawler/internal/sources"
	"github.com/deeptrack/crawler/internal/types"
	"github.com/joho/godotenv"
	"github.com/urfave/cli/v2"
)

func main() {
	_ = godotenv.Load()

	app := &cli.App{
		Name:  "crawler",
		Usage: "Crawl social media for unauthorized sports media usage",
		Commands: []*cli.Command{
			{
				Name:  "crawl",
				Usage: "Run a crawl job on specified platforms",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "config",
						Aliases: []string{"c"},
						Usage:   "Path to config file",
						Value:   "config.yaml",
					},
					&cli.StringFlag{
						Name:  "platform",
						Usage: "Platform to crawl (youtube, twitter, google)",
					},
					&cli.StringFlag{
						Name:  "query",
						Usage: "Search query",
					},
					&cli.IntFlag{
						Name:  "limit",
						Usage: "Max results per platform",
						Value: 50,
					},
				},
				Action: crawlCommand,
			},
			{
				Name:  "process",
				Usage: "Process and embed a video candidate",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "video",
						Usage:    "Path to video file",
						Required: true,
					},
					&cli.StringFlag{
						Name:  "output",
						Usage: "Output directory for segments",
						Value: "./segments",
					},
				},
				Action: processCommand,
			},
			{
				Name:  "search",
				Usage: "Search for similar matches",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "query-embedding",
						Usage: "Path to query embedding file",
					},
					&cli.IntFlag{
						Name:  "top-k",
						Usage: "Return top K results",
						Value: 10,
					},
				},
				Action: searchCommand,
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

// crawlCommand executes a crawl job
func crawlCommand(c *cli.Context) error {
	ctx := context.Background()

	// Parse arguments
	platform := c.String("platform")
	query := c.String("query")
	limit := c.Int("limit")

	if platform == "" || query == "" {
		return fmt.Errorf("--platform and --query are required")
	}

	fmt.Printf("Crawling %s for: %s (limit: %d)\n", platform, query, limit)

	// Initialize source based on platform
	// For now, just show the flow - real implementation would use actual APIs
	var source sources.Source
	var err error

	switch platform {
	case "youtube":
		apiKey := os.Getenv("YOUTUBE_API_KEY")
		if apiKey == "" {
			return fmt.Errorf("YOUTUBE_API_KEY environment variable not set")
		}
		ytdlpPath := os.Getenv("YTDLP_PATH")
		if ytdlpPath == "" {
			ytdlpPath = "yt-dlp"
		}
		source, err = sources.NewYouTubeSource(apiKey, ytdlpPath, limit)
		if err != nil {
			return fmt.Errorf("failed to create YouTube source: %w", err)
		}

	case "twitter":
		bearerToken := os.Getenv("TWITTER_BEARER_TOKEN")
		if bearerToken == "" {
			return fmt.Errorf("TWITTER_BEARER_TOKEN environment variable not set")
		}
		source = sources.NewTwitterSource(bearerToken, limit)

	case "google":
		source = sources.NewGoogleSource(limit)

	default:
		return fmt.Errorf("unknown platform: %s", platform)
	}

	// Search for candidates
	fmt.Println("Searching for candidates...")
	candidates, err := source.Search(ctx, query, limit)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	fmt.Printf("Found %d candidates\n", len(candidates))

	// Get details for each candidate
	for i, candidate := range candidates {
		fmt.Printf("\n[%d] %s (%s)\n", i+1, candidate.Title, candidate.URL)
		fmt.Printf("    Channel: %s\n", candidate.Channel)
		fmt.Printf("    Views: %d\n", candidate.Views)

		if err := source.GetDetails(ctx, candidate); err != nil {
			fmt.Printf("    Error getting details: %v\n", err)
			continue
		}

		fmt.Printf("    Duration: %d seconds\n", candidate.Duration)
	}

	return nil
}

// processCommand processes a video and generates segments with embeddings
func processCommand(c *cli.Context) error {
	ctx := context.Background()

	videoPath := c.String("video")
	outputDir := c.String("output")

	// Check if video exists
	if _, err := os.Stat(videoPath); err != nil {
		return fmt.Errorf("video file not found: %s", videoPath)
	}

	// Create output directory
	os.MkdirAll(outputDir, 0755)

	fmt.Printf("Processing video: %s\n", videoPath)
	fmt.Printf("Output directory: %s\n", outputDir)

	// Initialize processor and embedding service
	ffmpegPath := os.Getenv("FFMPEG_PATH")
	if ffmpegPath == "" {
		ffmpegPath = "ffmpeg"
	}

	proc := processor.NewProcessor(ffmpegPath, 5, 1, outputDir) // 5-second segments, sample every frame

	// Create a candidate for the video
	candidate := &types.Candidate{
		ID:        "local_video",
		Platform:  "local",
		URL:       videoPath,
		Title:     filepath.Base(videoPath),
		RawPath:   videoPath,
		FetchedAt: time.Now(),
	}

	// Extract segments
	fmt.Println("Extracting segments...")
	segments, err := proc.ExtractSegments(ctx, candidate)
	if err != nil {
		return fmt.Errorf("segment extraction failed: %w", err)
	}

	fmt.Printf("Extracted %d segments\n", len(segments))

	// Generate embeddings
	fmt.Println("Generating embeddings...")
	embeddingService := embedding.NewLocalEmbeddingService("", 512) // 512-dim embeddings
	embedder := embedding.NewSegmentEmbedder(embeddingService, outputDir)

	for i, segment := range segments {
		if err := embedder.EmbedSegment(ctx, segment); err != nil {
			fmt.Printf("Error embedding segment %d: %v\n", i+1, err)
			continue
		}
		fmt.Printf("✓ Segment %d embedded (%d frames)\n", i+1, segment.FrameCount)
	}

	fmt.Println("\nProcessing complete!")
	fmt.Printf("Segments stored in: %s\n", outputDir)

	return nil
}

// searchCommand performs similarity search
func searchCommand(c *cli.Context) error {
	fmt.Println("Similarity search (placeholder)")

	// Create a search engine
	searchEngine := search.NewSimpleFAISSEngine(512, "cosine")
	matcher := search.NewMatcher(searchEngine, 0.7)

	// Index some reference assets
	referenceAssets := []*types.Asset{
		{
			ID:         "asset_1",
			Title:      "Official Clip 1",
			Embeddings: generateRandomEmbedding(512),
		},
		{
			ID:         "asset_2",
			Title:      "Official Clip 2",
			Embeddings: generateRandomEmbedding(512),
		},
	}

	// Create a test segment
	testSegment := &types.Segment{
		ID:          "segment_1",
		CandidateID: "candidate_1",
		Embeddings:  generateRandomEmbedding(512),
	}

	// Perform matching
	fmt.Println("Matching segment to reference assets...")
	matches, err := matcher.MatchSegmentToAssets(testSegment, referenceAssets, 10)
	if err != nil {
		return err
	}

	fmt.Printf("Found %d matches\n", len(matches))
	for i, match := range matches {
		fmt.Printf("[%d] Asset: %s, Similarity: %.4f\n", i+1, match.AssetID, match.Similarity)
	}

	return nil
}

// generateRandomEmbedding creates a test embedding
func generateRandomEmbedding(dimension int) []float32 {
	embedding := make([]float32, dimension)
	for i := 0; i < dimension; i++ {
		embedding[i] = 0.1 // Placeholder
	}
	return embedding
}
