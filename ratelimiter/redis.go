package ratelimiter

import (
	"context"

	"github.com/go-redis/redis_rate/v10"
	"github.com/redis/go-redis/v9"
)

type RedisRateLimiter struct {
	limiter *redis_rate.Limiter
	limit   redis_rate.Limit
}

func NewRedisRateLimiter(client *redis.Client, rps int) *RedisRateLimiter {
	limiter := redis_rate.NewLimiter(client)
	return &RedisRateLimiter{
		limiter: limiter,
		limit:   redis_rate.PerSecond(rps),
	}
}

func (r *RedisRateLimiter) Allow(ctx context.Context, key string) (bool, error) {
	res, err := r.limiter.Allow(ctx, key, r.limit)
	if err != nil {
		return false, err
	}
	return res.Allowed > 0, nil
}
