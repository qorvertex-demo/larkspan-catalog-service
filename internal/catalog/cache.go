package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache keeps products for a short time; prices change rarely and the
// storefront asks for the same SKUs constantly.
type RedisCache struct {
	Client *redis.Client
	TTL    time.Duration
}

func cacheKey(sku string) string { return "catalog:product:" + sku }

func (c *RedisCache) Get(ctx context.Context, sku string) (*Product, error) {
	b, err := c.Client.Get(ctx, cacheKey(sku)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var p Product
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

func (c *RedisCache) Set(ctx context.Context, p *Product) error {
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return c.Client.Set(ctx, cacheKey(p.SKU), b, c.TTL).Err()
}

func (c *RedisCache) Delete(ctx context.Context, sku string) error {
	return c.Client.Del(ctx, cacheKey(sku)).Err()
}
