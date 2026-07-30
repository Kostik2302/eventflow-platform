package storage

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	client *redis.Client
}

func NewCache(addr string) *Cache {
	return &Cache{client: redis.NewClient(&redis.Options{Addr: addr})}
}

func (c *Cache) Close() error {
	return c.client.Close()
}

func (c *Cache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *Cache) MarkProcessed(ctx context.Context, id string, ttl time.Duration) (bool, error) {
	return c.client.SetNX(ctx, "processed:"+id, "1", ttl).Result()
}

func (c *Cache) Forget(ctx context.Context, id string) error {
	return c.client.Del(ctx, "processed:"+id).Err()
}
