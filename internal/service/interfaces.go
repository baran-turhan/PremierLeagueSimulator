package service

import (
	"context"

	"premierleaguesimulator/internal/model"
)

// SimulationEngine defines how one match score is generated from team strengths.
type SimulationEngine interface {
	Simulate(home, away model.Team) model.MatchResult
}

// StandingService recalculates standings from played match data.
type StandingService interface {
	Recalculate(ctx context.Context, seasonID int64) ([]model.Standing, error)
}

// LeagueService coordinates season lifecycle and simulation flows.
type LeagueService interface {
	InitSeason(ctx context.Context) (model.Season, map[int][]model.Match, error)
	GetStatus(ctx context.Context) (model.Season, error)
	GetStandings(ctx context.Context) (model.Season, []model.Standing, error)
	PlayNextWeek(ctx context.Context) (model.Season, int, []model.Match, []model.Standing, error)
	PlayAll(ctx context.Context) (model.Season, map[int][]model.Match, []model.Standing, error)
}

// MatchService provides match-specific queries and edits.
type MatchService interface {
	GetMatchesByWeek(ctx context.Context, week int) ([]model.Match, error)
	UpdateMatchResult(ctx context.Context, matchID int64, homeGoals, awayGoals int) (model.Season, []model.Standing, error)
}

// PredictionService estimates champion probabilities using Monte Carlo.
type PredictionService interface {
	GetPredictions(ctx context.Context) (model.Season, []model.TeamPrediction, error)
}
