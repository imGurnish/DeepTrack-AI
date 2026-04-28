package handlers

import (
	"net/http"
	"strconv"

	"github.com/deeptrack-ai/backend/internal/gemini"
	"github.com/deeptrack-ai/backend/internal/matching"
	"github.com/deeptrack-ai/backend/internal/storage"
	"github.com/gin-gonic/gin"
)

// ─── POST /v1/candidates/:id/analyse ────────────────────────────────────────

// AnalyseCandidate triggers the Gemini-powered piracy detection pipeline
// on a specific candidate. It compares the candidate against all registered
// reference assets and creates Evidence if a match is found.
func AnalyseCandidate(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing candidate id"})
		return
	}

	if !gemini.IsAvailable() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Gemini AI not available — set GEMINI_API_KEY",
		})
		return
	}

	result, err := matching.AnalyseCandidate(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ─── GET /v1/evidence ────────────────────────────────────────────────────────

// ListEvidence returns evidence cases with optional status filter.
func ListEvidence(c *gin.Context) {
	fs := storage.GetFirestore()
	if fs == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "storage not initialised"})
		return
	}

	statusFilter := c.Query("status")
	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 200 {
			limit = parsed
		}
	}

	evidence, err := fs.ListEvidence(c.Request.Context(), statusFilter, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"count":    len(evidence),
		"evidence": evidence,
	})
}

// ─── PATCH /v1/evidence/:id/status ──────────────────────────────────────────

type updateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// UpdateEvidenceStatus updates the review status of an evidence case.
func UpdateEvidenceStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing evidence id"})
		return
	}

	var req updateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload: " + err.Error()})
		return
	}

	// Validate status
	validStatuses := map[string]bool{
		"NEW": true, "NEEDS_REVIEW": true, "CONFIRMED": true,
		"REJECTED": true, "ACTIONED": true,
	}
	if !validStatuses[req.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}

	fs := storage.GetFirestore()
	if fs == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "storage not initialised"})
		return
	}

	if err := fs.UpdateEvidenceStatus(c.Request.Context(), id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "status updated", "status": req.Status})
}
