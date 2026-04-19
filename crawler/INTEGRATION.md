# Crawler Integration Guide

## Architecture Overview

The crawler system is built in Go and consists of several key layers:

1. **Sources** - Platform-specific crawlers (YouTube, Twitter, Google)
2. **Processor** - Video extraction and frame sampling with ffmpeg
3. **Embedding** - Feature vector generation
4. **Search** - Similarity matching using FAISS-like algorithms
5. **Server** - HTTP API for orchestration

## Data Flow

```
┌─────────────────────────────────────────────────────────────┐
│ 1. CRAWLING PHASE                                           │
├─────────────────────────────────────────────────────────────┤
│ Search Query → Platform Source → Filter Owner → Candidates │
│ (YouTube/Twitter/Google)                                    │
└──────────────────────────────┬──────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────┐
│ 2. ACQUISITION PHASE                                        │
├─────────────────────────────────────────────────────────────┤
│ Candidate → yt-dlp → Download Video → Local Storage         │
└──────────────────────────────┬──────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────┐
│ 3. EXTRACTION PHASE                                         │
├─────────────────────────────────────────────────────────────┤
│ Video → ffmpeg → Extract Frames → Segment N × M Frames     │
│         (5-sec segments, 1 frame/sec)                       │
└──────────────────────────────┬──────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────┐
│ 4. EMBEDDING PHASE                                          │
├─────────────────────────────────────────────────────────────┤
│ Frames → Model → Embeddings (512-dim) → Average → Vector   │
│         (ResNet, ViT, or custom model)                      │
└──────────────────────────────┬──────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────┐
│ 5. SEARCH PHASE                                             │
├─────────────────────────────────────────────────────────────┤
│ Segment Embedding → FAISS Index → Cosine Similarity         │
│                  → Top-K Matches (threshold: 0.70)          │
└──────────────────────────────┬──────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────┐
│ 6. CASING PHASE                                             │
├─────────────────────────────────────────────────────────────┤
│ Matches → Detect Tampering → Create Cases → Store Evidence │
│         (Crop, Logo Removal, Filters, etc.)                 │
└─────────────────────────────────────────────────────────────┘
```

## Component Details

### Sources Package (`internal/sources/`)

**Purpose**: Query social media platforms for candidate media

**Implementations**:
- `YouTubeSource`: Uses YouTube Data API v3
  - Searches for videos by query
  - Retrieves metadata (duration, views, channel)
  - Downloads with yt-dlp
  
- `TwitterSource`: Uses Twitter API v2
  - Searches for tweets with video attachments (placeholder in prototype)
  - Filters videos from timeline
  
- `GoogleSource`: Google Custom Search API (placeholder)
  - Searches Google Images and Videos
  - Collects URLs and metadata

**Owner Filtering**:
```go
type OwnerFilter struct {
    ChannelIDs []string // YouTube channel IDs to exclude
    URLs       []string // URL patterns to exclude
    Publishers []string // Publisher/handle names to exclude
    Keywords   []string // Keywords indicating official content
}
```

### Processor Package (`internal/processor/`)

**Purpose**: Extract video segments and frames

**Key Functions**:
- `ExtractSegments()`: Splits video into fixed-duration segments
  - Divides video into 5-second chunks (configurable)
  - Stores frames at 1 frame/sec (configurable)
  - Returns array of `Segment` objects

- `ExtractFrames()`: Uses ffmpeg to extract individual frames
  - Command: `ffmpeg -i video.mp4 -ss START -to END -vf fps=1 frame_%d.jpg`
  
- `getVideoDuration()`: Queries video duration
  - Uses ffprobe equivalent

**Configuration**:
```yaml
processing:
  ffmpeg_path: "ffmpeg"
  segment_duration: 5          # seconds per segment
  frame_sample_rate: 1         # every nth frame
  max_concurrent_jobs: 4
```

### Embedding Package (`internal/embedding/`)

**Purpose**: Generate feature vectors for frames

**Components**:
- `EmbeddingService` interface: Abstraction for different embedding providers
  - `Embed()`: Single image → embedding
  - `EmbedBatch()`: Multiple images → embeddings
  - `Dimension()`: Embedding vector size (e.g., 512)

- `SegmentEmbedder`: Aggregates frame embeddings into segment embeddings
  - Loads all frames from segment directory
  - Generates embeddings for each frame
  - Averages embeddings across frames
  - Returns single embedding for the segment

**Implementations** (starter):
- `LocalEmbeddingService`: Placeholder using placeholder values
  - In production: Load pre-trained model (ResNet, ViT, CLIP)
  - Run inference on frames
  - Return normalized embeddings

**Production Integrations**:
```yaml
embedding:
  provider: "vertex"  # or "openai", "local"
  model_name: "resnet50"
  dimension: 512
  batch_size: 32
  vertex_project: "${GCP_PROJECT}"
```

### Search Package (`internal/search/`)

**Purpose**: Find similar embeddings using vector similarity

**Components**:
- `SearchEngine` interface: Abstraction for vector databases
  - `Index()`: Add embedding to index
  - `Search()`: Find top-K nearest neighbors
  - `Clear()`: Reset index

- `SimpleFAISSEngine`: Basic FAISS-like implementation
  - Uses cosine similarity by default
  - Computes distances to all indexed vectors
  - Sorts and returns top-K matches

- `Matcher`: Orchestrates matching against reference assets
  - `MatchSegmentToAssets()`: Compare candidate segment to all reference assets
  - Filters results by similarity threshold
  - Returns `MatchResult` objects with confidence

**Similarity Metrics**:
```go
// Cosine Similarity (default, 0-1 range)
similarity = dot(a, b) / (||a|| * ||b||)

// Euclidean Distance
distance = sqrt(sum((a[i] - b[i])^2))

// Dot Product
score = sum(a[i] * b[i])
```

**Decision Thresholds**:
```
Similarity >= 0.90 → High confidence match (likely exact/direct copy)
Similarity 0.70-0.90 → Medium confidence (likely modified)
Similarity < 0.70 → Low confidence (likely false positive)
```

### HTTP Server (`cmd/server/`)

**Purpose**: Expose crawler operations via REST API

**Endpoints**:
- `POST /crawl/youtube` - Search and fetch YouTube candidates
- `POST /crawl/twitter` - Search and fetch Twitter candidates
- `POST /crawl/google` - Search and fetch Google candidates
- `POST /process` - Extract segments from a video
- `POST /embed` - Generate embeddings for a segment
- `POST /search` - Run similarity search
- `POST /cases` - Create and store match cases

## Usage Patterns

### Pattern 1: CLI-Based Processing

```bash
# Crawl YouTube
./crawler crawl --platform youtube --query "sports highlights" --limit 50

# Process a video locally
./crawler process --video /path/to/video.mp4 --output ./segments

# Search for matches
./crawler search --query-embedding embeddings.json --top-k 10
```

### Pattern 2: HTTP-Based (Server Mode)

```bash
# Start server
./crawler-server --config config.yaml --port 8080

# From another service or n8n:
curl -X POST http://localhost:8080/crawl/youtube \
  -d "query=sports highlights&limit=50"
```

### Pattern 3: n8n Orchestration

The `n8n-workflow.json` file contains a complete workflow:

1. **Schedule Trigger** (hourly)
2. **YouTube Crawl** → Parallel with **Twitter Crawl**
3. **Process Video Segments** (from crawled results)
4. **Generate Embeddings** (for each segment)
5. **Similarity Search** (against reference DB)
6. **Create Cases** (for matches above threshold)

## Integration with Backend

The crawler produces:
- Candidate objects (URLs, metadata)
- Segments with embeddings
- Match results with confidence scores

These should be sent to the **Go backend** for:
- Storage in Firestore
- Case management
- Tampering detection
- Human review workflow
- Enforcement actions

### API Contract

```json
// POST /cases (from crawler → backend)
{
  "asset_id": "asset_123",
  "segment_id": "seg_456",
  "candidate_id": "cand_789",
  "platform": "youtube",
  "source_url": "https://youtube.com/watch?v=...",
  "channel": "Unauthorized Channel",
  "similarity": 0.85,
  "confidence": 0.85,
  "tampering_signals": {
    "cropped": false,
    "logo_removed": false,
    "filter_applied": true
  },
  "evidence": {
    "candidate_image": "gs://bucket/cand_789.jpg",
    "segment_images": ["gs://bucket/seg_456_frame_1.jpg", ...]
  }
}
```

## Configuration

See `config.example.yaml` for full configuration template.

**Key sections**:
- `youtube`, `twitter`, `google`: API credentials and search terms
- `processing`: ffmpeg/yt-dlp settings, segment parameters
- `embedding`: Model and dimension settings
- `search`: Similarity threshold and matching parameters
- `storage`: Where to save media and segments
- `owner_filters`: Channels/URLs to exclude

## Error Handling

The crawler should handle:
- **Download failures**: Retry logic, skip candidate
- **Processing errors**: Log and continue with next video
- **Embedding generation**: Fallback to placeholder
- **Search timeouts**: Return empty results
- **API rate limits**: Exponential backoff, queue management

## Monitoring & Logging

**Key metrics to track**:
- Candidates discovered per platform
- Videos successfully downloaded
- Segments extracted and embedded
- Match rate and confidence distribution
- Processing time per stage
- False positive rate (after manual review)

## Next Steps for Production

1. **Real Embedding Model**: Replace placeholder with actual ML model
   - Download pre-trained model (ResNet, CLIP, etc.)
   - Set up GPU acceleration if needed
   - Test with real sports media samples

2. **Real Embedding Storage**: Replace in-memory index
   - Integrate Vertex AI Matching Engine
   - Or use self-hosted FAISS with persistence

3. **Tampering Detection**: Implement specialized checks
   - Crop detection (compare aspect ratios)
   - Logo removal (object detection)
   - Filter/overlay detection (color histogram analysis)
   - Speed changes (frame timing analysis)

4. **API Integration**: Complete Twitter and Google sources
   - Add authentication handling
   - Implement pagination
   - Add rate limit handling

5. **Persistence**: Store data in Firestore/BigQuery
   - Save candidates and segments
   - Track crawl history
   - Analytics on platform-wise piracy

6. **Performance Optimization**:
   - Batch embedding generation
   - Parallel crawling and processing
   - Caching frequently-searched assets
