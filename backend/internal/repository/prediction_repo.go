package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/abidalfrz/math-handwritten/internal/domain"
)

type postgresPredictionRepo struct {
	db *sql.DB
}

func NewPredictionRepository(db *sql.DB) domain.PredictionRepository {
	return &postgresPredictionRepo{db: db}
}

func (r *postgresPredictionRepo) Create(ctx context.Context, p *domain.Prediction) (*domain.Prediction, error) {
	const query = `
		INSERT INTO predictions (filename, predicted_label, confidence, model_version)
		VALUES ($1, $2, $3, $4)
		RETURNING id, filename, predicted_label, confidence, model_version, created_at
	`
	var saved domain.Prediction
	err := r.db.QueryRowContext(ctx, query,
		p.Filename, p.PredictedLabel, p.Confidence, p.ModelVersion,
	).Scan(
		&saved.ID,
		&saved.Filename,
		&saved.PredictedLabel,
		&saved.Confidence,
		&saved.ModelVersion,
		&saved.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("repository.Create: %w", err)
	}
	return &saved, nil
}

func (r *postgresPredictionRepo) FindByID(ctx context.Context, id int64) (*domain.Prediction, error) {
	const query = `
		SELECT id, filename, predicted_label, confidence, model_version, created_at
		FROM predictions
		WHERE id = $1
	`
	var p domain.Prediction
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID,
		&p.Filename,
		&p.PredictedLabel,
		&p.Confidence,
		&p.ModelVersion,
		&p.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repository.FindByID id=%d: %w", id, domain.ErrPredictionNotFound)
		}
		return nil, fmt.Errorf("repository.FindByID id=%d: %w", id, err)
	}
	return &p, nil
}

func (r *postgresPredictionRepo) FindAll(ctx context.Context, limit int) ([]*domain.Prediction, error) {
	const query = `
		SELECT id, filename, predicted_label, confidence, model_version, created_at
		FROM predictions
		ORDER BY created_at DESC
		LIMIT $1
	`
	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("repository.FindAll: %w", err)
	}
	defer rows.Close()

	var results []*domain.Prediction
	for rows.Next() {
		var p domain.Prediction
		if err := rows.Scan(
			&p.ID,
			&p.Filename,
			&p.PredictedLabel,
			&p.Confidence,
			&p.ModelVersion,
			&p.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("repository.FindAll scan: %w", err)
		}
		results = append(results, &p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository.FindAll rows: %w", err)
	}
	return results, nil
}