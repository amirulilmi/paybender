package utils

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"strings"
)

// GetRequestID extracts request ID from gin context or generates a new one
func GetRequestID(c *gin.Context) string {
	// Try to get from context first
	if requestID, exists := c.Get("request_id"); exists {
		if rid, ok := requestID.(string); ok {
			return rid
		}
	}

	// Try to get from headers
	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		return requestID
	}

	// Generate a new request ID
	requestID := uuid.New().String()
	c.Set("request_id", requestID)
	return requestID
}

// GetUserID extracts user ID from gin context
func GetUserID(c *gin.Context) uuid.UUID {
	// Try to get from context first (set by auth middleware)
	if userID, exists := c.Get("user_id"); exists {
		if uid, ok := userID.(uuid.UUID); ok {
			return uid
		}
		if uid, ok := userID.(string); ok {
			if parsedUID, err := uuid.Parse(uid); err == nil {
				return parsedUID
			}
		}
	}

	// Try to get from custom header
	if userID := c.GetHeader("X-User-ID"); userID != "" {
		if parsedUID, err := uuid.Parse(userID); err == nil {
			return parsedUID
		}
	}

	return uuid.Nil
}

// GetUserIDFromContext extracts user ID from standard context
func GetUserIDFromContext(ctx context.Context) uuid.UUID {
	// Try to get user ID from context
	if userID, ok := ctx.Value("user_id").(uuid.UUID); ok {
		return userID
	}

	if userIDStr, ok := ctx.Value("user_id").(string); ok {
		if userID, err := uuid.Parse(userIDStr); err == nil {
			return userID
		}
	}

	return uuid.Nil
}

// GetClientIP extracts the client IP address from gin context
func GetClientIP(c *gin.Context) string {
	// Check X-Forwarded-For header
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}

	// Check X-Real-IP header
	if xri := c.GetHeader("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to ClientIP from gin
	return c.ClientIP()
}

// GetUserAgent extracts user agent from gin context
func GetUserAgent(c *gin.Context) string {
	return c.GetHeader("User-Agent")
}

// SetUserContext sets user information in gin context
func SetUserContext(c *gin.Context, userID uuid.UUID, email string) {
	c.Set("user_id", userID)
	c.Set("user_email", email)
}

// GetUserEmail extracts user email from gin context
func GetUserEmail(c *gin.Context) string {
	if email, exists := c.Get("user_email"); exists {
		if e, ok := email.(string); ok {
			return e
		}
	}
	return ""
}