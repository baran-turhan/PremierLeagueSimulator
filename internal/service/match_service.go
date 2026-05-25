package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"premierleaguesimulator/internal/model"
	"premierleaguesimulator/internal/repository"
)

// NewMatchService creates the match query and edit service.
func NewMatchService(
	seasonReader repository.SeasonReader,
	seasonWriter repository.SeasonWriter,
	matchReader repository.MatchReader,
	matchWriter repository.MatchWriter,
	standingService StandingService,
) MatchService {
	return &matchService{
		seasonReader:    seasonReader,
		seasonWriter:    seasonWriter,
		matchReader:     matchReader,
		matchWriter:     matchWriter,
		standingService: standingService,
	}
}

type matchService struct {
	seasonReader    repository.SeasonReader
	seasonWriter    repository.SeasonWriter
	matchReader     repository.MatchReader
	matchWriter     repository.MatchWriter
	standingService StandingService
}

// GetMatchesByWeek returns fixtures/results for the requested week in the latest season.
func (s *matchService) GetMatchesByWeek(ctx context.Context, week int) ([]model.Match, error) {
	if week <= 0 {
		return nil, ErrInvalidMatchWeek
	}

	season, err := s.seasonReader.GetLatestSeason(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSeasonNotInitialized
		}
		return nil, fmt.Errorf("get matches by week get latest season failed: %w", err)
	}

	matches, err := s.matchReader.ListMatchesBySeasonAndWeek(ctx, season.ID, week)
	if err != nil {
		return nil, fmt.Errorf("get matches by week list matches failed: %w", err)
	}
	if len(matches) == 0 {
		return nil, ErrWeekNotFound
	}

	return matches, nil
}

// UpdateMatchResult edits one score and then rebuilds standings from scratch.
func (s *matchService) UpdateMatchResult(ctx context.Context, matchID int64, homeGoals, awayGoals int) (model.Season, []model.Standing, error) {
	if homeGoals < 0 || awayGoals < 0 {
		return model.Season{}, nil, ErrInvalidScore
	}

	match, err := s.matchReader.GetMatchByID(ctx, matchID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Season{}, nil, ErrMatchNotFound
		}
		return model.Season{}, nil, fmt.Errorf("update match result get match failed: %w", err)
	}
	if !match.IsPlayed {
		return model.Season{}, nil, ErrMatchNotPlayed
	}

	if err := s.matchWriter.UpdateMatchResult(ctx, matchID, homeGoals, awayGoals, true); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Season{}, nil, ErrMatchNotFound
		}
		return model.Season{}, nil, fmt.Errorf("update match result persist failed: %w", err)
	}

	allMatches, err := s.matchReader.ListMatchesBySeason(ctx, match.SeasonID)
	if err != nil {
		return model.Season{}, nil, fmt.Errorf("update match result list matches failed: %w", err)
	}

	currentWeek, status := deriveSeasonProgress(allMatches)
	if err := s.seasonWriter.UpdateSeasonProgress(ctx, match.SeasonID, currentWeek, status); err != nil {
		return model.Season{}, nil, fmt.Errorf("update match result update season failed: %w", err)
	}

	standings, err := s.standingService.Recalculate(ctx, match.SeasonID)
	if err != nil {
		return model.Season{}, nil, fmt.Errorf("update match result recalculate standings failed: %w", err)
	}

	season, err := s.seasonReader.GetSeasonByID(ctx, match.SeasonID)
	if err != nil {
		return model.Season{}, nil, fmt.Errorf("update match result refresh season failed: %w", err)
	}

	return season, standings, nil
}
