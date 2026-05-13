package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// New initializes a new Redis client.
func New(url string) (*redis.Client, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("pkg - redis - New - redis.ParseURL: %w", err)
	}

	client := redis.NewClient(opts)

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("pkg - redis - New - client.Ping: %w", err)
	}

	return client, nil
}
