# n8n Workflow Guide

## Overview

n8n orchestrates the crawler pipeline by:
1. Triggering scheduled crawls
2. Managing retries and error handling
3. Parallelizing platform searches
4. Coordinating video processing and embedding
5. Handling results and creating cases

## Workflow Stages

### Stage 1: Schedule and Trigger

**Trigger Type**: Cron (Scheduled)

```yaml
Schedule: Every 1 hour
Time: 00:00
```

**Purpose**: Execute the entire pipeline on a fixed schedule

---

### Stage 2: Parallel Crawling

**YouTube Crawler Node**:
```javascript
// Input
POST http://localhost:8080/crawl/youtube
{
  "query": "sports highlights",
  "limit": 50
}

// Output
[
  {
    "id": "video_123",
    "platform": "youtube",
    "url": "https://youtube.com/watch?v=...",
    "title": "Highlights",
    "channel": "Sports Channel",
    "channel_id": "UCxxx",
    "duration": 300,
    "views": 10000
  },
  // ... more results
]
```

**Twitter Crawler Node**:
```javascript
// Input
POST http://localhost:8080/crawl/twitter
{
  "query": "sports highlights",
  "limit": 50
}

// Output
[
  {
    "id": "tweet_456",
    "platform": "twitter",
    "url": "https://twitter.com/...",
    "title": "Tweet",
    "channel": "@account",
    "channel_id": "789",
    "duration": 60
  },
  // ... more results
]
```

**Merge Results**: Combine YouTube and Twitter results into single array

**Filter Owner Content**:
```javascript
// n8n Workflow Expression
items.filter(item => {
  const ownerChannels = ["UCofficial123", "UCofficial456"];
  const ownerUrls = ["official-domain.com"];
  
  // Exclude if in owner list
  if (ownerChannels.includes(item.channel_id)) return false;
  if (ownerUrls.some(url => item.url.includes(url))) return false;
  
  return true;
});
```

---

### Stage 3: Download and Process Videos

**Download Node** (using yt-dlp):
```bash
# For each candidate:
yt-dlp -f best[ext=mp4] -o "storage/%(id)s.mp4" "$url"
```

**Send to Processing Node**:
```javascript
POST http://localhost:8080/process
{
  "videoPath": "./storage/video_123.mp4",
  "outputDir": "./segments/video_123"
}

// Response
{
  "segment_count": 12,
  "segments": [
    {
      "id": "seg_1",
      "start_time": 0,
      "end_time": 5000,
      "frame_count": 5,
      "storage_path": "./segments/video_123/segment_seg_1"
    },
    // ... more segments
  ]
}
```

---

### Stage 4: Generate Embeddings

**Embedding Node** (for each segment):
```javascript
POST http://localhost:8080/embed
{
  "segmentId": "seg_1"
}

// Response
{
  "segment_id": "seg_1",
  "embedding": [0.1, 0.2, ..., 0.5], // 512-dim vector
  "frame_count": 5,
  "status": "completed"
}
```

**Key Decision**: Use `Split` node to process segments in batches
```javascript
// n8n: Split input
Max items per batch: 10
// Creates parallel jobs for embedding generation
```

---

### Stage 5: Similarity Search

**Search Node**:
```javascript
POST http://localhost:8080/search
{
  "embedding": [0.1, 0.2, ..., 0.5],
  "top_k": 10,
  "similarity_threshold": 0.70
}

// Response
[
  {
    "asset_id": "asset_original_1",
    "similarity": 0.88,
    "distance": 0.12,
    "confidence": 0.88
  },
  {
    "asset_id": "asset_original_2",
    "similarity": 0.65,
    "distance": 0.35,
    "confidence": 0.65
  }
]
```

**Filter Results** (above threshold):
```javascript
items.filter(match => match.similarity >= 0.70)
```

---

### Stage 6: Create Cases and Send Upstream

**Case Creation Node**:
```javascript
POST http://backend-api:8000/cases
{
  "candidate_id": "video_123",
  "segment_id": "seg_1",
  "asset_id": "asset_original_1",
  "platform": "youtube",
  "source_url": "https://youtube.com/watch?v=...",
  "channel": "Unauthorized Sports",
  "channel_id": "UC_unauthorized",
  "similarity": 0.88,
  "confidence": 0.88,
  "evidence": {
    "original_image_path": "gs://bucket/asset_original_1.jpg",
    "candidate_frame_paths": [
      "gs://bucket/video_123_seg_1_frame_1.jpg",
      "gs://bucket/video_123_seg_1_frame_2.jpg"
    ]
  },
  "status": "new",
  "requires_review": true
}
```

**Success Response**:
```json
{
  "case_id": "case_9999",
  "created_at": "2026-04-19T10:30:00Z",
  "status": "created"
}
```

---

### Stage 7: Notification and Logging

**Send Alert** (optional):
```javascript
// If high-confidence match found
if (caseResult.confidence > 0.85) {
  POST http://notification-service/alert
  {
    "type": "high_confidence_match",
    "case_id": caseResult.case_id,
    "channel": "Slack",
    "severity": "high"
  }
}
```

**Log Statistics**:
```javascript
POST http://analytics-service/log
{
  "timestamp": new Date().toISOString(),
  "crawl_duration": 300000, // milliseconds
  "candidates_found": 100,
  "owner_filtered": 5,
  "processed": 95,
  "matches_found": 12,
  "high_confidence": 8,
  "medium_confidence": 4,
  "platforms": {
    "youtube": 70,
    "twitter": 30
  }
}
```

---

## Example n8n Nodes Configuration

### Node: YouTube Crawl

```json
{
  "name": "YouTube Crawl",
  "type": "n8n-nodes-base.httpRequest",
  "typeVersion": 3,
  "position": [450, 200],
  "parameters": {
    "method": "POST",
    "url": "http://crawler-service:8080/crawl/youtube",
    "sendBody": true,
    "bodyParameters": {
      "parameters": [
        {
          "name": "query",
          "value": "{{$env.CRAWL_QUERY}}"
        },
        {
          "name": "limit",
          "value": "50"
        }
      ]
    },
    "options": {
      "timeout": 300000, // 5 minutes
      "allowUnauthorizedCerts": false
    }
  }
}
```

### Node: Filter Owner Content

```json
{
  "name": "Filter Owner",
  "type": "n8n-nodes-base.code",
  "typeVersion": 1,
  "position": [600, 300],
  "parameters": {
    "language": "javascript",
    "jsCode": "const ownerFilters = {\n  channelIds: ['UCofficial1', 'UCofficial2'],\n  urls: ['official-domain.com'],\n  publishers: ['Official Publisher']\n};\n\nreturn $input.getAll().map((item) => {\n  for (let match of item.json) {\n    const isOwned = ownerFilters.channelIds.includes(match.channel_id) ||\n                   ownerFilters.urls.some(url => match.url.includes(url)) ||\n                   ownerFilters.publishers.includes(match.channel);\n    \n    if (!isOwned) {\n      return { json: match };\n    }\n  }\n  return { json: null };\n}).filter(item => item.json !== null);"
  }
}
```

### Node: Process Videos

```json
{
  "name": "Process Videos",
  "type": "n8n-nodes-base.httpRequest",
  "typeVersion": 3,
  "position": [750, 300],
  "parameters": {
    "method": "POST",
    "url": "http://crawler-service:8080/process",
    "sendBody": true,
    "bodyParameters": {
      "parameters": [
        {
          "name": "videoPath",
          "value": "{{$json.rawPath}}"
        },
        {
          "name": "outputDir",
          "value": "/segments/{{$json.id}}"
        }
      ]
    }
  }
}
```

### Node: Parallel Embedding (Split & Process)

```json
{
  "name": "Process Segments",
  "type": "n8n-nodes-base.itemLists",
  "typeVersion": 3,
  "parameters": {
    "mode": "splitOutBatches",
    "batchSize": 5
  },
  "position": [900, 300]
}
```

Then chain to embedding node:

```json
{
  "name": "Embed Segment",
  "type": "n8n-nodes-base.httpRequest",
  "typeVersion": 3,
  "position": [1050, 300],
  "parameters": {
    "method": "POST",
    "url": "http://crawler-service:8080/embed",
    "sendBody": true,
    "bodyParameters": {
      "parameters": [
        {
          "name": "segmentId",
          "value": "{{$json.segment_id}}"
        }
      ]
    }
  }
}
```

### Node: Similarity Search & Case Creation

```json
{
  "name": "Search & Create Case",
  "type": "n8n-nodes-base.code",
  "typeVersion": 1,
  "position": [1200, 300],
  "parameters": {
    "language": "javascript",
    "jsCode": "// 1. Search\nconst searchResp = await $helpers.request({\n  method: 'POST',\n  url: 'http://crawler-service:8080/search',\n  json: {\n    embedding: $json.embedding,\n    top_k: 10,\n    similarity_threshold: 0.70\n  }\n});\n\n// 2. Filter high-confidence matches\nconst matches = searchResp.filter(m => m.similarity >= 0.70);\n\n// 3. Create cases for each match\nfor (let match of matches) {\n  const caseData = {\n    candidate_id: $json.candidate_id,\n    segment_id: $json.segment_id,\n    asset_id: match.asset_id,\n    platform: $json.platform,\n    source_url: $json.url,\n    channel: $json.channel,\n    similarity: match.similarity,\n    confidence: match.confidence\n  };\n  \n  await $helpers.request({\n    method: 'POST',\n    url: 'http://backend-api:8000/cases',\n    json: caseData\n  });\n}\n\nreturn { success: true, matches_created: matches.length };"
  }
}
```

---

## Error Handling Strategy

### Retry on Failure

```json
{
  "node": "YouTube Crawl",
  "retryPolicy": {
    "enabled": true,
    "maxAttempts": 3,
    "backoffStrategy": "exponential",
    "waitTime": 5000
  }
}
```

### Handle Missing Credentials

```javascript
// In nodes that require API keys
if (!process.env.YOUTUBE_API_KEY) {
  throw new Error("YOUTUBE_API_KEY not set");
}
```

### Log Errors

```javascript
catch(error) {
  await $helpers.request({
    method: 'POST',
    url: 'http://logging-service/errors',
    json: {
      node: 'YouTube Crawl',
      error: error.message,
      timestamp: new Date()
    }
  });
  throw error;
}
```

---

## Environment Variables

Configure in n8n:

```
CRAWL_QUERY = "sports highlights"
YOUTUBE_API_KEY = "your-key"
TWITTER_BEARER_TOKEN = "your-token"
CRAWLER_URL = "http://crawler-service:8080"
BACKEND_URL = "http://backend-api:8000"
NOTIFICATION_URL = "http://notification-service:5000"
OWNER_CHANNEL_IDS = "UCofficial1,UCofficial2"
OWNER_URLS = "official-domain.com"
SIMILARITY_THRESHOLD = "0.70"
```

---

## Monitoring

### Workflow Execution Dashboard

Track:
- Crawl frequency and success rate
- Candidates discovered per platform
- Processing time per video
- Match rate and confidence distribution
- Error rates and recovery

### n8n Built-In Features

- Execution history
- Error logs
- Performance metrics
- Node-level debugging

---

## Production Considerations

1. **Rate Limiting**: Add delays between API calls
2. **Concurrency**: Limit parallel jobs to avoid overwhelming resources
3. **Timeout Handling**: Set appropriate timeouts for long-running processes
4. **Storage Cleanup**: Periodically delete processed videos and segments
5. **Notifications**: Alert on errors or high-confidence matches
6. **Audit Trail**: Log all actions for compliance
