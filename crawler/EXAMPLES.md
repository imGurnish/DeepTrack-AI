# Usage Examples

## Setup and Prerequisites

```bash
# Install dependencies
make setup

# Copy example config
cp config.example.yaml config.yaml

# Edit config with your API keys
nano config.yaml

# Set environment variables
export YOUTUBE_API_KEY="your-key"
export TWITTER_BEARER_TOKEN="your-token"
export FFMPEG_PATH=$(which ffmpeg)
export YTDLP_PATH=$(which yt-dlp)
```

---

## Example 1: Search YouTube for Sports Content

**Scenario**: Find unauthorized uploads of official sports highlights

```bash
# Build
make build-cli

# Run crawl
./crawler crawl \
  --platform youtube \
  --query "NBA Finals Game 7 Highlights" \
  --limit 30

# Output:
# [1] NBA Finals 2026 Game 7 Full Highlights (https://youtube.com/watch?v=abc123)
#     Channel: Sports Daily
#     Views: 150000
#
# [2] Finals Highlights - Best Plays (https://youtube.com/watch?v=def456)
#     Channel: Highlights Channel
#     Views: 75000
# ...
```

---

## Example 2: Process and Embed a Downloaded Video

**Scenario**: Extract clips from a candidate video and generate embeddings

```bash
# Assume you have downloaded a video
ls -lh /tmp/video.mp4
# -rw-r--r-- 1 user group 450M video.mp4

# Process the video
./crawler process \
  --video /tmp/video.mp4 \
  --output ./processed_segments

# Processing:
# Extracting segments...
# Extracted 180 segments (5 seconds each)
# Generating embeddings...
# ✓ Segment 1 embedded (5 frames)
# ✓ Segment 2 embedded (5 frames)
# ...
# ✓ Segment 180 embedded (5 frames)
#
# Processing complete!
# Segments stored in: ./processed_segments

# Check results
ls -la ./processed_segments/
# segment_uuid-1/
#   frame_0001.jpg
#   frame_0002.jpg
#   ...
# segment_uuid-2/
#   ...
```

---

## Example 3: Run the HTTP Server

**Scenario**: Start the crawler server for use by n8n or backend services

```bash
# Build
make build-server

# Start server
./crawler-server --config config.yaml --port 8080

# Output:
# Starting DeepTrack Crawler Server
# Config: config.yaml
# Port: 8080
# Listening on :8080

# In another terminal, test endpoints

# Health check
curl http://localhost:8080/health
# Response: {"status": "ok"}

# Search YouTube
curl -X POST http://localhost:8080/crawl/youtube \
  -d "query=sports highlights&limit=5"
# Response: [ { "id": "...", "title": "...", ... } ]

# Process a video
curl -X POST http://localhost:8080/process \
  -d "videoPath=/path/to/video.mp4&outputDir=./segments"
# Response: { "segment_count": 30, "segments": [...] }
```

---

## Example 4: Full Workflow with n8n

**Scenario**: Automated hourly monitoring across multiple platforms

**Setup**:
1. Import `n8n-workflow.json` into n8n
2. Configure n8n env variables:
   ```
   YOUTUBE_API_KEY = "your-key"
   CRAWLER_URL = "http://localhost:8080"
   BACKEND_URL = "http://localhost:3000"
   ```
3. Deploy server: `./crawler-server --config config.yaml`
4. Activate workflow

**Result**: Every hour, n8n:
- Crawls YouTube for "sports highlights" (top 50)
- Filters out official channels
- Downloads videos with yt-dlp
- Processes into segments
- Generates embeddings
- Searches for matches against reference library
- Creates cases for matches > 70% similarity
- Sends notifications for high-confidence matches

**Monitoring**:
```bash
# Watch n8n execution logs
curl http://localhost:5678/api/executions?limit=20

# Query backend for recent cases
curl http://localhost:3000/cases?limit=50&status=new

# Check crawler logs
tail -f /var/log/crawler.log
```

---

## Example 5: Detect Modified Content (Cropped, Logo Removed)

**Scenario**: Find a video where the logo has been removed or content cropped

```bash
# 1. Process the unauthorized video
./crawler process \
  --video unauthorized.mp4 \
  --output ./unauthorized_segments

# 2. Start server in background
./crawler-server --config config.yaml --port 8080 &

# 3. Generate embeddings for segments
for segment in ./unauthorized_segments/segment_*/; do
  curl -X POST http://localhost:8080/embed \
    -d "segmentId=$(basename $segment)"
done

# 4. Run similarity search
curl -X POST http://localhost:8080/search \
  -d "embedding=[...]&topK=10"

# Result:
# {
#   "matches": [
#     {
#       "asset_id": "original_123",
#       "similarity": 0.78,
#       "confidence": 0.78,
#       "tampering_signals": {
#         "cropped": true,
#         "logo_removed": true,
#         "filter_applied": false
#       }
#     }
#   ]
# }

# 5. Create case for review
curl -X POST http://localhost:3000/cases \
  -H "Content-Type: application/json" \
  -d '{
    "candidate_id": "unauthorized_123",
    "asset_id": "original_123",
    "similarity": 0.78,
    "tampering_signals": {
      "cropped": true,
      "logo_removed": true
    },
    "status": "needs_review"
  }'
```

---

## Example 6: Batch Processing Multiple Videos

**Scenario**: Process 10 videos overnight and find all matches

```bash
# Create a batch script
cat > batch_process.sh << 'EOF'
#!/bin/bash

VIDEOS_DIR="./videos"
OUTPUT_DIR="./results"

mkdir -p "$OUTPUT_DIR"

for video in $VIDEOS_DIR/*.mp4; do
    echo "Processing: $video"
    
    VIDEO_NAME=$(basename "$video" .mp4)
    
    # Process video
    ./crawler process \
      --video "$video" \
      --output "$OUTPUT_DIR/$VIDEO_NAME"
    
    # Generate embeddings
    for segment_dir in "$OUTPUT_DIR/$VIDEO_NAME"/segment_*/; do
        SEGMENT_ID=$(basename "$segment_dir")
        echo "Embedding: $SEGMENT_ID"
        
        curl -X POST http://localhost:8080/embed \
          -d "segmentId=$SEGMENT_ID"
    done
    
    echo "✓ Completed: $VIDEO_NAME"
done

echo "✓ All videos processed!"
EOF

chmod +x batch_process.sh

# Start server first
./crawler-server --config config.yaml --port 8080 &

# Run batch
./batch_process.sh

# Results in ./results/
# results/
#   video_1/
#     segment_1/frames_*.jpg
#     segment_2/frames_*.jpg
#     ...
#   video_2/
#     ...
```

---

## Example 7: Configuration with Owner Filters

**Scenario**: Exclude official channels to focus only on unauthorized uploads

```yaml
# config.yaml
youtube:
  api_key: "your-key"
  enabled: true
  search_terms:
    - "NBA highlights"
    - "Champions League goals"
  max_results: 100

owner_filters:
  channel_ids:
    - "UCEgdi0XIXXVWXOWT4YKPVAA"  # Official NBA
    - "UCWOA1ZGywLbqTmsjU2CmGDg"  # Official Champions League
  urls:
    - "nba.com"
    - "uefa.com"
  publishers:
    - "NBA"
    - "UEFA"
```

When crawling:
```bash
./crawler crawl --platform youtube --query "NBA highlights" --limit 50

# Returns 50 results, but filters to only non-official channels
# Result: 45 candidates (5 filtered as official)
```

---

## Example 8: Monitor for Specific Events

**Scenario**: Real-time monitoring during a major sports event

```bash
# During World Cup Finals

# Edit config to focus on World Cup
# config.yaml:
# youtube:
#   search_terms:
#     - "World Cup Final 2026"
#     - "World Cup Finals Goals"
#     - "Argentina vs France Final"

# Increase crawl frequency
# Set n8n schedule to every 10 minutes

# The crawler will:
# 1. Search for new World Cup uploads
# 2. Filter out official channels
# 3. Process and embed segments
# 4. Match against official broadcast
# 5. Flag unauthorized streams/replays
# 6. Create cases with high confidence

# Check results
curl http://localhost:3000/cases?event=world_cup_final | jq '.'
```

---

## Example 9: Integration with Vertex AI Matching Engine

**Future Enhancement**: Replace local FAISS with managed Vertex service

```bash
# config.yaml
embedding:
  provider: "vertex"
  model_name: "multimodalembedding@001"
  dimension: 1408
  vertex_project: "my-gcp-project"
  vertex_region: "us-central1"

search:
  provider: "vertex"
  similarity_threshold: 0.75
```

The crawler will:
1. Use Vertex AI for embedding generation (more accurate)
2. Use Vertex Matching Engine for vector search (faster, scalable)
3. Maintain the same API interface

---

## Example 10: Troubleshooting Common Issues

### Issue: Video download fails

```bash
# Check yt-dlp is installed
which yt-dlp
# /usr/bin/yt-dlp

# Test direct download
yt-dlp -f best[ext=mp4] -o "test.mp4" "https://youtube.com/watch?v=xxx"

# Check in crawler config
export YTDLP_PATH="/usr/bin/yt-dlp"

# Try again
./crawler process --video test.mp4 --output ./test_output
```

### Issue: FFmpeg not found

```bash
# Install FFmpeg
# macOS
brew install ffmpeg

# Linux
sudo apt-get install ffmpeg

# Verify
ffmpeg -version

# Export path
export FFMPEG_PATH=$(which ffmpeg)
```

### Issue: API rate limits

```bash
# Reduce max_results per crawl
# config.yaml
youtube:
  max_results: 10  # Instead of 100

# Add delays in n8n workflow
# Between YouTube and Twitter crawls: 5 second delay
```

### Issue: Out of disk space

```bash
# Clean old segments
rm -rf ./segments/*
rm -rf ./work/*

# Check available space
du -sh ./
df -h

# Configure cleanup
# config.yaml
storage:
  keep_downloads: false  # Delete after processing
```

---

## CLI Command Reference

```bash
# Help
./crawler --help
./crawler crawl --help
./crawler process --help
./crawler search --help

# Crawl
./crawler crawl \
  --platform youtube \
  --query "highlights" \
  --limit 50

# Process
./crawler process \
  --video /path/to/video.mp4 \
  --output ./segments

# Search
./crawler search \
  --query-embedding query.json \
  --top-k 10
```

---

## Next Steps

1. **Test with real API keys**: Get YouTube API key and test crawling
2. **Download sample videos**: Use yt-dlp to get test content
3. **Set up n8n workflow**: Import JSON and configure
4. **Connect to backend**: Point to backend API for case creation
5. **Monitor results**: Check dashboard for matches
6. **Iterate on thresholds**: Adjust similarity_threshold based on results
