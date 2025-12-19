package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIKeyAuth provides simple API key authentication middleware
// In production, this would use a proper authentication system
func APIKeyAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")

		// TODO: In production, validate against a database or key management service
		// For demo purposes, we accept a simple static key or allow empty for testing
		validKeys := map[string]bool{
			"demo-api-key-12345": true,
			"test-key":           true,
		}

		// Allow empty key for development/testing
		if apiKey == "" {
			c.Next()
			return
		}

		if !validKeys[apiKey] {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid API key",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

