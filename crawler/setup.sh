#!/bin/bash

# setup.sh - Development environment setup for DeepTrack crawler

set -e

echo "Setting up DeepTrack Crawler development environment..."

# Check for required tools
check_tool() {
    if ! command -v "$1" &> /dev/null; then
        echo "❌ $1 not found. Please install it."
        exit 1
    else
        echo "✓ $1 found"
    fi
}

echo ""
echo "Checking required tools..."
check_tool "go"
check_tool "ffmpeg"
check_tool "git"

# Optional tools
echo ""
echo "Checking optional tools..."
if command -v yt-dlp &> /dev/null; then
    echo "✓ yt-dlp found"
else
    echo "⚠ yt-dlp not found (optional, but recommended for YouTube downloads)"
fi

if command -v docker &> /dev/null; then
    echo "✓ docker found"
else
    echo "⚠ docker not found (optional)"
fi

# Setup Go module
echo ""
echo "Setting up Go module..."
go mod download

# Create directories
echo ""
echo "Creating work directories..."
mkdir -p ./work
mkdir -p ./storage
mkdir -p ./segments

# Setup environment variables
echo ""
echo "Setting up environment variables..."
echo "Create a .env file with:"
echo ""
cat << 'EOF'
export YOUTUBE_API_KEY="your-youtube-api-key"
export TWITTER_API_KEY="your-twitter-api-key"
export TWITTER_API_SECRET="your-twitter-api-secret"
export TWITTER_BEARER_TOKEN="your-twitter-bearer-token"
export GOOGLE_API_KEY="your-google-api-key"
export GOOGLE_SEARCH_ID="your-google-search-id"
export GCP_PROJECT="your-gcp-project"
export FFMPEG_PATH="ffmpeg"
export YTDLP_PATH="yt-dlp"
EOF

echo ""
echo "✅ Setup complete!"
echo ""
echo "Next steps:"
echo "1. Create .env file with your API credentials"
echo "2. Run: source .env"
echo "3. Build: go build -o crawler ./cmd/crawler"
echo "4. Test: ./crawler crawl --platform youtube --query 'test' --limit 5"
