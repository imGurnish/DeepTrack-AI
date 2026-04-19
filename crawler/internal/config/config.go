package config

import (
	"github.com/deeptrack/crawler/internal/types"
)

// Config holds application configuration
type Config struct {
	YouTube      YouTubeConfig     `yaml:"youtube"`
	Twitter      TwitterConfig     `yaml:"twitter"`
	Google       GoogleConfig      `yaml:"google"`
	Processing   ProcessingConfig  `yaml:"processing"`
	Embedding    EmbeddingConfig   `yaml:"embedding"`
	Search       SearchConfig      `yaml:"search"`
	Storage      StorageConfig     `yaml:"storage"`
	OwnerFilters types.OwnerFilter `yaml:"owner_filters"`
}

// YouTubeConfig holds YouTube API credentials and settings
type YouTubeConfig struct {
	APIKey      string   `yaml:"api_key"`
	Enabled     bool     `yaml:"enabled"`
	SearchTerms []string `yaml:"search_terms"`
	MaxResults  int      `yaml:"max_results"`
	RegionCode  string   `yaml:"region_code"`
}

// TwitterConfig holds Twitter/X API credentials and settings
type TwitterConfig struct {
	APIKey      string   `yaml:"api_key"`
	APISecret   string   `yaml:"api_secret"`
	BearerToken string   `yaml:"bearer_token"`
	Enabled     bool     `yaml:"enabled"`
	SearchTerms []string `yaml:"search_terms"`
	MaxResults  int      `yaml:"max_results"`
}

// GoogleConfig holds Google search settings
type GoogleConfig struct {
	APIKey      string   `yaml:"api_key"`
	SearchID    string   `yaml:"search_id"`
	Enabled     bool     `yaml:"enabled"`
	SearchTerms []string `yaml:"search_terms"`
	MaxResults  int      `yaml:"max_results"`
}

// ProcessingConfig holds video processing settings
type ProcessingConfig struct {
	FFmpegPath        string `yaml:"ffmpeg_path"`
	YtDlpPath         string `yaml:"ytdlp_path"`
	SegmentDuration   int    `yaml:"segment_duration"`  // seconds
	FrameSampleRate   int    `yaml:"frame_sample_rate"` // every Nth frame
	MaxConcurrentJobs int    `yaml:"max_concurrent_jobs"`
	WorkDir           string `yaml:"work_dir"`
	StorageDir        string `yaml:"storage_dir"`
}

// EmbeddingConfig holds embedding model settings
type EmbeddingConfig struct {
	Provider  string `yaml:"provider"` // ollama, local
	ModelName string `yaml:"model_name"`
	Dimension int    `yaml:"dimension"`
	BatchSize int    `yaml:"batch_size"`
	OllamaURL string `yaml:"ollama_url"`
}

// SearchConfig holds vector search settings
type SearchConfig struct {
	Provider            string  `yaml:"provider"`             // chroma, faiss
	SimilarityThreshold float32 `yaml:"similarity_threshold"` // 0.0-1.0
	TopK                int     `yaml:"top_k"`
	DistanceMetric      string  `yaml:"distance_metric"` // cosine, euclidean, dot
	ChromaURL           string  `yaml:"chroma_url"`
	ChromaCollection    string  `yaml:"chroma_collection"`
}

// StorageConfig holds storage settings
type StorageConfig struct {
	Provider      string `yaml:"provider"` // gcs, local, s3
	BucketName    string `yaml:"bucket_name"`
	LocalPath     string `yaml:"local_path"`
	GCSProject    string `yaml:"gcs_project"`
	KeepDownloads bool   `yaml:"keep_downloads"`
}
