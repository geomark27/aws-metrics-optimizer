package cache

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

type CostCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewCostCache(addr string, ttl time.Duration) (*CostCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		PoolSize: 10,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}

	return &CostCache{client: client, ttl: ttl}, nil
}

func (c *CostCache) Get(ctx context.Context, key string) (float64, bool, error) {
	val, err := c.client.Get(ctx, "Cost:"+key).Float64()
	if err == redis.Nil {
		return 0, false, nil
	}
	return val, true, err
}

func (c *CostCache) Set(ctx context.Context, key string, value float64) error {
	return c.client.Set(ctx, "Cost:"+key, value, c.ttl).Err()
}

func (c *CostCache) Close() error {
	return c.client.Close()
}
