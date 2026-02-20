package middleware

import (
	"fmt"
	"net/http"
	"time"

	"go_auth_pg/internal/db"

	"github.com/gin-gonic/gin"
)

type RateLimiterConfig struct {
	Redis     *db.Redis
	Requests  int
	Window    time.Duration
	KeyPrefix string
}

func RateLimit(cfg RateLimiterConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		if cfg.Redis == nil || cfg.Redis.Client == nil {
			c.Next()
			return
		}

		identifier := rateLimitIdentifier(c)
		if identifier == "" {
			identifier = "unknown"
		}

		route := c.FullPath()
		key := fmt.Sprintf("%s:%s:%s", cfg.KeyPrefix, route, identifier)

		ctx := c.Request.Context()

		count, err := cfg.Redis.Client.Incr(ctx, key).Result()
		if err != nil {
			c.Next()
			return
		}

		if count == 1 {
			cfg.Redis.Client.Expire(ctx, key, cfg.Window)
		}

		if count > int64(cfg.Requests) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Too many requests, please try again later",
			})
			return
		}

		c.Next()
	}
}

func rateLimitIdentifier(c *gin.Context) string {
	if userID, ok := GetUserID(c); ok && userID != "" {
		return "user:" + userID
	}

	ip := c.ClientIP()
	if ip != "" {
		return "ip:" + ip
	}

	return ""
}

