package service

import (
	"context"
	"fmt"

	"premierleaguesimulator/internal/model"
	"premierleaguesimulator/internal/repository"
)

// NewStandingService creates a standing service that always rebuilds standings from scratch.
func NewStandingService(teamReader repository.TeamReader, matchReader repository.MatchReader, standingWriter repository.StandingWriter) StandingService {
	return &standingService{
		teamReader:     teamReader,
		matchReader:    matchReader,
		standingWriter: standingWriter,
		calculator:     newDefaultStandingsCalculator(),
	}
}

type standingService struct {
	teamReader     repository.TeamReader
	matchReader    repository.MatchReader
	standingWriter repository.StandingWriter
	calculator     standingsCalculator
}

// Recalculate rebuilds the season table by replaying all played matches.
func (s *standingService) Recalculate(ctx context.Context, seasonID int64) ([]model.Standing, error) {
	teams, err := s.teamReader.ListTeams(ctx)
	if err != nil {
		return nil, fmt.Errorf("recalculate standings list teams failed: %w", err)
	}

	playedMatches, err := s.matchReader.ListPlayedMatchesBySeason(ctx, seasonID)
	if err != nil {
		return nil, fmt.Errorf("recalculate standings list played matches failed: %w", err)
	}

	standings := s.calculator.Calculate(teams, playedMatches)
	for idx := range standings {
		standings[idx].SeasonID = seasonID
	}

	if err := s.standingWriter.ReplaceStandingsForSeason(ctx, seasonID, standings); err != nil {
		return nil, fmt.Errorf("recalculate standings replace failed: %w", err)
	}

	return standings, nil
}
