package repository

import (
	"context"
	"database/sql"
	"fmt"

	"premierleaguesimulator/internal/model"
)

// NewStandingRepository creates a PostgreSQL-backed standings repository.
func NewStandingRepository(db *sql.DB) interface {
	StandingReader
	StandingWriter
} {
	return &standingRepository{db: db}
}

type standingRepository struct {
	db *sql.DB
}

func (r *standingRepository) ReplaceStandingsForSeason(ctx context.Context, seasonID int64, standings []model.Standing) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("replace standings begin transaction failed: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if _, err := tx.ExecContext(ctx, `DELETE FROM standings WHERE season_id = $1`, seasonID); err != nil {
		return fmt.Errorf("replace standings delete failed: %w", err)
	}

	const insertQuery = `
		INSERT INTO standings (
			season_id,
			team_id,
			played,
			won,
			drawn,
			lost,
			goals_for,
			goals_against,
			points
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	stmt, err := tx.PrepareContext(ctx, insertQuery)
	if err != nil {
		return fmt.Errorf("replace standings prepare insert failed: %w", err)
	}
	defer stmt.Close()

	for _, standing := range standings {
		if _, err := stmt.ExecContext(
			ctx,
			seasonID,
			standing.TeamID,
			standing.Played,
			standing.Won,
			standing.Drawn,
			standing.Lost,
			standing.GoalsFor,
			standing.GoalsAgainst,
			standing.Points,
		); err != nil {
			return fmt.Errorf("replace standings insert failed: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("replace standings commit failed: %w", err)
	}

	return nil
}

func (r *standingRepository) ListStandingsBySeason(ctx context.Context, seasonID int64) ([]model.Standing, error) {
	const query = `
		SELECT
			s.id,
			s.season_id,
			s.team_id,
			s.played,
			s.won,
			s.drawn,
			s.lost,
			s.goals_for,
			s.goals_against,
			s.goal_difference,
			s.points,
			s.updated_at,
			t.id,
			t.name,
			t.strength,
			t.created_at
		FROM standings s
		INNER JOIN teams t ON t.id = s.team_id
		WHERE s.season_id = $1
		ORDER BY s.points DESC, s.goal_difference DESC, s.goals_for DESC, t.name ASC`

	rows, err := r.db.QueryContext(ctx, query, seasonID)
	if err != nil {
		return nil, fmt.Errorf("list standings query failed: %w", err)
	}
	defer rows.Close()

	standings := make([]model.Standing, 0)
	position := 1
	for rows.Next() {
		standing := model.Standing{}
		if err := rows.Scan(
			&standing.ID,
			&standing.SeasonID,
			&standing.TeamID,
			&standing.Played,
			&standing.Won,
			&standing.Drawn,
			&standing.Lost,
			&standing.GoalsFor,
			&standing.GoalsAgainst,
			&standing.GoalDifference,
			&standing.Points,
			&standing.UpdatedAt,
			&standing.Team.ID,
			&standing.Team.Name,
			&standing.Team.Strength,
			&standing.Team.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("list standings scan failed: %w", err)
		}

		standing.Position = position
		position++
		standings = append(standings, standing)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list standings row iteration failed: %w", err)
	}

	return standings, nil
}
