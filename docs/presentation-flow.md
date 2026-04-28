# DeepTrack AI — Complete Application Flow

## What is DeepTrack AI?

DeepTrack AI is a **digital asset protection system for sports media**. It uses **Google's Gemini AI** to automatically detect unauthorized use of official sports content (videos, images, livestreams) across the internet.

**Problem it solves:** Sports organizations lose billions annually to piracy — unauthorized livestreams, re-uploaded match highlights, and stolen content posted across social media. Manual detection is impossible at scale.

**Our solution:** An AI-powered pipeline that continuously crawls the web, discovers suspect media, compares it against official content using Gemini embeddings, and flags infringements for human review.

---

## Tech Stack

| Layer | Technology | Purpose |
|-------|-----------|---------|
| **Frontend** | React + Vite + TypeScript + Tailwind | Dashboard for monitoring & review |
| **Backend** | Go (Gin framework) | API server, orchestration |
| **AI Engine** | Google Gemini API | Content analysis, embeddings, similarity |
| **Database** | Google Cloud Firestore | Candidates, assets, evidence storage |
| **Auth** | Firebase Auth (Google OAuth) | User authentication |
| **Crawlers** | n8n (workflow automation) | Automated content discovery |
| **Deployment** | Google Cloud Run | Serverless hosting |

---

## High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           DeepTrack AI System                               │
│                                                                             │
│  ┌──────────┐    ┌──────────┐    ┌──────────────┐    ┌──────────────────┐  │
│  │  React   │◄──►│  Go API  │◄──►│  Firestore   │    │   Gemini AI      │  │
│  │Dashboard │    │  Server  │◄──►│  Database     │    │   (Google)       │  │
│  └──────────┘    └────┬─────┘    └──────────────┘    └────────┬─────────┘  │
│                       │                                        │            │
│                       ▼                                        │            │
│              ┌──────────────┐                                  │            │
│              │  n8n Crawler │──────────────────────────────────►│            │
│              │  Workflows   │                                                │
│              └──────────────┘                                               │
│                     │                                                       │
│         ┌───────────┼───────────┐                                           │
│         ▼           ▼           ▼                                           │
│    ┌─────────┐ ┌─────────┐ ┌──────────┐                                    │
│    │ Google  │ │Telegram │ │Instagram │                                     │
│    │ Search  │ │Channels │ │  Posts   │                                     │
│    └─────────┘ └─────────┘ └──────────┘                                    │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Complete Flow — Step by Step

### PHASE 1: User Authentication

```
User opens DeepTrack AI dashboard
        │
        ▼
   Login Page
   (React + Firebase Auth)
        │
        ▼
   Click "Sign in with Google"
        │
        ▼
   Google OAuth popup
   (Firebase handles the flow)
        │
        ▼
   Firebase returns ID Token
        │
        ▼
   Frontend sends token to Go backend
   POST /auth/verify
   Header: Authorization: Bearer <token>
        │
        ▼
   Go backend verifies token
   with Firebase Admin SDK
        │
        ▼
   ✅ User authenticated
   Redirect to Dashboard
```

**Key files:**
- Frontend: `src/context/AuthContext.tsx` — handles sign-in flow
- Frontend: `src/pages/LoginPage.tsx` — login UI
- Backend: `internal/middleware/auth.go` — token verification middleware
- Backend: `internal/handlers/auth.go` — verify/me/logout endpoints

---

### PHASE 2: Register Official Content (Ground Truth)

Before we can detect piracy, rights owners register their official content as reference material.

```
Rights owner registers official media
        │
        ▼
   POST /v1/assets
   {
     "title": "Premier League — Man City vs Liverpool",
     "event_name": "Match Day 34",
     "sport": "Football",
     "publisher": "Premier League Official",
     "description": "Official broadcast footage...",
     "media_url": "https://official-cdn.com/match.mp4"
   }
        │
        ▼
   Go backend receives request
        │
        ├──────────────────────────────────┐
        ▼                                  ▼
   Gemini AI generates               Gemini AI generates
   "Content DNA"                      768-dim embedding vector
   (AI description of                 (numerical fingerprint)
   what the content is)               using text-embedding-004
        │                                  │
        ▼                                  ▼
   Both stored together in Firestore
   Collection: "assets"
        │
        ▼
   ✅ Asset registered with AI fingerprint
   Ready for comparison against candidates
```

**What is an embedding?**
An embedding is a list of 768 numbers that represents the "meaning" of content. Similar content produces similar numbers. We use Google's `text-embedding-004` model to generate these.

**What is Content DNA?**
A structured AI-generated description of what the content contains — sport, teams, event, broadcast features. Generated by `gemini-1.5-flash`.

**Key files:**
- Backend: `internal/handlers/asset.go` — POST/GET asset endpoints
- Backend: `internal/gemini/client.go` — Gemini embedding + analysis
- Backend: `internal/domain/asset.go` — Asset data model

---

### PHASE 3: Automated Content Discovery (Crawling)

n8n workflows continuously scan the internet for potentially pirated content.

```
n8n Crawler Workflows (run on schedule)
        │
        ├── Google Search Crawler (every 30 min)
        │   Searches: "premier league live stream free"
        │   "watch football online" etc.
        │
        ├── Telegram Crawler (every 15 min)
        │   Monitors known piracy channels
        │   Scans for video/stream links
        │
        └── Instagram Crawler (every 1 hour)
            Searches hashtags & accounts
            for reposted match content
        │
        ▼
   For each discovered media:
        │
        ▼
   n8n sends to Go backend
   POST /v1/candidates
   {
     "platform": "telegram",
     "source_url": "https://t.me/piracy_channel/4521",
     "media_url": "https://t.me/.../media",
     "title": "UCL Final Full Match Replay",
     "description": "Full match download link",
     "account": "@sports_piracy_hub",
     "keywords": ["UCL", "champions league", "download"]
   }
        │
        ▼
   Backend checks for duplicates
   (Has this source_url been seen before?)
        │
        ├── Yes → 409 Conflict (skip)
        │
        └── No → Save to Firestore
             Collection: "candidates"
             Status: "new"
        │
        ▼
   ✅ Candidate stored, ready for AI analysis
```

**Key files:**
- Crawler: `crawler/workflows/` — n8n workflow JSON files
- Crawler: `crawler/docker-compose.yml` — n8n deployment
- Backend: `internal/handlers/candidate.go` — ingestion endpoint
- Backend: `internal/storage/firestore.go` — dedup + save

---

### PHASE 4: AI-Powered Piracy Detection (The Core)

This is where the magic happens. When triggered, Gemini AI analyses a candidate and compares it against all official reference assets.

```
   Trigger analysis on a candidate
   POST /v1/candidates/{id}/analyse
        │
        ▼
   ┌─────────────────────────────────────┐
   │  STEP 1: Content Analysis           │
   │                                     │
   │  Gemini 1.5 Flash analyses the      │
   │  candidate's title, description,    │
   │  and source URL to determine:       │
   │  • What sport/event it contains     │
   │  • Whether it looks unauthorized    │
   │  • Key identifying features         │
   │  • Piracy indicators                │
   └──────────────┬──────────────────────┘
                  │
                  ▼
   ┌─────────────────────────────────────┐
   │  STEP 2: Generate Embedding         │
   │                                     │
   │  Gemini text-embedding-004 creates  │
   │  a 768-dimensional vector from      │
   │  the candidate's content text.      │
   │                                     │
   │  This is the candidate's            │
   │  numerical "fingerprint"            │
   └──────────────┬──────────────────────┘
                  │
                  ▼
   ┌─────────────────────────────────────┐
   │  STEP 3: Similarity Comparison      │
   │                                     │
   │  Compare candidate embedding        │
   │  against EVERY registered asset's   │
   │  embedding using cosine similarity  │
   │                                     │
   │  Formula:                           │
   │  similarity = (A · B) / (|A|×|B|)   │
   │                                     │
   │  Score is 0% to 100%                │
   │  • 90%+ → Likely exact piracy      │
   │  • 70-90% → Modified reuse         │
   │  • <70% → Monitor only             │
   └──────────────┬──────────────────────┘
                  │
                  ▼
          Is best score ≥ 65%?
          ┌───────┴────────┐
          │ NO             │ YES
          ▼                ▼
   No evidence      ┌─────────────────────────┐
   created.         │  STEP 4: Tampering      │
   Log & return.    │  Assessment              │
                    │                         │
                    │  Gemini evaluates for:   │
                    │  • Cropping/resize       │
                    │  • Logo removal          │
                    │  • Overlay/text edits    │
                    │  • Re-encoding           │
                    │  • Speed changes         │
                    │                         │
                    │  Returns: 0-100 score   │
                    │  + text explanation      │
                    └────────┬────────────────┘
                             │
                             ▼
                    ┌─────────────────────────┐
                    │  STEP 5: Create Evidence │
                    │                         │
                    │  Store in Firestore:     │
                    │  • Similarity score      │
                    │  • Tampering score       │
                    │  • Confidence level      │
                    │  • AI analysis text      │
                    │  • Source media URL      │
                    │  • Suspect site domain   │
                    │  • Status: NEW           │
                    └────────┬────────────────┘
                             │
                             ▼
                    ✅ Evidence case created
                    Appears on dashboard
                    for human review
```

**Key files:**
- Backend: `internal/matching/service.go` — orchestrates the full pipeline
- Backend: `internal/gemini/client.go` — all Gemini API calls
- Backend: `internal/handlers/matching.go` — API endpoint
- Backend: `internal/domain/evidence.go` — Evidence data model

---

### PHASE 5: Human Review & Enforcement

The dashboard shows flagged content for human reviewers to confirm or dismiss.

```
   Evidence appears on Dashboard
        │
        ▼
   Reviewer opens Evidence page
   Sees for each case:
   • Similarity score with visual gauge
   • Tampering score & explanation
   • Confidence level (HIGH/MEDIUM/LOW)
   • AI analysis of what was detected
   • Source URL of suspect content
   • Matched official asset
        │
        ▼
   Reviewer makes decision:
        │
        ├── CONFIRM → Status: CONFIRMED
        │   (This IS piracy)
        │
        ├── REJECT → Status: REJECTED
        │   (False positive)
        │
        └── NEEDS REVIEW → Status: NEEDS_REVIEW
            (Needs more investigation)
        │
        ▼
   PATCH /v1/evidence/{id}/status
   { "status": "CONFIRMED" }
        │
        ▼
   If CONFIRMED → Can trigger:
   • DMCA takedown notice
   • Platform reporting (YouTube, Instagram)
   • Legal evidence package export
   • Status → ACTIONED
```

**Key files:**
- Frontend: `src/pages/EvidencePage.tsx` — evidence review UI
- Frontend: `src/pages/CandidateDetailPage.tsx` — candidate details
- Backend: `internal/handlers/matching.go` — status update endpoint

---

## Dashboard Pages Overview

### 1. Login Page
- Google OAuth sign-in
- Firebase authentication
- Premium dark glassmorphism design

### 2. Dashboard (Main Overview)
- **4 KPI cards:** Total Candidates, Confirmed Matches, Active Crawlers, Threat Score
- **Detection Activity chart:** Bar chart showing last 7 days of crawling activity
- **Platform Breakdown:** How many candidates found per platform (Google/Telegram/Instagram)
- **Recent Candidates:** Latest crawled media with status badges
- **Pending Alerts:** Evidence cases waiting for review
- **Top Suspect Sites:** Most flagged domains with danger scores

### 3. Candidates Page
- Full table of all discovered media
- Filters: Platform, Status, Search
- Click any row → opens detail view
- Status badges: New (green), Processing (amber), Matched (red), Dismissed (gray)

### 4. Candidate Detail Page
- Complete metadata display
- Keywords as tags
- Timeline of events (discovered → ingested → processed → matched)
- Related evidence with scores
- Action buttons: Mark Processing, Confirm Match, Dismiss

### 5. Evidence & Cases Page
- Summary cards showing count by status
- Filter by confidence level and status
- Each case shows:
  - Similarity score gauge (visual bar)
  - Tampering score gauge
  - Confidence badge (HIGH = red, MEDIUM = amber, LOW = gray)
  - AI analysis text
  - Link to source media

### 6. Settings Page
- Organisation profile
- Crawler configuration with toggle switches
- API key management
- Notification preferences

---

## API Endpoints Summary

```
Authentication:
  POST   /auth/verify              — Verify Firebase token
  GET    /auth/me                  — Get current user profile
  POST   /auth/logout              — Revoke refresh tokens

Candidates (Crawled Media):
  POST   /v1/candidates            — Ingest new candidate
  GET    /v1/candidates            — List candidates (?platform=&status=&limit=)
  GET    /v1/candidates/:id        — Get single candidate

Official Assets (Reference Media):
  POST   /v1/assets                — Register official content (generates Gemini embedding)
  GET    /v1/assets                — List reference assets
  GET    /v1/assets/:id            — Get single asset

AI Analysis:
  POST   /v1/candidates/:id/analyse — Run Gemini piracy detection pipeline

Evidence & Cases:
  GET    /v1/evidence              — List evidence cases (?status=&limit=)
  PATCH  /v1/evidence/:id/status   — Update review status

System:
  GET    /health                   — Health check
```

---

## Data Models

### Candidate (discovered media)
```
{
  id, platform, source_url, media_url,
  title, description, account,
  keywords[], status,
  crawled_at, created_at
}
```

### Asset (official reference)
```
{
  id, title, event_name, sport,
  publisher, description, media_url,
  embedding[768], content_dna,
  created_at
}
```

### Evidence (flagged infringement)
```
{
  id, candidate_id, asset_id, asset_title,
  similarity_score, tampering_score,
  tampering_reason, confidence_level,
  analysis, source_media_url,
  suspect_site, status, created_at
}
```

---

## Google Cloud Services Used

| Service | How We Use It |
|---------|--------------|
| **Gemini 1.5 Flash** | Content analysis — describes what media contains, detects piracy indicators |
| **Gemini text-embedding-004** | Generates 768-dim embeddings for similarity comparison |
| **Firebase Auth** | Google OAuth 2.0 login for dashboard users |
| **Cloud Firestore** | Stores candidates, assets, evidence — real-time NoSQL database |
| **Cloud Run** (planned) | Serverless deployment of Go backend |
| **Cloud Storage** (planned) | Store media files and evidence artifacts |

---

## Demo Flow for Video

### Suggested presentation order:

1. **Show the problem** — "Sports piracy costs billions. Manual detection is impossible."
2. **Show the login** — Google OAuth sign-in via Firebase
3. **Show the dashboard** — "Here's our command center"
4. **Explain crawlers** — "n8n workflows scan Google, Telegram, Instagram automatically"
5. **Show candidates** — "These are media discovered by our crawlers"
6. **Explain the AI pipeline** — "When we trigger analysis, Gemini AI does the magic"
   - Content analysis
   - Embedding generation
   - Cosine similarity matching
   - Tampering detection
7. **Show evidence** — "Flagged infringements with similarity scores"
8. **Show review workflow** — "Human reviewers confirm or dismiss before any action"
9. **Show settings** — "Crawler configuration and API management"
10. **Wrap up** — "End-to-end piracy detection using Google Cloud AI"
