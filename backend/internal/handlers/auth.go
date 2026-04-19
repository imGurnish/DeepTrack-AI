package handlers

import (
	"context"
	"net/http"

	"firebase.google.com/go/v4/auth"
	firebaseclient "github.com/deeptrack-ai/backend/internal/firebase"
	"github.com/deeptrack-ai/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

// userProfile is the JSON shape returned by all auth endpoints.
type userProfile struct {
	UID           string `json:"uid"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	EmailVerified bool   `json:"emailVerified"`
}

// profileFromToken builds a userProfile from a decoded Firebase token.
func profileFromToken(token *auth.Token) userProfile {
	p := userProfile{
		UID:           token.UID,
		EmailVerified: token.Firebase.SignInProvider != "",
	}
	if v, ok := token.Claims["email"].(string); ok {
		p.Email = v
	}
	if v, ok := token.Claims["name"].(string); ok {
		p.Name = v
	}
	if v, ok := token.Claims["picture"].(string); ok {
		p.Picture = v
	}
	// email_verified claim
	if v, ok := token.Claims["email_verified"].(bool); ok {
		p.EmailVerified = v
	}
	return p
}

// PostVerify godoc
// POST /auth/verify
// Verifies the Firebase ID token and returns the user profile.
func PostVerify(c *gin.Context) {
	token, _ := c.Get(middleware.GetUserKey())
	decoded := token.(*auth.Token)
	c.JSON(http.StatusOK, profileFromToken(decoded))
}

// GetMe godoc
// GET /auth/me
// Protected — returns the authenticated user's profile.
func GetMe(c *gin.Context) {
	token, _ := c.Get(middleware.GetUserKey())
	decoded := token.(*auth.Token)
	c.JSON(http.StatusOK, profileFromToken(decoded))
}

// PostLogout godoc
// POST /auth/logout
// Revokes all refresh tokens for the authenticated user.
func PostLogout(c *gin.Context) {
	token, _ := c.Get(middleware.GetUserKey())
	decoded := token.(*auth.Token)

	if err := firebaseclient.Client.RevokeRefreshTokens(context.Background(), decoded.UID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to revoke tokens"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "signed out successfully"})
}

// Health godoc
// GET /health
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		// Simple way to get current time without importing extra
		"service": "deeptrack-ai-backend",
	})
}


