# Go Backend Design

## Responsibility

The Go backend is the control plane for the platform. It coordinates ingestion, case creation, review state, alerting, and API access for the dashboard.

## Recommended Service Boundaries

- API service for dashboard and integrations
- Ingestion service for official media registration
- Matching orchestration service for candidate scoring
- Case management service for review and enforcement state
- Webhook or notification service for alerts

## Why Go

- Good fit for Cloud Run and Cloud Functions style services
- Strong concurrency model for queue consumers and schedulers
- Small operational footprint
- Easy to build reliable HTTP APIs and background workers
- Good ecosystem for GCP client libraries

## Suggested Package Layout

- cmd/api
- cmd/worker
- internal/config
- internal/http
- internal/domain
- internal/storage
- internal/matching
- internal/casework
- internal/notify
- internal/gcp

## Backend Responsibilities by Domain

### Ingestion

- Register official assets
- Persist ownership metadata
- Trigger feature generation jobs

### Matching

- Consume candidate media jobs
- Call embedding and similarity services
- Persist scores and match explanations

### Case Management

- Store review state
- Attach evidence files
- Track human decisions
- Support exports for legal use

### Notifications

- Send alerts to content owners
- Emit platform or workflow notifications
- Hand off approved cases to enforcement steps

## API Design Notes

Use explicit versioning and stable request/response schemas.

Recommended endpoints:

- POST /v1/assets
- GET /v1/assets/{id}
- POST /v1/candidates
- GET /v1/cases
- PATCH /v1/cases/{id}
- POST /v1/reviews/{id}/decision

## Operational Concerns

- Idempotent job processing
- Retry-safe queue consumers
- Structured logs with correlation IDs
- Strict audit trail for review actions
- Signed URLs or controlled access for evidence artifacts
