package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter represents a simple in-memory rate limiter
type RateLimiter struct {
	visitors map[string]*Visitor
	mu       sync.RWMutex
	rate     time.Duration
	burst    int
}

// Visitor represents a client with rate limiting info
type Visitor struct {
	limiter  *TokenBucket
	lastSeen time.Time
}

// TokenBucket implements a simple token bucket algorithm
type TokenBucket struct {
	tokens    int
	capacity  int
	refillRate time.Duration
	lastRefill time.Time
	mu        sync.Mutex
}

// NewTokenBucket creates a new token bucket
func NewTokenBucket(capacity int, refillRate time.Duration) *TokenBucket {
	return &TokenBucket{
		tokens:     capacity,
		capacity:   capacity,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.lastRefill)
	
	// Refill tokens based on elapsed time
	tokensToAdd := int(elapsed / tb.refillRate)
	if tokensToAdd > 0 {
		tb.tokens += tokensToAdd
		if tb.tokens > tb.capacity {
			tb.tokens = tb.capacity
		}
		tb.lastRefill = now
	}

	// Check if we have tokens available
	if tb.tokens > 0 {
		tb.tokens--
		return true
	}

	return false
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(rate time.Duration, burst int) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*Visitor),
		rate:     rate,
		burst:    burst,
	}

	// Start cleanup goroutine
	go rl.cleanupVisitors()

	return rl
}

// getVisitor gets or creates a visitor for the given IP
func (rl *RateLimiter) getVisitor(ip string) *Visitor {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	visitor, exists := rl.visitors[ip]
	if !exists {
		visitor = &Visitor{
			limiter:  NewTokenBucket(rl.burst, rl.rate),
			lastSeen: time.Now(),
		}
		rl.visitors[ip] = visitor
	}

	visitor.lastSeen = time.Now()
	return visitor
}

// cleanupVisitors removes old visitors to prevent memory leaks
func (rl *RateLimiter) cleanupVisitors() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rl.mu.Lock()
			for ip, visitor := range rl.visitors {
				if time.Since(visitor.lastSeen) > time.Hour {
					delete(rl.visitors, ip)
				}
			}
			rl.mu.Unlock()
		}
	}
}

// RateLimitMiddleware creates a rate limiting middleware
func RateLimitMiddleware(requestsPerMinute int) gin.HandlerFunc {
	rateLimiter := NewRateLimiter(time.Minute/time.Duration(requestsPerMinute), requestsPerMinute)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		visitor := rateLimiter.getVisitor(ip)

		if !visitor.limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "Rate limit exceeded",
				"message": "Too many requests. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RateLimitConfig represents rate limiting configuration
type RateLimitConfig struct {
	RequestsPerMinute int
	BurstSize         int
	SkipSuccessful    bool
	SkipClientErrors  bool
	KeyGenerator      func(*gin.Context) string
}

// RateLimitWithConfig creates a rate limiting middleware with custom configuration
func RateLimitWithConfig(config RateLimitConfig) gin.HandlerFunc {
	if config.RequestsPerMinute <= 0 {
		config.RequestsPerMinute = 60 // Default to 60 requests per minute
	}
	if config.BurstSize <= 0 {
		config.BurstSize = config.RequestsPerMinute
	}
	if config.KeyGenerator == nil {
		config.KeyGenerator = func(c *gin.Context) string {
			return c.ClientIP()
		}
	}

	rateLimiter := NewRateLimiter(
		time.Minute/time.Duration(config.RequestsPerMinute),
		config.BurstSize,
	)

	return func(c *gin.Context) {
		key := config.KeyGenerator(c)
		visitor := rateLimiter.getVisitor(key)

		if !visitor.limiter.Allow() {
			c.Header("X-RateLimit-Limit", string(rune(config.RequestsPerMinute)))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", string(rune(time.Now().Add(time.Minute).Unix())))

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "Rate limit exceeded",
				"message": "Too many requests. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()

		// Skip counting certain responses if configured
		if config.SkipSuccessful && c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
			// Add token back for successful requests if configured
			visitor.limiter.mu.Lock()
			if visitor.limiter.tokens < visitor.limiter.capacity {
				visitor.limiter.tokens++
			}
			visitor.limiter.mu.Unlock()
		}

		if config.SkipClientErrors && c.Writer.Status() >= 400 && c.Writer.Status() < 500 {
			// Add token back for client errors if configured
			visitor.limiter.mu.Lock()
			if visitor.limiter.tokens < visitor.limiter.capacity {
				visitor.limiter.tokens++
			}
			visitor.limiter.mu.Unlock()
		}
	}
}

// IPBasedRateLimit creates a simple IP-based rate limiter
func IPBasedRateLimit(requestsPerMinute int) gin.HandlerFunc {
	return RateLimitMiddleware(requestsPerMinute)
}

// UserBasedRateLimit creates a user-based rate limiter (requires authentication)
func UserBasedRateLimit(requestsPerMinute int) gin.HandlerFunc {
	return RateLimitWithConfig(RateLimitConfig{
		RequestsPerMinute: requestsPerMinute,
		KeyGenerator: func(c *gin.Context) string {
			if userID, exists := c.Get("userID"); exists {
				return userID.(string)
			}
			return c.ClientIP() // Fallback to IP if no user
		},
	})
}