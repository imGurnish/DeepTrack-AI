package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/deeptrack-ai/backend/internal/domain"
	"github.com/deeptrack-ai/backend/internal/gemini"
	"github.com/deeptrack-ai/backend/internal/storage"
	"github.com/gin-gonic/gin"
)

// ─── Request types ───────────────────────────────────────────────────────────

type assetRequest struct {
	Title       string `json:"title"       binding:"required"`
	EventName   string `json:"event_name"  binding:"required"`
	Sport       string `json:"sport"       binding:"required"`
	Publisher   string `json:"publisher"   binding:"required"`
	Description string `json:"description"`
	MediaURL    string `json:"media_url"`
}

// ─── POST /v1/assets ─────────────────────────────────────────────────────────

// PostAsset registers a new official reference media asset. It generates
// a content description and embedding via Gemini for future similarity
// comparisons.
func PostAsset(c *gin.Context) {
	var req assetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload: " + err.Error()})
		return
	}

	fs := storage.GetFirestore()
	if fs == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "storage not initialised"})
		return
	}

	asset := &domain.Asset{
		Title:       req.Title,
		EventName:   req.EventName,
		Sport:       req.Sport,
		Publisher:   req.Publisher,
		Description: req.Description,
		MediaURL:    req.MediaURL,
		CreatedAt:   time.Now().UTC(),
	}

	// Generate content DNA and embedding via Gemini
	if gemini.IsAvailable() {
		ctx := c.Request.Context()

		// Content DNA: AI-generated description for matching
		contentText := fmt.Sprintf("%s — %s (%s). %s. Published by %s.",
			req.Title, req.EventName, req.Sport, req.Description, req.Publisher)

		dna, err := gemini.AnalyseMediaFromURL(ctx, req.Title, req.Description, req.MediaURL)
		if err == nil {
			asset.ContentDNA = dna
		}

		// Embedding for similarity search
		emb, err := gemini.EmbedText(ctx, contentText)
		if err == nil {
			asset.Embedding = emb
		}
	}

	id, err := fs.SaveAsset(c.Request.Context(), asset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "save failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":          id,
		"message":     "asset registered",
		"has_embedding": len(asset.Embedding) > 0,
		"content_dna": asset.ContentDNA,
	})
}

// ─── GET /v1/assets ──────────────────────────────────────────────────────────

// ListAssets returns all registered reference assets.
func ListAssets(c *gin.Context) {
	fs := storage.GetFirestore()
	if fs == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "storage not initialised"})
		return
	}

	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 200 {
			limit = parsed
		}
	}

	assets, err := fs.ListAssets(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"count":  len(assets),
		"assets": assets,
	})
}

// ─── GET /v1/assets/:id ──────────────────────────────────────────────────────

// GetAsset returns a single reference asset.
func GetAsset(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing asset id"})
		return
	}

	fs := storage.GetFirestore()
	if fs == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "storage not initialised"})
		return
	}

	asset, err := fs.GetAsset(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "get failed: " + err.Error()})
		return
	}
	if asset == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}

	c.JSON(http.StatusOK, asset)
}
