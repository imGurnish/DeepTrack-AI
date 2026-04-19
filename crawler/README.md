# DeepTrack Crawler Service

AI-powered crawler that discovers unauthorized sports media reuse across social platforms.

## What It Does

1. **Search** social media (YouTube, Twitter, Google) for candidate media
2. **Download** videos using yt-dlp
3. **Extract** segments and frames using ffmpeg
4. **Generate** embeddings for visual content
5. **Match** against reference library using similarity search
6. **Detect** tampering (cropping, logo removal, filters)
7. **Create cases** with evidence for review

## Quick Start

```bash
# Setup
make setup

# Build CLI
make build-cli

# Test YouTube crawl
export YOUTUBE_API_KEY="your-key"
make crawl-youtube

# Process a video
make process-video

# Run server
make build-server
make run-server
```

See [QUICKSTART.md](QUICKSTART.md) for detailed instructions.

## Directory Structure

```
crawler/
├── cmd/
│   ├── crawler/     # CLI tool
│   └── server/      # HTTP server
├── internal/
│   ├── types/       # Data models
│   ├── config/      # Configuration
│   ├── sources/     # YouTube, Twitter, Google crawlers
│   ├── processor/   # Video extraction (ffmpeg)
│   ├── embedding/   # Feature generation
│   ├── search/      # Similarity matching
│   └── hashing/     # Tampering detection
├── config.example.yaml
├── n8n-workflow.json
├── Makefile
├── go.mod
└── [Documentation files]
```

## Core Components

### Sources (`internal/sources/`)
- **YouTubeSource**: YouTube Data API v3
- **TwitterSource**: Twitter API v2
- **GoogleSource**: Google Custom Search

All implement the `Source` interface:
```go
Search(ctx, query, maxResults) → []*Candidate
GetDetails(ctx, candidate) → error
DownloadMedia(ctx, candidate, path) → error
IsOwned(ctx, candidate, ownerFilter) → bool
```

### Processor (`internal/processor/`)
Extracts video segments and frames using ffmpeg:
- 5-second segments
- 1 frame per second sampling
- Normalized image format

### Embedding (`internal/embedding/`)
Generates 512-dimensional feature vectors:
- Supports multiple providers (local, Vertex AI, OpenAI)
- Frame-level embeddings averaged to segment level
- Batch processing capability

### Search (`internal/search/`)
FAISS-like similarity matching:
- Cosine, euclidean, and dot product metrics
- Top-K nearest neighbor search
- Configurable similarity threshold (default: 0.70)

### Hashing (`internal/hashing/`)
Perceptual hashing and tampering detection:
- Crop detection
- Logo removal detection
- Overlay/filter detection

## Data Flow

```
YouTube/Twitter/Google
       ↓
Search & Filter (Owner Content)
       ↓
Download Video
       ↓
Extract Segments (ffmpeg)
       ↓
Generate Embeddings
       ↓
Similarity Search
       ↓
Detect Tampering
       ↓
Create Case (Backend API)
```

## Configuration

Copy and customize `config.example.yaml`:

```yaml
youtube:
  api_key: "your-key"
  max_results: 50
  search_terms:
    - "sports highlights"

processing:
  segment_duration: 5      # seconds
  frame_sample_rate: 1     # every Nth frame
  ffmpeg_path: "ffmpeg"
  ytdlp_path: "yt-dlp"

embedding:
  provider: "local"        # or vertex, openai
  dimension: 512
  
search:
  similarity_threshold: 0.70
  distance_metric: "cosine"

owner_filters:
  channel_ids:
    - "UCofficial123"
  urls:
    - "official-domain.com"
```

See [config.example.yaml](config.example.yaml) for full reference.

## CLI Usage

```bash
# Search YouTube
./crawler crawl --platform youtube --query "highlights" --limit 50

# Process a video
./crawler process --video video.mp4 --output ./segments

# Run similarity search
./crawler search --query-embedding query.json --top-k 10
```

## Server Mode (HTTP API)

```bash
./crawler-server --config config.yaml --port 8080

# Endpoints
POST /health                    # Health check
POST /crawl/youtube            # Search YouTube
POST /crawl/twitter            # Search Twitter
POST /crawl/google             # Search Google
POST /process                  # Extract segments
POST /embed                    # Generate embeddings
POST /search                   # Similarity search
POST /cases                    # Create case
```

## Integration with n8n

Import `n8n-workflow.json` for automated orchestration:

1. **Hourly trigger** → Crawl all platforms
2. **Filter owner content** → Exclude official channels
3. **Download videos** → yt-dlp
4. **Extract segments** → ffmpeg
5. **Generate embeddings** → Model inference
6. **Search & match** → Similarity lookup
7. **Create cases** → Send to backend

See [N8N_WORKFLOW_GUIDE.md](N8N_WORKFLOW_GUIDE.md) for details.

## Documentation

- [QUICKSTART.md](QUICKSTART.md) - Get started in 5 minutes
- [ARCHITECTURE.md](ARCHITECTURE.md) - System design and components
- [INTEGRATION.md](INTEGRATION.md) - Data flow and integration points
- [N8N_WORKFLOW_GUIDE.md](N8N_WORKFLOW_GUIDE.md) - n8n orchestration
- [EXAMPLES.md](EXAMPLES.md) - Real-world usage examples

## Build & Run

### Using Make
```bash
make help              # Show all commands
make build-cli         # Build CLI
make build-server      # Build server
make crawl-youtube     # Test YouTube crawl
make process-video     # Test video processing
make run-server        # Start HTTP server
```

### Manual Build
```bash
# CLI
go build -o crawler ./cmd/crawler
./crawler crawl --platform youtube --query "test" --limit 5

# Server
go build -o crawler-server ./cmd/server
./crawler-server --config config.yaml --port 8080
```

## Prerequisites

- Go 1.23+
- FFmpeg (for video extraction)
- yt-dlp (for YouTube downloads)
- YouTube API key (optional)
- Twitter Bearer Token (optional)

Install dependencies:
```bash
# macOS
brew install ffmpeg
pip install yt-dlp

# Ubuntu
sudo apt-get install ffmpeg python3-pip
pip3 install yt-dlp

# Windows
# Download FFmpeg from https://ffmpeg.org/download.html
# Install yt-dlp: pip install yt-dlp
```

## Error Handling

The crawler gracefully handles:
- API failures with retry logic
- Download errors (skips and continues)
- Processing errors (logs and skips)
- Embedding failures (uses fallback)
- Search timeouts (returns partial results)

## Performance

- YouTube crawl (50 results): ~2-5 seconds
- Video download (1 min): ~10-30 seconds
- Segment extraction (1 min): ~5-10 seconds
- Embedding generation (30 frames): ~1-5 seconds
- Similarity search (1000 assets): ~100-500 ms

Parallelization with n8n:
- Process multiple videos simultaneously
- Batch embed frames
- Run searches in parallel

## Next Steps

1. Set up API keys (YouTube, Twitter)
2. Configure `config.yaml` with your settings
3. Test with `make crawl-youtube`
4. Set up n8n workflow for automation
5. Connect to backend API for case management
6. Monitor results and adjust thresholds

## Troubleshooting

**FFmpeg not found**
```bash
export FFMPEG_PATH=$(which ffmpeg)
```

**yt-dlp errors**
```bash
# Update yt-dlp
pip install --upgrade yt-dlp

# Test download
yt-dlp -f best[ext=mp4] "https://youtube.com/watch?v=xxx"
```

**API rate limits**
```yaml
# Reduce results per crawl in config.yaml
youtube:
  max_results: 10
```

See [QUICKSTART.md](QUICKSTART.md#troubleshooting) for more.

## Architecture Overview

The crawler follows a modular pipeline architecture:

```
Sources (Crawlers)
    ↓
Processor (ffmpeg extraction)
    ↓
Embedding Service
    ↓
Search Engine
    ↓
HTTP Server / CLI
```

Each component is independently testable and replaceable. See [ARCHITECTURE.md](ARCHITECTURE.md) for full technical details.

## Integration Points

**Input**: Original assets (from backend) → Stored with embeddings

**Output**: Match cases (to backend) → Include evidence and signals

**External**: YouTube, Twitter APIs; Google Search; ffmpeg; yt-dlp

See [INTEGRATION.md](INTEGRATION.md) for details.

## License & Attribution

Part of the DeepTrack AI project for sports media protection.
