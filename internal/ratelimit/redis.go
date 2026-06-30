package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Limiter struct {
	client *redis.Client
}

func New(redisURL string) (*Limiter, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(opt)
	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}
	return &Limiter{client: client}, nil
}

// Allow returns true if the key is under max events per window.
func (l *Limiter) Allow(ctx context.Context, key string, max int, window time.Duration) (bool, error) {
	if l == nil || l.client == nil {
		return true, nil
	}
	pipe := l.client.TxPipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, window)
	if _, err := pipe.Exec(ctx); err != nil {
		return true, err
	}
	count, err := incr.Result()
	if err != nil {
		return true, err
	}
	return count <= int64(max), nil
}

func WidgetChatKey(widgetID, ip string) string {
	return fmt.Sprintf("rl:widget:%s:%s", widgetID, ip)
}

func TenantChatKey(tenantID, ip string) string {
	return fmt.Sprintf("rl:chat:%s:%s", tenantID, ip)
}
