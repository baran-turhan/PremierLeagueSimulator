package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"premierleaguesimulator/internal/model"
)

// NewSeasonRepository creates a PostgreSQL-backed season repository.
func NewSeasonRepository(db *sql.DB) interface {
	SeasonReader
	SeasonWriter
} {
	return &seasonRepository{db: db}
}

type seasonRepository struct {
	db *sql.DB
}

func (r *seasonRepository) CreateSeason(ctx context.Context, totalWeeks int, status string) (model.Season, error) {
	const query = `
		INSERT INTO seasons (current_week, total_weeks, status)
		VALUES (0, $1, $2)
		RETURNING id, current_week, total_weeks, status, created_at, updated_at`

	season := model.Season{}
	err := r.db.QueryRowContext(ctx, query, totalWeeks, status).Scan(
		&season.ID,
		&season.CurrentWeek,
		&season.TotalWeeks,
		&season.Status,
		&season.CreatedAt,
		&season.UpdatedAt,
	)
	if err != nil {
		return model.Season{}, fmt.Errorf("create season failed: %w", err)
	}

	return season, nil
}

func (r *seasonRepository) GetLatestSeason(ctx context.Context) (model.Season, error) {
	const query = `
		SELECT id, current_week, total_weeks, status, created_at, updated_at
		FROM seasons
		ORDER BY id DESC
		LIMIT 1`

	season := model.Season{}
	err := r.db.QueryRowContext(ctx, query).Scan(
		&season.ID,
		&season.CurrentWeek,
		&season.TotalWeeks,
		&season.Status,
		&season.CreatedAt,
		&season.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Season{}, sql.ErrNoRows
		}
		return model.Season{}, fmt.Errorf("get latest season failed: %w", err)
	}

	return season, nil
}

func (r *seasonRepository) GetSeasonByID(ctx context.Context, seasonID int64) (model.Season, error) {
	const query = `
		SELECT id, current_week, total_weeks, status, created_at, updated_at
		FROM seasons
		WHERE id = $1`

	season := model.Season{}
	err := r.db.QueryRowContext(ctx, query, seasonID).Scan(
		&season.ID,
		&season.CurrentWeek,
		&season.TotalWeeks,
		&season.Status,
		&season.CreatedAt,
		&season.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Season{}, sql.ErrNoRows
		}
		return model.Season{}, fmt.Errorf("get season by id failed: %w", err)
	}

	return season, nil
}

func (r *seasonRepository) UpdateSeasonProgress(ctx context.Context, seasonID int64, currentWeek int, status string) error {
	const query = `
		UPDATE seasons
		SET current_week = $1,
		    status = $2
		WHERE id = $3`

	result, err := r.db.ExecContext(ctx, query, currentWeek, status, seasonID)
	if err != nil {
		return fmt.Errorf("update season progress failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update season progress rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
