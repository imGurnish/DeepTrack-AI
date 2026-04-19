package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/deeptrack/crawler/internal/config"
	"github.com/deeptrack/crawler/internal/embedding"
	"github.com/deeptrack/crawler/internal/processor"
	"github.com/deeptrack/crawler/internal/search"
	"github.com/deeptrack/crawler/internal/sources"
	"github.com/deeptrack/crawler/internal/types"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	addr := os.Getenv("CRAWLER_SERVER_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	cfg := loadConfigFromEnv()

	server, err := NewServer(cfg)
	if err != nil {
		log.Fatalf("failed to initialize server: %v", err)
	}

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	log.Printf("crawler server listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func loadConfigFromEnv() *config.Config {
	ffmpegPath := getenvWithDefault("FFMPEG_PATH", "ffmpeg")
	ytdlpPath := getenvWithDefault("YTDLP_PATH", "yt-dlp")
	youtubeKey := os.Getenv("YOUTUBE_API_KEY")

	return &config.Config{
		YouTube: config.YouTubeConfig{
			APIKey:     youtubeKey,
			Enabled:    youtubeKey != "",
			MaxResults: getenvIntWithDefault("YOUTUBE_MAX_RESULTS", 50),
		},
		Twitter: config.TwitterConfig{Enabled: false, MaxResults: 50},
		Google:  config.GoogleConfig{Enabled: false, MaxResults: 50},
		Processing: config.ProcessingConfig{
			FFmpegPath:      ffmpegPath,
			YtDlpPath:       ytdlpPath,
			SegmentDuration: 5,
			FrameSampleRate: 1,
			WorkDir:         "./work",
		},
		Embedding: config.EmbeddingConfig{
			Provider:  getenvWithDefault("EMBEDDING_PROVIDER", "ollama"),
			ModelName: getenvWithDefault("EMBEDDING_MODEL", "nomic-embed-text"),
			Dimension: getenvIntWithDefault("EMBEDDING_DIMENSION", 512),
			OllamaURL: getenvWithDefault("OLLAMA_URL", "http://localhost:11434"),
		},
		Search: config.SearchConfig{
			Provider:            getenvWithDefault("SEARCH_PROVIDER", "chroma"),
			SimilarityThreshold: getenvFloat32WithDefault("SIMILARITY_THRESHOLD", 0.7),
			TopK:                getenvIntWithDefault("TOP_K", 10),
			DistanceMetric:      getenvWithDefault("DISTANCE_METRIC", "cosine"),
			ChromaURL:           getenvWithDefault("CHROMA_URL", "http://localhost:8000"),
			ChromaCollection:    getenvWithDefault("CHROMA_COLLECTION", "deeptrack_segments"),
		},
	}
}

func getenvWithDefault(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func getenvIntWithDefault(key string, defaultValue int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return defaultValue
	}
	return parsed
}

func getenvFloat32WithDefault(key string, defaultValue float32) float32 {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	parsed, err := strconv.ParseFloat(v, 32)
	if err != nil {
		return defaultValue
	}
	return float32(parsed)
}

// Server provides HTTP endpoints for the crawler
type Server struct {
	config           *config.Config
	youtubeSource    sources.Source
	twitterSource    sources.Source
	googleSource     sources.Source
	processor        *processor.Processor
	embeddingService embedding.EmbeddingService
	segmentEmbedder  *embedding.SegmentEmbedder
	searchEngine     search.SearchEngine
	matcher          *search.Matcher
}

// NewServer creates a new crawler server
func NewServer(cfg *config.Config) (*Server, error) {
	s := &Server{
		config: cfg,
	}

	// Initialize YouTube source
	if cfg.YouTube.Enabled {
		var err error
		s.youtubeSource, err = sources.NewYouTubeSource(
			cfg.YouTube.APIKey,
			cfg.Processing.YtDlpPath,
			cfg.YouTube.MaxResults,
		)
		if err != nil {
			log.Printf("Warning: Failed to initialize YouTube source: %v\n", err)
		}
	}

	// Initialize Twitter source
	if cfg.Twitter.Enabled {
		s.twitterSource = sources.NewTwitterSource(
			cfg.Twitter.BearerToken,
			cfg.Twitter.MaxResults,
		)
	}

	// Initialize Google source
	if cfg.Google.Enabled {
		s.googleSource = sources.NewGoogleSource(cfg.Google.MaxResults)
	}

	// Initialize processor
	s.processor = processor.NewProcessor(
		cfg.Processing.FFmpegPath,
		cfg.Processing.SegmentDuration,
		cfg.Processing.FrameSampleRate,
		cfg.Processing.WorkDir,
	)

	// Initialize embedding service
	if cfg.Embedding.Provider == "ollama" {
		log.Printf("embedding provider initializing: ollama (model=%s, url=%s)", cfg.Embedding.ModelName, cfg.Embedding.OllamaURL)
		s.embeddingService = embedding.NewOllamaEmbeddingService(cfg.Embedding.OllamaURL, cfg.Embedding.ModelName, cfg.Embedding.Dimension)
	} else {
		s.embeddingService = embedding.NewLocalEmbeddingService("", cfg.Embedding.Dimension)
	}

	// Initialize segment embedder
	s.segmentEmbedder = embedding.NewSegmentEmbedder(s.embeddingService, cfg.Processing.WorkDir)

	// Initialize search engine
	if cfg.Search.Provider == "chroma" {
		chromaEngine, err := search.NewChromaSearchEngine(cfg.Search.ChromaURL, cfg.Search.ChromaCollection, cfg.Search.DistanceMetric)
		if err != nil {
			log.Printf("Warning: failed to initialize chroma search engine, falling back to in-memory engine: %v", err)
			s.searchEngine = search.NewSimpleFAISSEngine(cfg.Embedding.Dimension, cfg.Search.DistanceMetric)
		} else {
			log.Printf("search provider initialized: chroma (url=%s, collection=%s)", cfg.Search.ChromaURL, cfg.Search.ChromaCollection)
			s.searchEngine = chromaEngine
		}
	} else {
		s.searchEngine = search.NewSimpleFAISSEngine(cfg.Embedding.Dimension, cfg.Search.DistanceMetric)
	}

	// Initialize matcher
	s.matcher = search.NewMatcher(s.searchEngine, cfg.Search.SimilarityThreshold)

	return s, nil
}

// RegisterRoutes registers HTTP handlers
func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/crawl/youtube", s.handleCrawlYouTube)
	mux.HandleFunc("/crawl/twitter", s.handleCrawlTwitter)
	mux.HandleFunc("/crawl/google", s.handleCrawlGoogle)
	mux.HandleFunc("/process", s.handleProcess)
	mux.HandleFunc("/embed", s.handleEmbed)
	mux.HandleFunc("/search", s.handleSearch)
	mux.HandleFunc("/cases", s.handleCreateCase)
}

// handleHealth checks server health
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok"}`))
}

// handleCrawlYouTube searches YouTube
func (s *Server) handleCrawlYouTube(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if s.youtubeSource == nil {
		http.Error(w, "YouTube source not enabled", http.StatusServiceUnavailable)
		return
	}

	query := r.FormValue("query")
	if query == "" {
		http.Error(w, "Missing query parameter", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	candidates, err := s.youtubeSource.Search(ctx, query, s.config.YouTube.MaxResults)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Filter out owner content
	filteredCandidates := make([]*types.Candidate, 0)
	for _, candidate := range candidates {
		if !s.youtubeSource.IsOwned(ctx, candidate, &s.config.OwnerFilters) {
			filteredCandidates = append(filteredCandidates, candidate)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"count":      len(filteredCandidates),
		"candidates": filteredCandidates,
	})
}

// handleCrawlTwitter searches Twitter
func (s *Server) handleCrawlTwitter(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if s.twitterSource == nil {
		http.Error(w, "Twitter source not enabled", http.StatusServiceUnavailable)
		return
	}

	query := r.FormValue("query")
	if query == "" {
		http.Error(w, "Missing query parameter", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	candidates, err := s.twitterSource.Search(ctx, query, s.config.Twitter.MaxResults)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"count":      len(candidates),
		"candidates": candidates,
	})
}

// handleCrawlGoogle searches Google
func (s *Server) handleCrawlGoogle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if s.googleSource == nil {
		http.Error(w, "Google source not enabled", http.StatusServiceUnavailable)
		return
	}

	query := r.FormValue("query")
	if query == "" {
		http.Error(w, "Missing query parameter", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	candidates, err := s.googleSource.Search(ctx, query, s.config.Google.MaxResults)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"count":      len(candidates),
		"candidates": candidates,
	})
}

// handleProcess processes a video
func (s *Server) handleProcess(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	videoPath := r.FormValue("videoPath")
	if videoPath == "" {
		http.Error(w, "Missing videoPath parameter", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	candidate := &types.Candidate{
		ID:      "processed_video",
		RawPath: videoPath,
	}

	segments, err := s.processor.ExtractSegments(ctx, candidate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"count":    len(segments),
		"segments": segments,
	})
}

// handleEmbed generates embeddings
func (s *Server) handleEmbed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	segmentID := r.FormValue("segmentID")
	if segmentID == "" {
		http.Error(w, "Missing segmentID parameter", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	// TODO: Load segment and generate embeddings
}

// handleSearch performs similarity search
func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	// TODO: Implement similarity search
}

// handleCreateCase creates a match case
func (s *Server) handleCreateCase(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	// TODO: Create and store match cases
}
