package middleware

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// LoggingMiddleware creates a middleware for logging HTTP requests and responses
func LoggingMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	})
}

// DetailedLoggingMiddleware creates a more detailed logging middleware
func DetailedLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Start timer
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Log request
		log.Printf("Started %s %s for %s", c.Request.Method, path, c.ClientIP())
		
		// Log request headers (excluding sensitive ones)
		for name, values := range c.Request.Header {
			if name != "Authorization" && name != "Cookie" {
				for _, value := range values {
					log.Printf("  %s: %s", name, value)
				}
			}
		}

		// Process request
		c.Next()

		// Log response
		latency := time.Since(start)
		if raw != "" {
			path = path + "?" + raw
		}

		log.Printf("Completed %d %s in %v for %s %s",
			c.Writer.Status(),
			http.StatusText(c.Writer.Status()),
			latency,
			c.Request.Method,
			path,
		)

		// Log errors if any
		if len(c.Errors) > 0 {
			log.Printf("Errors: %v", c.Errors)
		}
	}
}

// RequestResponseLoggingMiddleware logs both request and response bodies (use with caution in production)
func RequestResponseLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Log request
		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		// Create a custom response writer to capture response body
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		start := time.Now()
		
		log.Printf("Request: %s %s", c.Request.Method, c.Request.URL.Path)
		if len(requestBody) > 0 && len(requestBody) < 1024 { // Only log small request bodies
			log.Printf("Request Body: %s", string(requestBody))
		}

		c.Next()

		latency := time.Since(start)
		log.Printf("Response: %d in %v", c.Writer.Status(), latency)
		
		if blw.body.Len() < 1024 { // Only log small response bodies
			log.Printf("Response Body: %s", blw.body.String())
		}
	}
}

// bodyLogWriter is a custom response writer that captures the response body
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// StructuredLoggingMiddleware creates a middleware for structured JSON logging
func StructuredLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		if raw != "" {
			path = path + "?" + raw
		}

		// Create structured log entry
		logEntry := map[string]interface{}{
			"timestamp":   start.Format(time.RFC3339),
			"method":      c.Request.Method,
			"path":        path,
			"status_code": c.Writer.Status(),
			"latency_ms":  latency.Milliseconds(),
			"client_ip":   c.ClientIP(),
			"user_agent":  c.Request.UserAgent(),
			"referer":     c.Request.Referer(),
		}

		// Add user info if available
		if userID, exists := c.Get("userID"); exists {
			logEntry["user_id"] = userID
		}

		// Add errors if any
		if len(c.Errors) > 0 {
			logEntry["errors"] = c.Errors.Errors()
		}

		// Log as JSON (you might want to use a proper JSON logger like logrus or zap)
		log.Printf("HTTP Request: %+v", logEntry)
	}
}