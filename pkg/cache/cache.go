package cache

import (
	"context"
	"time"

	"github.com/go-redis/cache/v9"
	"github.com/redis/go-redis/v9"
)

// Cache -.
type Cache struct {
	cache *cache.Cache
}

// New initializes a new Cache manager.
func New(redisClient *redis.Client) *Cache {
	return &Cache{
		cache: cache.New(&cache.Options{
			Redis: redisClient,
		}),
	}
}

// Set stores a value in the cache.
func (c *Cache) Set(ctx context.Context, key string, value any, duration time.Duration) error {
	return c.cache.Set(&cache.Item{
		Ctx:   ctx,
		Key:   key,
		Value: value,
		TTL:   duration,
	})
}

// Get retrieves a value from the cache.
func (c *Cache) Get(ctx context.Context, key string, value any) error {
	return c.cache.Get(ctx, key, value)
}

// Delete removes a value from the cache.
func (c *Cache) Delete(ctx context.Context, key string) error {
	return c.cache.Delete(ctx, key)
}
