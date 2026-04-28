package domain

import "time"

// Candidate represents media discovered on external platforms.
// This matches the data model defined in docs/data-ml-and-enforcement.md.
type Candidate struct {
	ID          string    `firestore:"id"          json:"id"`
	Platform    string    `firestore:"platform"    json:"platform"`     // google, telegram, instagram
	SourceURL   string    `firestore:"source_url"  json:"source_url"`   // URL where the content was found
	MediaURL    string    `firestore:"media_url"   json:"media_url"`    // Direct media asset URL
	Title       string    `firestore:"title"       json:"title"`
	Description string    `firestore:"description" json:"description"`
	Account     string    `firestore:"account"     json:"account"`      // Account or channel identifier
	Keywords    []string  `firestore:"keywords"    json:"keywords"`     // Keywords that triggered the match
	Status      string    `firestore:"status"      json:"status"`       // new, processing, matched, dismissed
	CrawledAt   time.Time `firestore:"crawled_at"  json:"crawled_at"`   // When the crawler found it
	CreatedAt   time.Time `firestore:"created_at"  json:"created_at"`   // When it was stored in our system
}

// CandidateStatus constants define the lifecycle of a candidate.
const (
	StatusNew        = "new"
	StatusProcessing = "processing"
	StatusMatched    = "matched"
	StatusDismissed  = "dismissed"
)

// CandidatePlatform constants for supported platforms.
const (
	PlatformGoogle    = "google"
	PlatformTelegram  = "telegram"
	PlatformInstagram = "instagram"
)

// ValidPlatforms returns the list of supported platform identifiers.
func ValidPlatforms() []string {
	return []string{PlatformGoogle, PlatformTelegram, PlatformInstagram}
}

// IsValidPlatform checks if a platform string is supported.
func IsValidPlatform(p string) bool {
	for _, v := range ValidPlatforms() {
		if v == p {
			return true
		}
	}
	return false
}
