package service

import (
	"context"
	"fmt"
	"io"

	"github.com/abidalfrz/math-handwritten/internal/domain"
)

type predictionService struct {
	repo     domain.PredictionRepository
	aiClient domain.AIClient
}

func NewPredictionService(repo domain.PredictionRepository, aiClient domain.AIClient) domain.PredictionService {
	return &predictionService{
		repo:     repo,
		aiClient: aiClient,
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
		ModelVersion:   aiResp.ModelVersion,
	}
	return s.repo.Create(ctx, pred)
}

func (s *predictionService) GetByID(ctx context.Context, id int64) (*domain.Prediction, error) {
	if id <= 0 {
		return nil, fmt.Errorf("service.GetByID: %w", domain.ErrInvalidRequest)
	}
	return s.repo.FindByID(ctx, id)
}

func (s *predictionService) List(ctx context.Context, limit int) ([]*domain.Prediction, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.repo.FindAll(ctx, limit)
}