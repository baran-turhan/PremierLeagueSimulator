package repository

import (
	"context"

	"premierleaguesimulator/internal/model"
)

// TeamReader provides read-only access to team records.
type TeamReader interface {
	ListTeams(ctx context.Context) ([]model.Team, error)
	GetTeamsByIDs(ctx context.Context, teamIDs []int64) (map[int64]model.Team, error)
}

// SeasonReader provides read-only access to season records.
type SeasonReader interface {
	GetLatestSeason(ctx context.Context) (model.Season, error)
	GetSeasonByID(ctx context.Context, seasonID int64) (model.Season, error)
}

// SeasonWriter provides write access to season records.
type SeasonWriter interface {
	CreateSeason(ctx context.Context, totalWeeks int, status string) (model.Season, error)
	UpdateSeasonProgress(ctx context.Context, seasonID int64, currentWeek int, status string) error
}

// MatchReader provides read-only access to fixtures and results.
type MatchReader interface {
	GetMatchByID(ctx context.Context, matchID int64) (model.Match, error)
	ListMatchesBySeason(ctx context.Context, seasonID int64) ([]model.Match, error)
	ListMatchesBySeasonAndWeek(ctx context.Context, seasonID int64, week int) ([]model.Match, error)
	ListUnplayedMatchesBySeason(ctx context.Context, seasonID int64) ([]model.Match, error)
	ListPlayedMatchesBySeason(ctx context.Context, seasonID int64) ([]model.Match, error)
}

// MatchWriter provides write access to fixtures and results.
type MatchWriter interface {
	CreateFixtures(ctx context.Context, seasonID int64, fixtures []model.Match) error
	UpdateMatchResult(ctx context.Context, matchID int64, homeGoals, awayGoals int, isPlayed bool) error
}

// StandingReader provides read-only access to standings tables.
type StandingReader interface {
	ListStandingsBySeason(ctx context.Context, seasonID int64) ([]model.Standing, error)
}

// StandingWriter provides write access to standings tables.
type StandingWriter interface {
	ReplaceStandingsForSeason(ctx context.Context, seasonID int64, standings []model.Standing) error
}
