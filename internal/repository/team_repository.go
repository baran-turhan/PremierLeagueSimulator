package repository

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"

	"premierleaguesimulator/internal/model"
)

// NewTeamRepository creates a PostgreSQL-backed team repository.
func NewTeamRepository(db *sql.DB) TeamReader {
	return &teamRepository{db: db}
}

type teamRepository struct {
	db *sql.DB
}

func (r *teamRepository) ListTeams(ctx context.Context) ([]model.Team, error) {
	const query = `
		SELECT id, name, strength, created_at
		FROM teams
		ORDER BY id`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list teams query failed: %w", err)
	}
	defer rows.Close()

	teams := make([]model.Team, 0, 4)
	for rows.Next() {
		team := model.Team{}
		if err := rows.Scan(&team.ID, &team.Name, &team.Strength, &team.CreatedAt); err != nil {
			return nil, fmt.Errorf("list teams scan failed: %w", err)
		}
		teams = append(teams, team)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list teams row iteration failed: %w", err)
	}

	return teams, nil
}

func (r *teamRepository) GetTeamsByIDs(ctx context.Context, teamIDs []int64) (map[int64]model.Team, error) {
	if len(teamIDs) == 0 {
		return map[int64]model.Team{}, nil
	}

	sorted := append([]int64(nil), teamIDs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	placeholders := make([]string, 0, len(sorted))
	args := make([]any, 0, len(sorted))
	for idx, teamID := range sorted {
		placeholders = append(placeholders, fmt.Sprintf("$%d", idx+1))
		args = append(args, teamID)
	}

	query := fmt.Sprintf(`
		SELECT id, name, strength, created_at
		FROM teams
		WHERE id IN (%s)
		ORDER BY id`, strings.Join(placeholders, ", "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get teams by ids query failed: %w", err)
	}
	defer rows.Close()

	result := make(map[int64]model.Team, len(teamIDs))
	for rows.Next() {
		team := model.Team{}
		if err := rows.Scan(&team.ID, &team.Name, &team.Strength, &team.CreatedAt); err != nil {
			return nil, fmt.Errorf("get teams by ids scan failed: %w", err)
		}
		result[team.ID] = team
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get teams by ids row iteration failed: %w", err)
	}

	return result, nil
}
