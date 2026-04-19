# AI Reference Notes

This document is written for future AI agents as a compact operating reference.

## Primary Goal

Protect official sports media by detecting unauthorized reuse, including modified copies that are cropped, filtered, re-encoded, or partially edited.

## System Summary

- Ingest trusted media as ground truth
- Crawl permitted public sources for candidate reuse
- Normalize and preprocess media
- Generate embeddings, hashes, and tamper signals
- Search against a reference corpus
- Flag and route suspicious matches for review
- Preserve evidence for enforcement

## Preferred Implementation Direction

- Backend in Go
- Workflow automation with n8n
- Media acquisition and extraction with yt-dlp and ffmpeg
- Google Cloud deployment first
- React and Vite for the dashboard

## Important Constraints

- Do not assume unrestricted scraping is allowed
- Do not treat similarity alone as proof of infringement
- Keep human review in the final enforcement loop
- Preserve provenance and timestamps for every artifact
- Keep APIs and data contracts explicit and versioned

## Matching Heuristics

- > 90 percent similarity: likely exact or near-exact piracy
- 70 to 90 percent similarity: likely modified reuse
- < 70 percent similarity: usually monitor only unless another signal is strong

## Agent Behavior Notes

When extending this system, prefer:

- Small, composable services
- Clear evidence trails
- Deterministic job handling
- Reproducible scoring
- Observable pipeline stages

When uncertain, check:

- [System Overview](system-overview.md)
- [Reference Architecture](architecture.md)
- [Media Processing Pipeline](pipeline.md)

## Useful Terms

- Ground truth: official reference media
- Candidate: externally discovered media for comparison
- Case: a flagged instance under review
- Evidence pack: the set of artifacts used for legal or platform action
- Content DNA: the combined fingerprinting representation for a media asset
