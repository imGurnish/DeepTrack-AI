package domain

import "time"

// Evidence represents a scored potential infringement — a candidate
// media matched against an official asset.
type Evidence struct {
	ID              string    `firestore:"id"               json:"id"`
	CandidateID     string    `firestore:"candidate_id"     json:"candidate_id"`
	AssetID         string    `firestore:"asset_id"         json:"asset_id"`
	AssetTitle      string    `firestore:"asset_title"      json:"asset_title"`
	SimilarityScore float64   `firestore:"similarity_score" json:"similarity_score"` // 0.0 – 100.0
	TamperingScore  *float64  `firestore:"tampering_score"  json:"tampering_score"`  // 0.0 – 100.0, nullable
	TamperingReason string    `firestore:"tampering_reason" json:"tampering_reason"`
	ConfidenceLevel string    `firestore:"confidence_level" json:"confidence_level"` // HIGH, MEDIUM, LOW
	Analysis        string    `firestore:"analysis"         json:"analysis"`         // AI-generated analysis text
	SourceMediaURL  string    `firestore:"source_media_url" json:"source_media_url"`
	SuspectSite     string    `firestore:"suspect_site"     json:"suspect_site"`
	Status          string    `firestore:"status"           json:"status"` // NEW, NEEDS_REVIEW, CONFIRMED, REJECTED, ACTIONED
	CreatedAt       time.Time `firestore:"created_at"       json:"created_at"`
}

// Evidence status constants.
const (
	EvidenceStatusNew         = "NEW"
	EvidenceStatusNeedsReview = "NEEDS_REVIEW"
	EvidenceStatusConfirmed   = "CONFIRMED"
	EvidenceStatusRejected    = "REJECTED"
	EvidenceStatusActioned    = "ACTIONED"
)

// ConfidenceFromScore returns the confidence level string based on similarity score.
func ConfidenceFromScore(score float64) string {
	if score >= 90 {
		return "HIGH"
	}
	if score >= 70 {
		return "MEDIUM"
	}
	return "LOW"
}
