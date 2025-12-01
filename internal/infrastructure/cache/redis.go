// internal/infrastructure/cache/redis.go
package cache

import (
	"context"
	"fmt"
	config "job-matching/internal/config"
	"job-matching/internal/pkg/logger"

	"time"

	"github.com/go-redis/redis/v8"
)

type Service interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Delete(ctx context.Context, key string) error
	Ping(ctx context.Context) error
}

type RedisCache struct {
	client *redis.Client
	log    *logger.Logger
}

func NewRedis(cfg *config.RedisConfig, log *logger.Logger) (Service, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Info("✅ Redis connected successfully")

	return &RedisCache{
		client: client,
		log:    log,
	}, nil
}

func (r *RedisCache) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

func (r *RedisCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return r.client.Set(ctx, key, value, expiration).Err()
}

func (r *RedisCache) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

func (r *RedisCache) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// NullCache is a no-op cache implementation for when Redis is not available
type NullCache struct{}

func NewNullCache() Service {
	return &NullCache{}
}

func (n *NullCache) Get(ctx context.Context, key string) (string, error) {
	return "", redis.Nil
}

func (n *NullCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return nil
}

func (n *NullCache) Delete(ctx context.Context, key string) error {
	return nil
}

func (n *NullCache) Ping(ctx context.Context) error {
	return nil
}
