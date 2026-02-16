package ratelimit

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

type redisClient interface {
	Incr(ctx context.Context, key string) *redis.IntCmd
	Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd
}

type RedisStore struct {
	rdb redisClient
}

func NewRedisStore(rdb redisClient) *RedisStore {
	return &RedisStore{rdb: rdb}
}

func (s *RedisStore) Allow(key string, limit int, ttl time.Duration) (bool, error) {
	ctx := context.Background()

	count, err := s.rdb.Incr(ctx, key).Result()
	if err != nil {
		return false, err
	}
	if count == 1 {
		_ = s.rdb.Expire(ctx, key, ttl).Err()
	}
	return count <= int64(limit), nil
}
