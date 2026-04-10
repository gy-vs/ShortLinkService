package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

func RateLimiter(rdb *redis.Client, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("rate_limit:%s", ip)
		ctx := context.Background()

		val, err := rdb.Get(ctx, key).Result()
		if err == redis.Nil {
			rdb.Set(ctx, key, "1", window).Err()
			c.Next()
			return
		} else if err != nil {
			c.Next()
			return
		}

		count, _ := strconv.Atoi(val)
		if count >= limit {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests. Please try again later."})
			c.Abort()
			return
		}

		rdb.Incr(ctx, key)
		c.Next()
	}
}
