package ratelimit

import (
	"context"

	"github.com/go-redis/redis_rate/v10"
	"github.com/qury53/GC_learn/platform/redis"
)

type Limiter struct {
	rl *redis_rate.Limiter
}

func New(rdb *redis.Client) *Limiter {
	return &Limiter{rl: redis_rate.NewLimiter(rdb.Raw())}
}

func (l *Limiter) Allow(ctx context.Context, key string, limit redis_rate.Limit) (*redis_rate.Result, error) {
	return l.rl.Allow(ctx, key, limit)
}

func (l *Limiter) AllowN(ctx context.Context, key string, limit redis_rate.Limit, n int) (*redis_rate.Result, error) {
	return l.rl.AllowN(ctx, key, limit, n)
}
