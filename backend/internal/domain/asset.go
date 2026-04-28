package domain

import "time"

// Asset represents an official reference media item (ground truth).
// Rights owners register their content so the system can compare
// candidates against it.
type Asset struct {
	ID          string    `firestore:"id"          json:"id"`
	Title       string    `firestore:"title"       json:"title"`
	EventName   string    `firestore:"event_name"  json:"event_name"`
	Sport       string    `firestore:"sport"       json:"sport"`
	Publisher   string    `firestore:"publisher"   json:"publisher"`
	Description string    `firestore:"description" json:"description"`
	MediaURL    string    `firestore:"media_url"   json:"media_url"`
	Embedding   []float32 `firestore:"embedding"   json:"-"`         // 768-dim vector from Gemini
	ContentDNA  string    `firestore:"content_dna" json:"content_dna"` // AI-generated content description
	CreatedAt   time.Time `firestore:"created_at"  json:"created_at"`
}
