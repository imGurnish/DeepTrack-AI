# DeepTrack AI Docs

This directory contains the design and implementation reference for the AI-powered digital asset protection system for sports media.

## Audience

- Human developers building and operating the platform
- AI agents that need system context before making changes
- Product and platform stakeholders reviewing scope and flow

## Recommended Reading Order

1. [System Overview](system-overview.md)
2. [Reference Architecture](architecture.md)
3. [Media Processing Pipeline](pipeline.md)
4. [Go Backend Design](backend-go.md)
5. [Crawler and Ingestion Stack](crawler-and-ingestion.md)
6. [Data, ML, and Enforcement](data-ml-and-enforcement.md)
7. [AI Reference Notes](ai-reference.md)

## Core Stack

- Backend: Go
- Crawling and media acquisition: n8n, yt-dlp, ffmpeg
- Frontend: React, Vite, Firebase Hosting
- Cloud: Google Cloud Platform
- AI/ML: Vertex AI, TensorFlow or PyTorch, OpenCV, Vertex AI Matching Engine
- Storage and analytics: Cloud Storage, Firestore, BigQuery
- Messaging and orchestration: Pub/Sub, Cloud Run, Cloud Functions

## Documentation Goal

The system detects unauthorized sports media reuse, identifies transformations such as cropping or logo removal, tracks propagation across platforms, and supports automated enforcement with human review.
