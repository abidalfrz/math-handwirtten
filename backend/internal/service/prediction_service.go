package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/abidalfrz/math-handwritten/internal/domain"
)

const (
	listCacheTTL = 2 * time.Minute
	itemCacheTTL = 10 * time.Minute
)

type predictionService struct {
	repo     domain.PredictionRepository
	aiClient domain.AIClient
	cache    domain.PredictionCache
}

func NewPredictionService(
	repo domain.PredictionRepository,
	aiClient domain.AIClient,
	cache domain.PredictionCache,
) domain.PredictionService {
	return &predictionService{
		repo:     repo,
		aiClient: aiClient,
		cache:    cache,
	}
}

func (s *predictionService) PredictAndSave(ctx context.Context, filename string, file io.Reader) (*domain.Prediction, error) {
	aiResp, err := s.aiClient.Predict(ctx, filename, file)
	if err != nil {
		return nil, fmt.Errorf("service.PredictAndSave ai: %w", err)
	}

	pred := &domain.Prediction{
		Filename:       filename,
		PredictedLabel: aiResp.Prediction,
		Confidence:     aiResp.Confidence,
	}

	saved, err := s.repo.Create(ctx, pred)
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		if err := s.cache.InvalidateLists(ctx); err != nil {
			slog.Warn("failed to invalidate prediction list cache", "err", err)
		}
	}

	return saved, nil
}

func (s *predictionService) GetByID(ctx context.Context, id int64) (*domain.Prediction, error) {
	if id <= 0 {
		return nil, fmt.Errorf("service.GetByID: %w", domain.ErrInvalidRequest)
	}

	if s.cache != nil {
		cached, err := s.cache.GetByID(ctx, id)
		if err == nil {
			slog.Info("cache hit", "resource", "prediction", "id", id)
			return cached, nil
		}
		if !errors.Is(err, domain.ErrCacheMiss) {
			slog.Warn("redis GetByID error, falling back to db", "err", err)
		}
	}

	pred, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		if err := s.cache.SetByID(ctx, pred, itemCacheTTL); err != nil {
			slog.Warn("redis SetByID error", "err", err)
		}
	}

	return pred, nil
}

func (s *predictionService) List(ctx context.Context, limit int) ([]*domain.Prediction, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	if s.cache != nil {
		cached, err := s.cache.GetList(ctx, limit)
		if err == nil {
			slog.Info("cache hit", "resource", "predictions_list", "limit", limit)
			return cached, nil
		}
		if !errors.Is(err, domain.ErrCacheMiss) {
			slog.Warn("redis GetList error, falling back to db", "err", err)
		}
	}

	preds, err := s.repo.FindAll(ctx, limit)
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		if err := s.cache.SetList(ctx, limit, preds, listCacheTTL); err != nil {
			slog.Warn("redis SetList error", "err", err)
		}
	}

	return preds, nil
}