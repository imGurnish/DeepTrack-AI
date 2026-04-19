# Crawler System Architecture

## Complete Component Map

```
DeepTrack Crawler
├── Entry Points
│   ├── cmd/crawler/main.go          - CLI tool for manual operations
│   └── cmd/server/main.go           - HTTP server for orchestration
│
├── Core Packages
│   ├── internal/types/              - Data models
│   │   └── types.go                - Asset, Candidate, Segment, Match, etc.
│   │
│   ├── internal/config/             - Configuration management
│   │   └── config.go               - Config structs for all services
│   │
│   ├── internal/sources/            - Platform-specific crawlers
│   │   ├── source.go               - Source interface definition
│   │   ├── youtube.go              - YouTube Data API v3 implementation
│   │   ├── twitter.go              - Twitter/X API v2 implementation
│   │   └── google.go               - Google search implementation
│   │
│   ├── internal/processor/          - Video processing
│   │   └── processor.go            - ffmpeg-based extraction
│   │
│   ├── internal/embedding/          - Feature generation
│   │   └── embedding.go            - Embedding service & aggregation
│   │
│   ├── internal/search/             - Similarity matching
│   │   └── search.go               - FAISS-like search engine & matcher
│   │
│   └── internal/hashing/            - Perceptual hashing
│       └── hashing.go              - Hash generation & tampering detection
│
└── Configuration & Orchestration
    ├── config.example.yaml          - Configuration template
    ├── n8n-workflow.json           - n8n orchestration workflow
    ├── N8N_WORKFLOW_GUIDE.md       - Detailed n8n integration guide
    ├── Makefile                     - Build and run commands
    ├── setup.sh                     - Development setup script
    ├── go.mod                       - Go module definition
    └── INTEGRATION.md               - Architecture and data flow docs
```

## Package Responsibilities

### `types.go`
Core data models that flow through the pipeline:
- `Asset` - Original reference media
- `Candidate` - Externally discovered media
- `Segment` - Extracted video segments with frames
- `MatchResult` - Similarity search results
- `CrawlJob` - Crawler task definition
- `OwnerFilter` - Rules to exclude official content

### `config.go`
Configuration structure for all services:
- YouTube, Twitter, Google API settings
- Processing parameters (segment duration, frame rate)
- Embedding model configuration
- Search engine settings (similarity threshold, distance metric)
- Storage backend selection (local, GCS, S3)

### `sources/*`
Platform-specific implementations of the `Source` interface:

**YouTubeSource**:
- Uses Google Cloud YouTube Data API v3
- Methods: `Search()`, `GetDetails()`, `DownloadMedia()`, `IsOwned()`
- Downloads via yt-dlp

**TwitterSource**:
- Uses Twitter API v2 (placeholder in prototype)
- Extracts video metadata from tweets
- Filters out owner accounts

**GoogleSource**:
- Google Custom Search API integration (placeholder)
- Returns image/video search results

### `processor.go`
Video extraction and normalization:
- `ExtractSegments()` - Splits video into fixed-duration chunks
- `ExtractFrames()` - Samples frames using ffmpeg
- `getVideoDuration()` - Queries video duration
- `NormalizeImage()` - Standardizes image format/size

### `embedding.go`
Feature vector generation:
- `EmbeddingService` interface - Abstraction for different providers
- `SegmentEmbedder` - Aggregates frame embeddings
- `LocalEmbeddingService` - Placeholder implementation
- Methods: `Embed()`, `EmbedBatch()`, averaging

### `search.go`
Similarity matching engine:
- `SearchEngine` interface - FAISS-like abstraction
- `SimpleFAISSEngine` - In-memory vector index
- `Matcher` - Orchestrates matching logic
- Similarity metrics: cosine, euclidean, dot product

### `hashing.go`
Content fingerprinting and tampering detection:
- `PerceptualHasher` - Hash generation
- `TamperDetector` - Detects modifications
- Methods: crop detection, logo removal, overlay detection

## Data Flow Diagram

```
START
  │
  ▼
┌──────────────────────────────────────────┐
│ 1. CRAWL (sources/*)                     │
│ - Search YouTube/Twitter/Google          │
│ - Get candidate URLs & metadata          │
│ - Filter owner channels                  │
│ OUTPUT: []*Candidate                     │
└──────────────────────────────────────────┘
  │
  ▼
┌──────────────────────────────────────────┐
│ 2. DOWNLOAD (processor.go)               │
│ - Use yt-dlp to fetch video              │
│ - Store locally in ./storage             │
│ OUTPUT: Candidate.RawPath                │
└──────────────────────────────────────────┘
  │
  ▼
┌──────────────────────────────────────────┐
│ 3. EXTRACT (processor.go)                │
│ - Run ffmpeg to extract frames           │
│ - Split into 5-sec segments              │
│ - Sample 1 frame/sec                     │
│ OUTPUT: []*Segment                       │
└──────────────────────────────────────────┘
  │
  ▼
┌──────────────────────────────────────────┐
│ 4. EMBED (embedding.go)                  │
│ - Load frames from segment               │
│ - Generate 512-dim embeddings            │
│ - Average across frames                  │
│ OUTPUT: Segment.Embeddings               │
└──────────────────────────────────────────┘
  │
  ▼
┌──────────────────────────────────────────┐
│ 5. SEARCH (search.go)                    │
│ - Index reference assets                 │
│ - Find top-K nearest neighbors           │
│ - Compute similarity scores              │
│ - Filter by threshold (0.70)             │
│ OUTPUT: []*MatchResult                   │
└──────────────────────────────────────────┘
  │
  ▼
┌──────────────────────────────────────────┐
│ 6. DETECT TAMPERING (hashing.go)         │
│ - Compare crops, aspect ratios           │
│ - Detect logo removal                    │
│ - Detect overlays/filters                │
│ OUTPUT: MatchResult.TamperingSignals     │
└──────────────────────────────────────────┘
  │
  ▼
┌──────────────────────────────────────────┐
│ 7. CREATE CASE                           │
│ - Combine match + tampering signals      │
│ - Store evidence artifacts               │
│ - Mark for review                        │
│ OUTPUT: Case object sent to backend      │
└──────────────────────────────────────────┘
  │
  ▼
 END
```

## Execution Patterns

### Pattern 1: CLI (Manual Testing)
```
User Command
   │
   ▼
cmd/crawler/main.go (urfave/cli)
   │
   ├─→ crawl command
   │   └─→ sources.Search()
   │       └─→ YouTube/Twitter/Google
   │
   ├─→ process command
   │   └─→ processor.ExtractSegments()
   │       └─→ ffmpeg
   │
   └─→ search command
       └─→ search.Search()
           └─→ SimpleFAISSEngine
```

### Pattern 2: HTTP Server (n8n Orchestration)
```
n8n Workflow
   │
   ├─→ POST /crawl/youtube
   │   └─→ Server.handleCrawlYouTube()
   │       └─→ YouTubeSource.Search()
   │
   ├─→ POST /process
   │   └─→ Server.handleProcess()
   │       └─→ Processor.ExtractSegments()
   │
   ├─→ POST /embed
   │   └─→ Server.handleEmbed()
   │       └─→ SegmentEmbedder.EmbedSegment()
   │
   └─→ POST /search
       └─→ Server.handleSearch()
           └─→ Matcher.MatchSegmentToAssets()
```

### Pattern 3: Pipeline (Coordinated Workflow)
```
Hourly Trigger (n8n cron)
   │
   ├─→ YouTube Crawl (parallel)
   │   │
   │   ├─→ Process Videos (parallel)
   │   │   │
   │   │   ├─→ Embed Segments (batched)
   │   │   │
   │   │   └─→ Similarity Search (vectorized)
   │   │       │
   │   │       └─→ Create Cases
   │   │
   └─→ Twitter Crawl (parallel)
       └─→ [same as YouTube]
```

## Key Configuration Parameters

```yaml
# Extraction
segment_duration: 5          # seconds per segment
frame_sample_rate: 1         # every Nth frame (1 = all frames)
max_concurrent_jobs: 4       # parallel processing

# Embedding
dimension: 512               # embedding vector size
batch_size: 32              # batch processing for efficiency

# Search
similarity_threshold: 0.70  # minimum match score
top_k: 10                   # return top 10 candidates
distance_metric: "cosine"   # or euclidean, dot

# Storage
keep_downloads: false       # cleanup after processing
storage_dir: "./media"      # where to store videos/segments

# APIs
youtube:
  max_results: 50          # per crawl
  search_terms: [...]      # queries to run

owner_filters:
  channel_ids: [...]       # exclude official channels
  urls: [...]              # exclude by domain
```

## Integration Points

### Upstream (Input)
- **Original Assets**: Ingest official media through backend API
  - Stored in Cloud Storage
  - Embeddings pre-computed and indexed

### Downstream (Output)
- **Match Cases**: Send to backend API at `/cases`
  - Includes similarity score, tampering signals
  - Links to evidence artifacts
  - Routed for human review

### External Services
- **YouTube API**: Search and download videos
- **Twitter API**: Search and extract metadata
- **Google API**: Search images/videos
- **FFmpeg**: Extract frames and transcode
- **yt-dlp**: Download from YouTube (and other platforms)
- **Vertex AI** (production): Embedding generation and vector search

## Performance Characteristics

| Operation | Time | Notes |
|-----------|------|-------|
| YouTube Search (50 results) | 2-5 sec | API call |
| Download 1 min video | 10-30 sec | Bandwidth dependent |
| Extract segments (1 min video) | 5-10 sec | ffmpeg processing |
| Generate embeddings (30 frames) | 1-5 sec | Model inference |
| Similarity search (against 1000 assets) | 100-500 ms | In-memory FAISS |
| Create case | 100-200 ms | Database write |

**Scalability**:
- Parallel crawling: 3-4 platforms simultaneously
- Batch embedding: 32 images per batch
- Vectorized search: Up to 1M assets with Vertex Matching Engine
- n8n orchestration: Unlimited workflow instances

## Error Handling Strategy

```
API Failure (e.g., YouTube API down)
  │
  ├─→ Retry with exponential backoff (3 attempts)
  ├─→ Log error with correlation ID
  ├─→ Trigger alert if persistent
  └─→ Continue with next platform

Video Download Failure
  │
  ├─→ Try alternate quality/format
  ├─→ Skip candidate and continue
  └─→ Log failure reason

Processing Error (e.g., ffmpeg crash)
  │
  ├─→ Clean up partial files
  ├─→ Log stack trace
  └─→ Continue with next video

Embedding Generation Failure
  │
  ├─→ Use fallback/placeholder embedding
  ├─→ Log warning
  └─→ Continue (will reduce match quality)

Search Timeout
  │
  ├─→ Return partial results if available
  ├─→ Fall back to simpler metric
  └─→ Alert ops team
```

## Testing Strategy

```
Unit Tests
├── types: Validation of data models
├── config: Config parsing and validation
├── hashing: Hash generation correctness
├── search: Similarity metrics accuracy
└── embedding: Vector operations

Integration Tests
├── Source integration (YouTube, Twitter APIs)
├── ffmpeg command execution
├── End-to-end pipeline
└── Error recovery

Performance Tests
├── Crawl throughput (candidates/sec)
├── Processing speed (segments/sec)
├── Embedding latency (frames/sec)
└── Search latency (queries/sec)
```

## Production Deployment

### Docker
```dockerfile
FROM golang:1.23 AS builder
WORKDIR /app
COPY go.* .
RUN go mod download
COPY . .
RUN go build -o crawler ./cmd/crawler
RUN go build -o crawler-server ./cmd/server

FROM ubuntu:22.04
RUN apt-get update && apt-get install -y ffmpeg yt-dlp
COPY --from=builder /app/crawler* /app/
COPY config.yaml /app/
WORKDIR /app
CMD ["./crawler-server", "--config", "config.yaml"]
```

### Kubernetes
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: deeptrack-crawler
spec:
  replicas: 3
  selector:
    matchLabels:
      app: crawler
  template:
    metadata:
      labels:
        app: crawler
    spec:
      containers:
      - name: crawler
        image: deeptrack-crawler:latest
        ports:
        - containerPort: 8080
        env:
        - name: YOUTUBE_API_KEY
          valueFrom:
            secretKeyRef:
              name: crawler-secrets
              key: youtube-key
        volumeMounts:
        - name: config
          mountPath: /app/config.yaml
          subPath: config.yaml
```

### GCP Cloud Run
```bash
gcloud run deploy deeptrack-crawler \
  --image gcr.io/project/deeptrack-crawler \
  --memory 2Gi \
  --cpu 2 \
  --timeout 3600 \
  --set-env-vars YOUTUBE_API_KEY=$API_KEY
```

## Monitoring and Observability

### Metrics to Track
- Crawl frequency and success rate
- Candidates discovered per platform
- Processing time per stage
- Embedding generation latency
- Match rate and confidence distribution
- False positive rate
- API rate limit consumption

### Logging Strategy
```go
log.Printf("[CRAWL] YouTube: query=%s, results=%d, filtered=%d", query, total, filtered)
log.Printf("[PROCESS] Video: %s, segments=%d, time=%dms", videoPath, segCount, duration)
log.Printf("[MATCH] Segment: %s, asset=%s, similarity=%.2f, tampering=%v", 
           segID, assetID, similarity, signals)
```

### Alerting
- Crawler failures (retry exhausted)
- API rate limits exceeded
- Processing queue backlogs
- Embedding service unavailable
- High false positive rate
