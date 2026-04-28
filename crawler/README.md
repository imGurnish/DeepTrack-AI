# DeepTrack-AI · Crawler Stack

> n8n-powered crawler workflows that discover candidate media across Google, Telegram, and Instagram — feeding into DeepTrack-AI's matching pipeline.

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                  n8n (Docker :5678)                      │
│                                                         │
│  ┌─────────────────┐  ┌──────────────┐  ┌────────────┐ │
│  │ Google Search    │  │  Telegram    │  │ Instagram  │ │
│  │ Crawler (1h)    │  │  Monitor     │  │ Crawler    │ │
│  │                 │  │  (realtime)  │  │ (6h)       │ │
│  └────────┬────────┘  └──────┬───────┘  └─────┬──────┘ │
│           │                  │                │        │
│           └──────────────────┼────────────────┘        │
│                              │                          │
│                    POST /v1/candidates                  │
└──────────────────────────────┼──────────────────────────┘
                               │
                    ┌──────────▼──────────┐
                    │  Go Backend (:3001) │
                    │  → Firestore        │
                    └─────────────────────┘
```

## Quick Start

### 1. Prerequisites

- [Docker](https://docs.docker.com/get-docker/) and Docker Compose
- Go backend running on `localhost:3001`
- API keys (see below)

### 2. Configure Environment

```bash
cd crawler
cp .env.example .env
# Edit .env with your API keys
```

### 3. Start n8n

```bash
docker compose up -d
```

n8n will be available at **http://localhost:5678**

Default credentials: `admin` / `deeptrack` (change in `.env`)

### 4. Import Workflows

1. Open http://localhost:5678
2. Click **"Add workflow"** → **"Import from File"**
3. Import each JSON file from the `workflows/` directory:
   - `google-search-crawler.json` — Google web + image search
   - `telegram-channel-monitor.json` — Telegram channel monitoring
   - `instagram-keyword-crawler.json` — Instagram via Apify

### 5. Configure Credentials

Each workflow needs credentials set up in n8n:

#### Google Custom Search
1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Enable **Custom Search JSON API**
3. Create an API key under **Credentials**
4. Create a search engine at [Programmable Search](https://programmablesearchengine.google.com/)
5. In n8n, set these as environment variables (Settings → Variables):
   - `GOOGLE_CUSTOM_SEARCH_API_KEY`
   - `GOOGLE_CUSTOM_SEARCH_CX`

#### Telegram Bot
1. Message [@BotFather](https://t.me/BotFather) on Telegram
2. Send `/newbot` and follow prompts to get your API token
3. In n8n, create **Telegram API** credentials with your bot token
4. Add your bot to the channels you want to monitor

#### Instagram (via Apify)
1. Sign up at [Apify](https://apify.com)
2. Get your API token from Settings → Integrations
3. In n8n, set `APIFY_API_TOKEN` as an environment variable

### 6. Activate Workflows

Toggle each imported workflow to **Active** in the n8n UI.

## Workflows

| Workflow | Platform | Trigger | Frequency |
|----------|----------|---------|-----------|
| Google Search Crawler | Google | Schedule | Every 1 hour |
| Telegram Channel Monitor | Telegram | Real-time (message trigger) | Instant |
| Instagram Keyword Crawler | Instagram | Schedule | Every 6 hours |

### Customizing Keywords

Each workflow has a **Set Keywords** (or **Set Hashtags**) code node near the start. Edit the arrays in these nodes to change what the crawler searches for:

```javascript
// Google & Telegram
const keywords = [
  'IPL highlights piracy',
  'cricket live stream reupload',
  // Add your keywords here
];

// Instagram
const hashtags = [
  'iplhighlights',
  'cricketstream',
  // Add your hashtags here
];
```

## Backend API

The crawler POSTs discovered content to the Go backend:

```
POST /v1/candidates
GET  /v1/candidates?platform=google&status=new&limit=20
GET  /v1/candidates/:id
```

### Candidate Payload

```json
{
  "platform": "google",
  "source_url": "https://example.com/pirated-content",
  "media_url": "https://example.com/image.jpg",
  "title": "Pirated IPL Highlights",
  "description": "Unauthorized reupload of...",
  "account": "example.com",
  "keywords": ["IPL highlights piracy"]
}
```

## Managing n8n

```bash
# View logs
docker compose logs -f n8n

# Restart
docker compose restart n8n

# Stop everything
docker compose down

# Stop and remove data
docker compose down -v

# Update n8n to latest
docker compose pull && docker compose up -d
```

## Troubleshooting

| Issue | Solution |
|-------|----------|
| n8n can't reach backend | Use `http://host.docker.internal:3001` (Docker → host) |
| Google API 429 error | Free tier: 100 queries/day. Reduce frequency or upgrade. |
| Telegram bot not receiving | Ensure bot is added to channel as admin |
| Apify actor timeout | Increase Wait node duration or reduce `maxResults` |
| Workflow import fails | Check n8n version ≥ 1.0. Update with `docker compose pull` |
