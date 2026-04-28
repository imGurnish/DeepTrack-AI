# Crawler and Ingestion Stack

## Purpose

The crawler stack gathers candidate media from permitted platforms and prepares it for downstream analysis.

## Tools

### n8n

Use n8n for workflow orchestration, scheduling, retries, and lightweight integration logic.

Good uses:

- Scheduled crawl jobs
- Branching based on platform or media type
- Alert routing
- Human-in-the-loop review notifications

n8n runs as a self-hosted Docker container. See `crawler/README.md` for setup.

### yt-dlp

Use yt-dlp for acquisition of supported public video sources where allowed by policy and platform terms.

Good uses:

- Downloading metadata and thumbnails
- Fetching videos for analysis when permitted
- Extracting canonical URLs and upload details

### ffmpeg

Use ffmpeg for media transformation and frame extraction.

Good uses:

- Frame sampling from videos
- Transcoding into analysis-friendly formats
- Duration and keyframe handling
- Normalization of short-form and long-form clips

## Crawl Inputs

- Platform APIs where available and allowed
- Public URLs from search or monitoring rules
- Channel and account watchlists
- Keyword and hashtag triggers

## Active Workflows

### Google Search Crawler

- Runs hourly via n8n Schedule Trigger
- Searches Google Custom Search API for both web and image results
- Configurable keywords in the workflow's Code node
- Requires: `GOOGLE_CUSTOM_SEARCH_API_KEY`, `GOOGLE_CUSTOM_SEARCH_CX`

### Telegram Channel Monitor

- Triggers in real-time via n8n Telegram Trigger
- Monitors channels for media messages matching keywords
- Extracts photo, video, and document file URLs
- Requires: Telegram Bot Token (via @BotFather)

### Instagram Keyword Crawler

- Runs every 6 hours via n8n Schedule Trigger
- Uses Apify's Instagram Hashtag Scraper actor
- Searches by hashtag, extracts post URLs and media
- Requires: `APIFY_API_TOKEN`

## Crawl Outputs

- Media URL
- Original platform identifier
- Account or channel metadata
- Crawl timestamp
- Retrieved media artifact or pointer
- Fetch status and error details

## Acquisition Rules

- Respect platform terms and applicable law
- Prefer official APIs over scraping when available
- Store only the metadata and assets needed for analysis and evidence
- Log source provenance for every collected item

## Ingestion Workflow

1. n8n schedules or receives a trigger.
2. The crawler resolves candidate URLs and metadata.
3. API clients or scraping services fetch available media and metadata.
4. Results are normalised into a common candidate payload.
5. n8n POSTs each candidate to `POST /v1/candidates` on the Go backend.
6. The backend deduplicates by source URL and stores in Firestore.
7. Downstream matching and tampering checks begin.

## Backend Endpoint

```
POST /v1/candidates    — Ingest a new candidate
GET  /v1/candidates    — List candidates (?platform=&status=&limit=)
GET  /v1/candidates/:id — Get a single candidate
```

### Candidate Payload Schema

```json
{
  "platform": "google | telegram | instagram",
  "source_url": "https://...",
  "media_url": "https://...",
  "title": "...",
  "description": "...",
  "account": "...",
  "keywords": ["keyword1", "keyword2"]
}
```

## Adding New Platforms

To add a new platform crawler:

1. Create a new n8n workflow JSON in `crawler/workflows/`
2. Use Schedule Trigger or event-based trigger
3. Extract results into the standard candidate payload format
4. POST to `/v1/candidates` with the platform name
5. Add the platform constant to `internal/domain/candidate.go`
