# Quick Start Guide

## Prerequisites

- Go 1.23+
- FFmpeg (for video processing)
- yt-dlp (for YouTube downloads)
- YouTube API key (optional, for YouTube crawling)
- Twitter Bearer Token (optional, for Twitter crawling)

## Installation

```bash
# Clone the repo (if not already)
cd crawler

# Run setup script
chmod +x setup.sh
./setup.sh

# Build the crawler CLI
go build -o crawler ./cmd/crawler

# Build the HTTP server
go build -o crawler-server ./cmd/server
```

## Configuration

Copy and customize the config file:

```bash
cp config.example.yaml config.yaml
# Edit config.yaml with your API keys and preferences
```

## Quick Test: YouTube Crawling

```bash
# Set your YouTube API key
export YOUTUBE_API_KEY="your-key-here"

# Run a simple crawl
./crawler crawl --platform youtube --query "sports highlights" --limit 5

# Output shows:
# - Video titles
# - Channel names
# - View counts
# - URLs
```

## Quick Test: Local Video Processing

```bash
# Assuming you have a video file
./crawler process --video sample.mp4 --output ./segments

# This will:
# 1. Extract 5-second segments
# 2. Extract frames from each segment (1 per second)
# 3. Generate placeholder embeddings
# 4. Store results in ./segments/
```

## Quick Test: Similarity Search

```bash
./crawler search --query-embedding query.json --top-k 10

# This runs a demo similarity search showing:
# - Asset matches
# - Similarity scores
# - Top-K results
```

## Running the HTTP Server

```bash
# Start the server
./crawler-server --config config.yaml --port 8080

# In another terminal, make requests:
curl -X POST http://localhost:8080/health

curl -X POST http://localhost:8080/crawl/youtube \
  -d "query=sports highlights&limit=10"
```

## Workflow Integration (n8n)

1. Import `n8n-workflow.json` into your n8n instance
2. Update the webhook URLs to point to your crawler server
3. Set up schedule (e.g., hourly crawls)
4. Connect downstream to your backend API

## Project Structure

```
crawler/
├── cmd/
│   ├── crawler/      # CLI tool
│   └── server/       # HTTP server
├── internal/
│   ├── types/        # Data models
│   ├── config/       # Configuration
│   ├── sources/      # Platform crawlers
│   ├── processor/    # Video processing
│   ├── embedding/    # Feature extraction
│   ├── search/       # Similarity matching
│   └── hashing/      # Perceptual hashing
├── config.example.yaml
├── n8n-workflow.json
├── INTEGRATION.md
└── go.mod
```

## Troubleshooting

**FFmpeg not found**:
```bash
# macOS
brew install ffmpeg

# Ubuntu
sudo apt-get install ffmpeg

# Windows
# Download from https://ffmpeg.org/download.html
```

**yt-dlp not found**:
```bash
# pip install
pip install yt-dlp

# Or download from https://github.com/yt-dlp/yt-dlp/releases
```

**YouTube API errors**:
- Verify API key is valid
- Check quota at https://console.cloud.google.com/
- Enable YouTube Data API v3 in GCP console

**Video processing errors**:
- Check video file exists and is readable
- Verify FFmpeg is working: `ffmpeg -version`
- Check disk space in work directory

## Next Steps

1. Test with real YouTube API credentials
2. Download and process actual videos
3. Set up embedding service (Vertex AI or local model)
4. Configure vector database (FAISS or Vertex Matching Engine)
5. Connect to backend for case management
6. Set up n8n workflow for continuous monitoring
