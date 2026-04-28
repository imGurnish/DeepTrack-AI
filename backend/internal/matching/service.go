package matching

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"time"

	"github.com/deeptrack-ai/backend/internal/domain"
	"github.com/deeptrack-ai/backend/internal/gemini"
	"github.com/deeptrack-ai/backend/internal/storage"
)

// AnalysisResult holds the full output of analysing a candidate against all
// reference assets.
type AnalysisResult struct {
	CandidateID string            `json:"candidate_id"`
	Analysis    string            `json:"analysis"`
	BestMatch   *MatchResult      `json:"best_match,omitempty"`
	AllMatches  []MatchResult     `json:"all_matches"`
	Evidence    *domain.Evidence  `json:"evidence,omitempty"` // created if score > threshold
}

// MatchResult is one candidate-vs-asset comparison.
type MatchResult struct {
	AssetID         string  `json:"asset_id"`
	AssetTitle      string  `json:"asset_title"`
	SimilarityScore float64 `json:"similarity_score"`
}

const matchThreshold = 65.0 // Create evidence if similarity >= this

// AnalyseCandidate runs the full Gemini-powered piracy detection pipeline
// for a single candidate:
//  1. Generate AI content analysis of the candidate
//  2. Generate embedding for the candidate description
//  3. Compare embedding against all reference asset embeddings
//  4. Run tampering assessment
//  5. If above threshold, create an Evidence case in Firestore
func AnalyseCandidate(ctx context.Context, candidateID string) (*AnalysisResult, error) {
	fs := storage.GetFirestore()
	if fs == nil {
		return nil, fmt.Errorf("storage not initialised")
	}

	// 1. Fetch candidate
	candidate, err := fs.GetCandidate(ctx, candidateID)
	if err != nil {
		return nil, fmt.Errorf("get candidate: %w", err)
	}
	if candidate == nil {
		return nil, fmt.Errorf("candidate %s not found", candidateID)
	}

	log.Printf("🔍 Analysing candidate: %s (%s)", candidate.Title, candidate.ID)

	// 2. AI content analysis via Gemini
	analysis, err := gemini.AnalyseMediaFromURL(ctx, candidate.Title, candidate.Description, candidate.SourceURL)
	if err != nil {
		return nil, fmt.Errorf("content analysis failed: %w", err)
	}
	log.Printf("📝 Content analysis complete for %s", candidate.ID)

	// 3. Generate candidate embedding
	candidateText := fmt.Sprintf("%s %s %s", candidate.Title, candidate.Description, candidate.SourceURL)
	candidateEmb, err := gemini.EmbedText(ctx, candidateText)
	if err != nil {
		return nil, fmt.Errorf("embed candidate: %w", err)
	}
	log.Printf("🧬 Candidate embedding generated (%d dims)", len(candidateEmb))

	// 4. Load all reference assets and compare
	assets, err := fs.ListAssets(ctx, 100)
	if err != nil {
		return nil, fmt.Errorf("list assets: %w", err)
	}

	result := &AnalysisResult{
		CandidateID: candidateID,
		Analysis:    analysis,
	}

	for _, asset := range assets {
		if len(asset.Embedding) == 0 {
			continue
		}
		score := gemini.CosineSimilarity(candidateEmb, asset.Embedding)
		mr := MatchResult{
			AssetID:         asset.ID,
			AssetTitle:      asset.Title,
			SimilarityScore: score,
		}
		result.AllMatches = append(result.AllMatches, mr)
		if result.BestMatch == nil || score > result.BestMatch.SimilarityScore {
			best := mr
			result.BestMatch = &best
		}
	}

	// 5. If best match is above threshold, run tampering detection and create evidence
	if result.BestMatch != nil && result.BestMatch.SimilarityScore >= matchThreshold {
		log.Printf("⚠️  Similarity %.1f%% for asset '%s' — creating evidence", result.BestMatch.SimilarityScore, result.BestMatch.AssetTitle)

		tamperScore, tamperReason, err := gemini.AssessTampering(ctx, candidate.Title, candidate.Description, candidate.SourceURL)
		if err != nil {
			log.Printf("warning: tampering assessment failed: %v", err)
		}

		suspectSite := extractDomain(candidate.SourceURL)
		confidence := domain.ConfidenceFromScore(result.BestMatch.SimilarityScore)

		// Determine initial status based on confidence
		status := domain.EvidenceStatusNew
		if confidence == "HIGH" {
			status = domain.EvidenceStatusNeedsReview
		}

		evidence := &domain.Evidence{
			CandidateID:     candidateID,
			AssetID:         result.BestMatch.AssetID,
			AssetTitle:      result.BestMatch.AssetTitle,
			SimilarityScore: result.BestMatch.SimilarityScore,
			TamperingReason: tamperReason,
			ConfidenceLevel: confidence,
			Analysis:        analysis,
			SourceMediaURL:  candidate.SourceURL,
			SuspectSite:     suspectSite,
			Status:          status,
			CreatedAt:       time.Now().UTC(),
		}
		if tamperScore > 0 {
			evidence.TamperingScore = &tamperScore
		}

		id, err := fs.SaveEvidence(ctx, evidence)
		if err != nil {
			return nil, fmt.Errorf("save evidence: %w", err)
		}
		evidence.ID = id
		result.Evidence = evidence
		log.Printf("✅ Evidence created: %s (similarity=%.1f%%, confidence=%s)", id, result.BestMatch.SimilarityScore, confidence)
	} else {
		log.Printf("✅ No match above threshold (%.0f%%) for candidate %s", matchThreshold, candidateID)
	}

	return result, nil
}

func extractDomain(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	return u.Host
}
