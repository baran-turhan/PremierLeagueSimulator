package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"premierleaguesimulator/internal/model"
)

// NewMatchRepository creates a PostgreSQL-backed match repository.
func NewMatchRepository(db *sql.DB) interface {
	MatchReader
	MatchWriter
} {
	return &matchRepository{db: db}
}

type matchRepository struct {
	db *sql.DB
}

func (r *matchRepository) CreateFixtures(ctx context.Context, seasonID int64, fixtures []model.Match) error {
	if len(fixtures) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("create fixtures begin transaction failed: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	const query = `
		INSERT INTO matches (season_id, week, home_team_id, away_team_id, home_goals, away_goals, is_played)
		VALUES ($1, $2, $3, $4, NULL, NULL, FALSE)`

	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("create fixtures prepare failed: %w", err)
	}
	defer stmt.Close()

	for _, fixture := range fixtures {
		if _, err := stmt.ExecContext(ctx, seasonID, fixture.Week, fixture.HomeTeamID, fixture.AwayTeamID); err != nil {
			return fmt.Errorf("create fixture insert failed: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("create fixtures commit failed: %w", err)
	}

	return nil
}

func (r *matchRepository) UpdateMatchResult(ctx context.Context, matchID int64, homeGoals, awayGoals int, isPlayed bool) error {
	const query = `
		UPDATE matches
		SET home_goals = $1,
		    away_goals = $2,
		    is_played = $3
		WHERE id = $4`

	result, err := r.db.ExecContext(ctx, query, homeGoals, awayGoals, isPlayed, matchID)
	if err != nil {
		return fmt.Errorf("update match result failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update match result rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *matchRepository) GetMatchByID(ctx context.Context, matchID int64) (model.Match, error) {
	const query = `
		SELECT
			m.id,
			m.season_id,
			m.week,
			m.home_team_id,
			m.away_team_id,
			m.home_goals,
			m.away_goals,
			m.is_played,
			m.created_at,
			m.updated_at,
			h.id,
			h.name,
			h.strength,
			h.created_at,
			a.id,
			a.name,
			a.strength,
			a.created_at
		FROM matches m
		INNER JOIN teams h ON h.id = m.home_team_id
		INNER JOIN teams a ON a.id = m.away_team_id
		WHERE m.id = $1`

	row := r.db.QueryRowContext(ctx, query, matchID)
	match, err := scanMatch(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Match{}, sql.ErrNoRows
		}
		return model.Match{}, fmt.Errorf("get match by id failed: %w", err)
	}

	return match, nil
}

func (r *matchRepository) ListMatchesBySeason(ctx context.Context, seasonID int64) ([]model.Match, error) {
	const query = `
		SELECT
			m.id,
			m.season_id,
			m.week,
			m.home_team_id,
			m.away_team_id,
			m.home_goals,
			m.away_goals,
			m.is_played,
			m.created_at,
			m.updated_at,
			h.id,
			h.name,
			h.strength,
			h.created_at,
			a.id,
			a.name,
			a.strength,
			a.created_at
		FROM matches m
		INNER JOIN teams h ON h.id = m.home_team_id
		INNER JOIN teams a ON a.id = m.away_team_id
		WHERE m.season_id = $1
		ORDER BY m.week, m.id`

	return r.listMatches(ctx, query, seasonID)
}

func (r *matchRepository) ListMatchesBySeasonAndWeek(ctx context.Context, seasonID int64, week int) ([]model.Match, error) {
	const query = `
		SELECT
			m.id,
			m.season_id,
			m.week,
			m.home_team_id,
			m.away_team_id,
			m.home_goals,
			m.away_goals,
			m.is_played,
			m.created_at,
			m.updated_at,
			h.id,
			h.name,
			h.strength,
			h.created_at,
			a.id,
			a.name,
			a.strength,
			a.created_at
		FROM matches m
		INNER JOIN teams h ON h.id = m.home_team_id
		INNER JOIN teams a ON a.id = m.away_team_id
		WHERE m.season_id = $1
		  AND m.week = $2
		ORDER BY m.id`

	return r.listMatches(ctx, query, seasonID, week)
}

func (r *matchRepository) ListUnplayedMatchesBySeason(ctx context.Context, seasonID int64) ([]model.Match, error) {
	const query = `
		SELECT
			m.id,
			m.season_id,
			m.week,
			m.home_team_id,
			m.away_team_id,
			m.home_goals,
			m.away_goals,
			m.is_played,
			m.created_at,
			m.updated_at,
			h.id,
			h.name,
			h.strength,
			h.created_at,
			a.id,
			a.name,
			a.strength,
			a.created_at
		FROM matches m
		INNER JOIN teams h ON h.id = m.home_team_id
		INNER JOIN teams a ON a.id = m.away_team_id
		WHERE m.season_id = $1
		  AND m.is_played = FALSE
		ORDER BY m.week, m.id`

	return r.listMatches(ctx, query, seasonID)
}

func (r *matchRepository) ListPlayedMatchesBySeason(ctx context.Context, seasonID int64) ([]model.Match, error) {
	const query = `
		SELECT
			m.id,
			m.season_id,
			m.week,
			m.home_team_id,
			m.away_team_id,
			m.home_goals,
			m.away_goals,
			m.is_played,
			m.created_at,
			m.updated_at,
			h.id,
			h.name,
			h.strength,
			h.created_at,
			a.id,
			a.name,
			a.strength,
			a.created_at
		FROM matches m
		INNER JOIN teams h ON h.id = m.home_team_id
		INNER JOIN teams a ON a.id = m.away_team_id
		WHERE m.season_id = $1
		  AND m.is_played = TRUE
		ORDER BY m.week, m.id`

	return r.listMatches(ctx, query, seasonID)
}

func (r *matchRepository) listMatches(ctx context.Context, query string, args ...any) ([]model.Match, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list matches query failed: %w", err)
	}
	defer rows.Close()

	matches := make([]model.Match, 0)
	for rows.Next() {
		match, err := scanMatch(rows)
		if err != nil {
			return nil, fmt.Errorf("list matches scan failed: %w", err)
		}
		matches = append(matches, match)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list matches row iteration failed: %w", err)
	}

	return matches, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanMatch(s scanner) (model.Match, error) {
	match := model.Match{}
	var homeGoals sql.NullInt32
	var awayGoals sql.NullInt32

	err := s.Scan(
		&match.ID,
		&match.SeasonID,
		&match.Week,
		&match.HomeTeamID,
		&match.AwayTeamID,
		&homeGoals,
		&awayGoals,
		&match.IsPlayed,
		&match.CreatedAt,
		&match.UpdatedAt,
		&match.HomeTeam.ID,
		&match.HomeTeam.Name,
		&match.HomeTeam.Strength,
		&match.HomeTeam.CreatedAt,
		&match.AwayTeam.ID,
		&match.AwayTeam.Name,
		&match.AwayTeam.Strength,
		&match.AwayTeam.CreatedAt,
	)
	if err != nil {
		return model.Match{}, err
	}

	if homeGoals.Valid {
		value := int(homeGoals.Int32)
		match.HomeGoals = &value
	}
	if awayGoals.Valid {
		value := int(awayGoals.Int32)
		match.AwayGoals = &value
	}

	return match, nil
}
