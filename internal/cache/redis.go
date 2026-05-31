package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

const defaultTTL = 24 * time.Hour

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(addr string) *RedisCache {
	return &RedisCache{
		client: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

func (c *RedisCache) key(code string) string {
	return fmt.Sprintf("url:%s", code)
}

func (c *RedisCache) Get(ctx context.Context, code string) (string, bool) {
	val, err := c.client.Get(ctx, c.key(code)).Result()
	if err != nil {
		return "", false
	}
	return val, true
}

// Set caches the long URL for the given code. TTL defaults to 24 h.
func (c *RedisCache) Set(ctx context.Context, code, longURL string, ttl time.Duration) error {
	if ttl == 0 {
		ttl = defaultTTL
	}
	return c.client.Set(ctx, c.key(code), longURL, ttl).Err()
}

func (c *RedisCache) Delete(ctx context.Context, code string) error {
	return c.client.Del(ctx, c.key(code)).Err()
}

func (c *RedisCache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}
