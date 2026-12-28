package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/abidalfrz/math-handwritten/internal/domain"
)

type redisPredictionCache struct {
	client *redis.Client
}

func NewPredictionCache(client *redis.Client) domain.PredictionCache {
	return &redisPredictionCache{client: client}
}

func listKey(limit int) string {
	return fmt.Sprintf("predictions:list:%d", limit)
}

func itemKey(id int64) string {
	return fmt.Sprintf("predictions:id:%d", id)
}

func (c *redisPredictionCache) GetList(ctx context.Context, limit int) ([]*domain.Prediction, error) {
	raw, err := c.client.Get(ctx, listKey(limit)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, domain.ErrCacheMiss
		}
		return nil, fmt.Errorf("cache.GetList: %w", err)
	}

	var preds []*domain.Prediction
	if err := json.Unmarshal(raw, &preds); err != nil {
		return nil, fmt.Errorf("cache.GetList unmarshal: %w", err)
	}
	return preds, nil
}

func (c *redisPredictionCache) SetList(ctx context.Context, limit int, preds []*domain.Prediction, ttl time.Duration) error {
	raw, err := json.Marshal(preds)
	if err != nil {
		return fmt.Errorf("cache.SetList marshal: %w", err)
	}
	if err := c.client.Set(ctx, listKey(limit), raw, ttl).Err(); err != nil {
		return fmt.Errorf("cache.SetList set: %w", err)
	}
	return nil
}

func (c *redisPredictionCache) GetByID(ctx context.Context, id int64) (*domain.Prediction, error) {
	raw, err := c.client.Get(ctx, itemKey(id)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, domain.ErrCacheMiss
		}
		return nil, fmt.Errorf("cache.GetByID: %w", err)
	}

	var pred domain.Prediction
	if err := json.Unmarshal(raw, &pred); err != nil {
		return nil, fmt.Errorf("cache.GetByID unmarshal: %w", err)
	}
	return &pred, nil
}

func (c *redisPredictionCache) SetByID(ctx context.Context, pred *domain.Prediction, ttl time.Duration) error {
	raw, err := json.Marshal(pred)
	if err != nil {
		return fmt.Errorf("cache.SetByID marshal: %w", err)
	}
	if err := c.client.Set(ctx, itemKey(pred.ID), raw, ttl).Err(); err != nil {
		return fmt.Errorf("cache.SetByID set: %w", err)
	}
	return nil
}

func (c *redisPredictionCache) InvalidateLists(ctx context.Context) error {
	var cursor uint64
	for {
		keys, nextCursor, err := c.client.Scan(ctx, cursor, "predictions:list:*", 100).Result()
		if err != nil {
			return fmt.Errorf("cache.InvalidateLists scan: %w", err)
		}
		if len(keys) > 0 {
			if err := c.client.Del(ctx, keys...).Err(); err != nil {
				return fmt.Errorf("cache.InvalidateLists del: %w", err)
			}
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}
