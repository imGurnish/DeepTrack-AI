# Data, ML, and Enforcement

## Data Model

### Asset

Represents an official reference item.

Fields:

- Asset ID
- Title or event name
- Publisher
- Ownership metadata
- Storage pointer
- Hashes and embeddings
- Creation timestamp

### Candidate

Represents media discovered on external platforms.

Fields:

- Candidate ID
- Platform
- Source URL
- Account or channel identifier
- Retrieval timestamp
- Media storage pointer
- Status

### Match Case

Represents a scored potential infringement.

Fields:

- Case ID
- Asset ID
- Candidate ID
- Similarity score
- Tampering score
- Confidence level
- Review status
- Action status
- Evidence links

## ML Functions

### Content DNA

Use a multi-signal fingerprint rather than a single hash.

Signals may include:

- Perceptual hash
- Embedding vector
- Frame sequence signature
- Logo or watermark detection result
- Scene structure similarity

### Similarity Strategy

- Use vector search for fast candidate narrowing
- Re-rank with visual and metadata signals
- Keep reasons for each score so reviewers can understand the decision

### Tampering Detection

Focus on changes that commonly hide reuse.

Recommended detectors:

- Crop detection
- Logo removal detection
- Overlay and meme text detection
- Re-encoding and compression robustness checks
- Aspect ratio and speed-change anomalies

## Analytics

Store analytical aggregates in BigQuery.

Useful metrics:

- Matches by platform
- Matches by publisher
- Top violators
- Time-to-detection
- Review confirmation rate
- Estimated revenue loss
- Geographic or event-level piracy heatmaps

## Enforcement Workflow

1. A case crosses the operational threshold.
2. A reviewer validates or rejects the match.
3. Approved cases generate alerts or notices.
4. Evidence artifacts are packaged for audit and legal use.
5. Case status is updated after action is taken.

## Evidence Retention

Keep immutable records of:

- Original source metadata
- Retrieved media copies or fingerprints
- Match scores and timestamps
- Reviewer decisions
- Generated notices or reports
