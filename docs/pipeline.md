# Media Processing Pipeline

## Stage 1: Ingest Official Assets

Inputs:

- Original images
- Original videos
- Rights metadata
- Publisher identity

Actions:

- Store source media in Cloud Storage
- Generate a canonical asset ID
- Compute perceptual hashes
- Generate embeddings for search and matching
- Record ownership and upload provenance

## Stage 2: Collect Candidate Media

Inputs:

- Allowed APIs
- Crawl schedules
- Search queries
- Monitoring rules

Actions:

- Fetch posts, clips, and thumbnails
- Record URLs and account identifiers
- Download media where permitted
- Store acquisition metadata for traceability

## Stage 3: Preprocess

Images:

- Resize
- Normalize colors and formats
- Detect noise and compression effects

Videos:

- Extract representative frames with ffmpeg
- Sample scene boundaries
- Normalize frame size and format
- Capture audio or timing metadata if relevant

## Stage 4: Extract Features

The system should build multiple signals so that modified copies can still be matched.

Recommended features:

- Perceptual hash
- Deep visual embedding
- Frame-level embedding for video
- Scene similarity features
- Logo and watermark detection
- Tamper indicators

## Stage 5: Match Against Reference Corpus

The candidate is compared against the official library.

Matching logic:

- Find top-k nearest reference assets
- Combine hash and embedding scores
- Re-rank using tampering and metadata signals
- Assign a match category and confidence score

## Stage 6: Create a Case

For each strong candidate, persist:

- Source URL
- Platform
- Account or channel
- Timestamp
- Similarity score
- Evidence artifacts
- Review status
- Recommended action

## Stage 7: Human Review

Human reviewers should be able to:

- Inspect side-by-side comparisons
- See matched frames and regions
- Confirm or reject the flag
- Add comments and legal notes

## Stage 8: Enforce and Audit

After approval, the system can generate notices and retain all related artifacts as evidence.

Audit data should include:

- Who approved the case
- When the action was taken
- Which evidence files were used
- Which platform request was generated
