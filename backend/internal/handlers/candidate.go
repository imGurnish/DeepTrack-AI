package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/deeptrack-ai/backend/internal/domain"
	"github.com/deeptrack-ai/backend/internal/storage"
	"github.com/gin-gonic/gin"
)

// ─── Request / Response types ────────────────────────────────────────────────

// candidateRequest is the JSON body accepted by POST /v1/candidates.
type candidateRequest struct {
	Platform    string   `json:"platform"    binding:"required"` // google | telegram | instagram
	SourceURL   string   `json:"source_url"  binding:"required"` // URL where the content was found
	MediaURL    string   `json:"media_url"`                      // Direct download URL for the media
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Account     string   `json:"account"`                        // Source account / channel
	Keywords    []string `json:"keywords"`                       // Keywords that triggered the crawl
}

// candidateResponse is the JSON shape returned after creation.
type candidateResponse struct {
	ID        string `json:"id"`
	Message   string `json:"message"`
}

// ─── POST /v1/candidates ────────────────────────────────────────────────────

// PostCandidate receives crawled candidate data from n8n workflows
// and persists it to Firestore after deduplication.
func PostCandidate(c *gin.Context) {
	var req candidateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload: " + err.Error()})
		return
	}

	// Validate platform.
	if !domain.IsValidPlatform(req.Platform) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "unsupported platform",
			"valid_platforms":   domain.ValidPlatforms(),
		})
		return
	}

	fs := storage.GetFirestore()
	if fs == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "storage not initialised"})
		return
	}

	// Deduplicate by source URL.
	exists, err := fs.CandidateExistsByURL(c.Request.Context(), req.SourceURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "dedup check failed: " + err.Error()})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, gin.H{"error": "candidate with this source_url already exists"})
		return
	}

	// Build domain object.
	candidate := &domain.Candidate{
		Platform:    req.Platform,
		SourceURL:   req.SourceURL,
		MediaURL:    req.MediaURL,
		Title:       req.Title,
		Description: req.Description,
		Account:     req.Account,
		Keywords:    req.Keywords,
		Status:      domain.StatusNew,
		CrawledAt:   time.Now().UTC(),
		CreatedAt:   time.Now().UTC(),
	}

	id, err := fs.SaveCandidate(c.Request.Context(), candidate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "save failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, candidateResponse{
		ID:      id,
		Message: "candidate ingested",
	})
}

// ─── GET /v1/candidates ─────────────────────────────────────────────────────

// ListCandidates returns a filtered, paginated list of candidates.
// Query params: ?platform=google&status=new&limit=20
func ListCandidates(c *gin.Context) {
	fs := storage.GetFirestore()
	if fs == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "storage not initialised"})
		return
	}

	platform := c.Query("platform")
	status := c.Query("status")
	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 200 {
			limit = parsed
		}
	}

	candidates, err := fs.ListCandidates(c.Request.Context(), platform, status, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"count":      len(candidates),
		"candidates": candidates,
	})
}

// ─── GET /v1/candidates/:id ─────────────────────────────────────────────────

// GetCandidate returns a single candidate by its Firestore document ID.
func GetCandidate(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing candidate id"})
		return
	}

	fs := storage.GetFirestore()
	if fs == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "storage not initialised"})
		return
	}

	candidate, err := fs.GetCandidate(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "get failed: " + err.Error()})
		return
	}
	if candidate == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "candidate not found"})
		return
	}

	c.JSON(http.StatusOK, candidate)
}
