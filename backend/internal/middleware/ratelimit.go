package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"ichibango-backend/internal/response"
)

// RateLimit lets each client IP make at most limit requests per window.
// Counts live in memory, so they reset on restart and are per server instance.
func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	type counter struct {
		count int
		reset time.Time
	}
	var (
		mu        sync.Mutex
		counters  = map[string]*counter{}
		lastSweep = time.Now()
	)

	return func(c *gin.Context) {
		now := time.Now()
		ip := c.ClientIP()

		mu.Lock()
		if now.Sub(lastSweep) > window {
			for k, v := range counters {
				if now.After(v.reset) {
					delete(counters, k)
				}
			}
			lastSweep = now
		}
		ct := counters[ip]
		if ct == nil || now.After(ct.reset) {
			ct = &counter{reset: now.Add(window)}
			counters[ip] = ct
		}
		ct.count++
		over := ct.count > limit
		retryAfter := ct.reset.Sub(now)
		mu.Unlock()

		if over {
			c.Header("Retry-After", strconv.Itoa(int(retryAfter.Seconds())+1))
			response.AbortError(c, http.StatusTooManyRequests, "嘗試次數過多，請稍後再試")
			return
		}
		c.Next()
	}
}
