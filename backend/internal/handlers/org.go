package handlers

import (
	"context"
	"net/http"
	"time"

	"firebase.google.com/go/v4/auth"
	"github.com/deeptrack-ai/backend/internal/firebase"
	"github.com/deeptrack-ai/backend/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"google.golang.org/api/iterator"
)

type AddOrganisationRequest struct {
	Name           string `json:"name" binding:"required"`
	BillingAddress string `json:"billingAddress"`
	Region         string `json:"region"`
}

// GetOrganisation godoc
// GET /auth/org
// Returns the organisation associated with the user's email, or 404 if not found.
func GetOrganisation(c *gin.Context) {
	token, _ := c.Get(middleware.GetUserKey())
	decoded := token.(*auth.Token)
	email, ok := decoded.Claims["email"].(string)
	if !ok || email == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No email found in token"})
		return
	}

	iter := firebase.FirestoreClient.Collection("Organisation").Where("contactEmail", "==", email).Limit(1).Documents(context.Background())
	doc, err := iter.Next()
	if err == iterator.Done {
		c.JSON(http.StatusNotFound, gin.H{"error": "Organisation not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, doc.Data())
}

// PostAddOrganisation godoc
// POST /auth/org
func PostAddOrganisation(c *gin.Context) {
	var req AddOrganisationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	token, _ := c.Get(middleware.GetUserKey())
	decoded := token.(*auth.Token)
	email, ok := decoded.Claims["email"].(string)
	if !ok || email == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No email found in token"})
		return
	}

	// Check if already exists
	ctx := context.Background()
	iter := firebase.FirestoreClient.Collection("Organisation").Where("contactEmail", "==", email).Limit(1).Documents(ctx)
	_, err := iter.Next()
	if err != iterator.Done {
		if err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "You already have an organisation attached to this email"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error: " + err.Error()})
		return
	}

	orgID := uuid.New().String()
	now := time.Now()

	orgData := map[string]interface{}{
		"id":             orgID,
		"name":           req.Name,
		"contactEmail":   email,
		"billingAddress": req.BillingAddress,
		"region":         req.Region,
		"isActive":       true,
		"createdAt":      now,
		"updatedAt":      now,
	}

	_, setErr := firebase.FirestoreClient.Collection("Organisation").Doc(orgID).Set(ctx, orgData)
	if setErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create organisation: " + setErr.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":      "Organisation created successfully",
		"organisation": orgData,
	})
}
