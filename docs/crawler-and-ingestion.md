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
3. yt-dlp or API clients fetch available media and metadata.
4. ffmpeg extracts frames or creates standardized analysis assets.
5. The Go backend receives a job or event with storage references.
6. Downstream matching and tampering checks begin.
