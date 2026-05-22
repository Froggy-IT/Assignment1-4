package idempotency

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	statusProcessing = "PROCESSING"
	statusSent       = "SENT"
)

type RedisStore struct {
	client       *redis.Client
	processedTTL time.Duration
	lockTTL      time.Duration
}

func NewRedisStore(client *redis.Client, processedTTL time.Duration, lockTTL time.Duration) *RedisStore {
	return &RedisStore{
		client:       client,
		processedTTL: processedTTL,
		lockTTL:      lockTTL,
	}
}

func (s *RedisStore) IsSent(ctx context.Context, paymentID string) (bool, error) {
	status, err := s.client.Get(ctx, key(paymentID)).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return status == statusSent, nil
}

func (s *RedisStore) TryStart(ctx context.Context, paymentID string) (bool, error) {
	return s.client.SetNX(ctx, key(paymentID), statusProcessing, s.lockTTL).Result()
}

func (s *RedisStore) MarkSent(ctx context.Context, paymentID string) error {
	return s.client.Set(ctx, key(paymentID), statusSent, s.processedTTL).Err()
}

func (s *RedisStore) ClearProcessing(ctx context.Context, paymentID string) error {
	return s.client.Del(ctx, key(paymentID)).Err()
}

func key(paymentID string) string {
	return fmt.Sprintf("notification:payment:%s", paymentID)
}
