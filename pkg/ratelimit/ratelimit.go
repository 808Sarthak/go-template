package ratelimit

import (
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis_rate/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// Limiter -.
type Limiter struct {
	limiter *redis_rate.Limiter
}

// New initializes a new Rate Limiter.
func New(redisClient *redis.Client) *Limiter {
	return &Limiter{
		limiter: redis_rate.NewLimiter(redisClient),
	}
}

// Middleware returns a Fiber middleware for rate limiting.
func (l *Limiter) Middleware(limit int, period time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Use IP address as key for rate limiting
		key := c.IP()
		
		res, err := l.limiter.Allow(c.Context(), key, redis_rate.Limit{
			Rate:   limit,
			Period: period,
			Burst:  limit,
		})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Internal server error during rate limiting",
			})
		}

		// Set rate limit headers
		c.Set("X-RateLimit-Limit", strconv.Itoa(res.Limit.Rate))
		c.Set("X-RateLimit-Remaining", strconv.Itoa(res.Remaining))
		c.Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(res.RetryAfter).Unix(), 10))

		if res.Allowed <= 0 {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": fmt.Sprintf("Too many requests. Try again in %v", res.RetryAfter),
			})
		}

		return c.Next()
	}
}
