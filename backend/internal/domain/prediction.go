package domain

import (
	"context"
	"errors"
	"io"
	"time"
)

var (
	ErrPredictionNotFound = errors.New("prediction not found")
	ErrInvalidFile = errors.New("invalid type of file")
	ErrAIServiceFailed = errors.New("AI service failed to process the request")
	ErrInvalidRequest = errors.New("invalid request")
)

type Prediction struct {
	ID             int64     `json:"id"`
	Filename	   string    `json:"filename"`
	PredictedLabel string    `json:"predicted_label"`
	Confidence     float64   `json:"confidence"`
	ModelVersion   string    `json:"model_version"`
	CreatedAt      time.Time `json:"created_at"`
}

type AIResponse struct {
	Prediction   string  `json:"prediction"`
	Confidence   float64 `json:"confidence"`
	ModelVersion string  `json:"model_version"`
}

type AIClient interface {
	Predict(ctx context.Context, filename string, file io.Reader) (*AIResponse, error)
}

type PredictionRepository interface {
	Create(ctx context.Context, p *Prediction) (*Prediction, error)
	FindByID(ctx context.Context, id int64) (*Prediction, error)
	FindAll(ctx context.Context, limit int) ([]*Prediction, error)
}

type PredictionService interface {
	PredictAndSave(ctx context.Context, filename string, file io.Reader) (*Prediction, error)
	GetByID(ctx context.Context, id int64) (*Prediction, error)
	List(ctx context.Context, limit int) ([]*Prediction, error)
}