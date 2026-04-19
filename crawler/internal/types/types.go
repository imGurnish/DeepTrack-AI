package types

import "time"

// Asset represents an official reference media item
type Asset struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Publisher string    `json:"publisher"`
	StoragePath string `json:"storage_path"`
	Hash      string    `json:"hash"`
	Embeddings []float32 `json:"embeddings"`
	CreatedAt time.Time `json:"created_at"`
}

// Candidate represents discovered external media
type Candidate struct {
	ID          string    `json:"id"`
	Platform    string    `json:"platform"` // youtube, twitter, google
	URL         string    `json:"url"`
	Title       string    `json:"title"`
	Channel     string    `json:"channel"`
	ChannelID   string    `json:"channel_id"`
	Description string    `json:"description"`
	Duration    int       `json:"duration"` // seconds
	Views       int64     `json:"views"`
	FetchedAt   time.Time `json:"fetched_at"`
	RawPath     string    `json:"raw_path"` // local storage
}

// Segment represents an extracted video segment
type Segment struct {
	ID            string    `json:"id"`
	CandidateID   string    `json:"candidate_id"`
	StartTime     int       `json:"start_time"` // milliseconds
	EndTime       int       `json:"end_time"`
	FrameCount    int       `json:"frame_count"`
	StoragePath   string    `json:"storage_path"`
	Embeddings    []float32 `json:"embeddings"`
	Hash          string    `json:"hash"`
	CreatedAt     time.Time `json:"created_at"`
}

// MatchResult represents a similarity search result
type MatchResult struct {
	AssetID       string    `json:"asset_id"`
	SegmentID     string    `json:"segment_id"`
	CandidateID   string    `json:"candidate_id"`
	Similarity    float32   `json:"similarity"`
	Distance      float32   `json:"distance"`
	Confidence    float32   `json:"confidence"`
	TamperingSignals map[string]interface{} `json:"tampering_signals"`
	MatchedAt     time.Time `json:"matched_at"`
}

// CrawlJob represents a crawl task
type CrawlJob struct {
	ID        string    `json:"id"`
	Platform  string    `json:"platform"`
	Query     string    `json:"query"`
	MaxResults int      `json:"max_results"`
	Status    string    `json:"status"` // pending, running, completed, failed
	CreatedAt time.Time `json:"created_at"`
	StartedAt *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

// OwnerFilter represents rules to filter out owner content
type OwnerFilter struct {
	ChannelIDs []string `json:"channel_ids"`
	URLs       []string `json:"urls"`
	Publishers []string `json:"publishers"`
	Keywords   []string `json:"keywords"` // to exclude from matches
}
