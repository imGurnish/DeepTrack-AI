# Reference Architecture

## Guiding Principles

- Prefer event-driven processing for ingestion and monitoring
- Keep media storage separate from metadata and analytics
- Make similarity scoring explainable and reproducible
- Preserve evidence with immutable timestamps and source metadata
- Allow human review to override or confirm automated flags

## Logical Components

### 1. Official Media Ingestion

Trusted publishers upload original images and videos. The system stores the raw asset in Cloud Storage and creates a canonical record in Firestore or a similar operational database.

Outputs:

- Perceptual hash
- Embeddings for image and video content
- Asset metadata
- Provenance and ownership metadata

### 2. Monitoring and Acquisition

A crawler stack collects candidate content from allowed sources such as YouTube, X, and permitted web locations. n8n can orchestrate jobs, retries, and periodic workflows.

Outputs:

- Media URLs
- Account and channel metadata
- Fetch timestamps
- Source platform and source identifiers

### 3. Preprocessing and Normalization

Media is standardized before matching.

Typical steps:

- Extract video frames with ffmpeg
- Resize and normalize images
- Reduce compression artifacts where possible
- Sample frames for short-form and long-form video analysis

### 4. Feature Extraction

Models generate a content fingerprint and semantic representation.

Feature types:

- Perceptual hashes for near-duplicate detection
- Vector embeddings for semantic similarity
- Logo or watermark presence signals
- Scene and object-level features
- Temporal features for video consistency

### 5. Similarity Search

The system searches the reference corpus using a vector database or managed matching engine.

Candidate scoring combines:

- Embedding similarity
- Hash distance
- Visual region overlap
- Metadata heuristics
- Tampering signals

### 6. Tampering Detection

Specialized checks look for:

- Cropping or aspect-ratio changes
- Logo masking or removal
- Overlays and stickers
- Color and filter changes
- Speed-up or slow-down edits
- Frame dropping or scene trimming

### 7. Flagging and Review

When thresholds are crossed, the item is stored as a case with confidence, evidence, and review state.

Suggested states:

- New
- Needs review
- Confirmed infringement
- Rejected
- Actioned

### 8. Enforcement and Reporting

The case management layer can trigger:

- Alerts to rights owners
- Takedown workflows
- Platform-specific reporting requests
- Legal evidence export

## Google-Focused Deployment Model

- Cloud Run for stateless backend services
- Cloud Functions for event-driven steps
- Pub/Sub for queue-based fan-out
- Cloud Storage for raw media and evidence artifacts
- Firestore for operational case data
- BigQuery for analytical reporting
- Vertex AI for model serving and managed similarity infrastructure
