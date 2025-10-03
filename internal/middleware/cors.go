package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORSMiddleware creates a middleware for handling CORS
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		
		// Allow specific origins or all origins for development
		// In production, you should specify exact origins
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
		} else {
			c.Header("Access-Control-Allow-Origin", "*")
		}
		
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Max-Age", "86400") // 24 hours

		// Handle preflight requests
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// CORSConfig represents CORS configuration
type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
	MaxAge           int
}

// CORSWithConfig creates a CORS middleware with custom configuration
func CORSWithConfig(config CORSConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		
		// Check if origin is allowed
		allowedOrigin := "*"
		if len(config.AllowedOrigins) > 0 {
			allowedOrigin = ""
			for _, allowedOrig := range config.AllowedOrigins {
				if allowedOrig == origin || allowedOrig == "*" {
					allowedOrigin = origin
					break
				}
			}
			if allowedOrigin == "" {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
		}
		
		c.Header("Access-Control-Allow-Origin", allowedOrigin)
		
		// Set allowed methods
		methods := "GET, POST, PUT, PATCH, DELETE, OPTIONS"
		if len(config.AllowedMethods) > 0 {
			methods = ""
			for i, method := range config.AllowedMethods {
				if i > 0 {
					methods += ", "
				}
				methods += method
			}
		}
		c.Header("Access-Control-Allow-Methods", methods)
		
		// Set allowed headers
		headers := "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With"
		if len(config.AllowedHeaders) > 0 {
			headers = ""
			for i, header := range config.AllowedHeaders {
				if i > 0 {
					headers += ", "
				}
				headers += header
			}
		}
		c.Header("Access-Control-Allow-Headers", headers)
		
		// Set credentials
		if config.AllowCredentials {
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		
		// Set max age
		maxAge := "86400" // 24 hours default
		if config.MaxAge > 0 {
			maxAge = string(rune(config.MaxAge))
		}
		c.Header("Access-Control-Max-Age", maxAge)

		// Handle preflight requests
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}