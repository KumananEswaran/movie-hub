package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

const idleAfter = 10 * time.Minute

type client struct {
	limiter *rate.Limiter
	seen    time.Time
}

// RateLimit allows each key a burst of requests, refilled one per interval.
func RateLimit(every time.Duration, burst int, key func(*gin.Context) string) gin.HandlerFunc {
	var (
		mu        sync.Mutex
		clients   = map[string]*client{}
		lastSweep = time.Now()
	)

	allow := func(ip string) bool {
		// Requests run on separate goroutines, and Go maps aren't safe for concurrent use.
		mu.Lock()
		defer mu.Unlock()

		now := time.Now()
		if now.Sub(lastSweep) > idleAfter {
			for key, c := range clients {
				if now.Sub(c.seen) > idleAfter {
					delete(clients, key)
				}
			}
			lastSweep = now
		}

		c, ok := clients[ip]
		if !ok {
			c = &client{limiter: rate.NewLimiter(rate.Every(every), burst)}
			clients[ip] = c
		}
		c.seen = now
		return c.limiter.Allow()
	}

	return func(c *gin.Context) {
		if !allow(key(c)) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Too many attempts, try again shortly"})
			return
		}
		c.Next()
	}
}
