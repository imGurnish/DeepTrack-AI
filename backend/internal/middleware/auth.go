package middleware

import (
	"net/http"
	"strings"

	firebaseclient "github.com/deeptrack-ai/backend/internal/firebase"
	"github.com/gin-gonic/gin"
)

const userKey = "firebaseUser"

// VerifyToken is a Gin middleware that validates the Firebase ID token
// supplied in the Authorization: Bearer <token> header.
// On success it stores the decoded token under the key "firebaseUser".
func VerifyToken(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized: no token provided",
		})
		return
	}

	idToken := strings.TrimPrefix(authHeader, "Bearer ")

	token, err := firebaseclient.Client.VerifyIDToken(c.Request.Context(), idToken)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized: invalid or expired token",
		})
		return
	}

	c.Set(userKey, token)
	c.Next()
}

// GetUserKey returns the context key under which the decoded token is stored.
func GetUserKey() string { return userKey }
