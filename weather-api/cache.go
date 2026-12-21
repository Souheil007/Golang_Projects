package weatherapi

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrCacheMiss is returned when a key is not found in the cache.
var ErrCacheMiss = errors.New("cache miss")

type Cache interface {
	Get(ctx context.Context, key string) (WeatherResponse, error)
	Set(ctx context.Context, key string, value WeatherResponse, ttl time.Duration) error
}

type RedisCache struct {
	client *redis.Client
}

// NewRedisCache accepts either a Redis URL (e.g. "redis://localhost:6379/0")
// or a plain host:port address (e.g. "localhost:6379").
func NewRedisCache(redisURL string) (*RedisCache, error) {
	var opts *redis.Options
	if strings.HasPrefix(redisURL, "redis://") || strings.HasPrefix(redisURL, "rediss://") {
		var err error
		opts, err = redis.ParseURL(redisURL)
		if err != nil {
			return nil, err
		}
	} else {
		opts = &redis.Options{Addr: redisURL}
	}

	return &RedisCache{
		client: redis.NewClient(opts),
	}, nil
}

func (r *RedisCache) Get(ctx context.Context, key string) (WeatherResponse, error) {
	data, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return WeatherResponse{}, ErrCacheMiss
		}
		return WeatherResponse{}, err
	}

	var weather WeatherResponse
	if err := json.Unmarshal(data, &weather); err != nil {
		return WeatherResponse{}, err
	}
	return weather, nil
}

func (r *RedisCache) Set(ctx context.Context, key string, value WeatherResponse, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, key, data, ttl).Err()
}

func (r *RedisCache) Close() error {
	return r.client.Close()
}
