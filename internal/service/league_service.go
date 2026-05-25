package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"premierleaguesimulator/internal/model"
	"premierleaguesimulator/internal/repository"
)

const (
	defaultTotalWeeks = 6
)

var requiredTeams = map[string]int{
	"Manchester United": 20,
	"Liverpool":         20,
	"Arsenal":           14,
	"Manchester City":   10,
}

// NewLeagueService creates the season orchestration service.
func NewLeagueService(
	teamReader repository.TeamReader,
	seasonReader repository.SeasonReader,
	seasonWriter repository.SeasonWriter,
	matchReader repository.MatchReader,
	matchWriter repository.MatchWriter,
	standingService StandingService,
	simulationEngine SimulationEngine,
) LeagueService {
	return &leagueService{
		teamReader:       teamReader,
		seasonReader:     seasonReader,
		seasonWriter:     seasonWriter,
		matchReader:      matchReader,
		matchWriter:      matchWriter,
		standingService:  standingService,
		simulationEngine: simulationEngine,
	}
}

type leagueService struct {
	teamReader       repository.TeamReader
	seasonReader     repository.SeasonReader
	seasonWriter     repository.SeasonWriter
	matchReader      repository.MatchReader
	matchWriter      repository.MatchWriter
	standingService  StandingService
	simulationEngine SimulationEngine
}

// InitSeason creates a new season and pre-generates all fixtures.
func (s *leagueService) InitSeason(ctx context.Context) (model.Season, map[int][]model.Match, error) {
	teams, err := s.teamReader.ListTeams(ctx)
	if err != nil {
		return model.Season{}, nil, fmt.Errorf("init season list teams failed: %w", err)
	}

	if err := validateFixedTeams(teams); err != nil {
		return model.Season{}, nil, err
	}

	season, err := s.seasonWriter.CreateSeason(ctx, defaultTotalWeeks, model.SeasonStatusPending)
	if err != nil {
		return model.Season{}, nil, fmt.Errorf("init season create season failed: %w", err)
	}

	fixtures := generateDoubleRoundRobinFixtures(teams)
	for idx := range fixtures {
		fixtures[idx].SeasonID = season.ID
	}
	if err := s.matchWriter.CreateFixtures(ctx, season.ID, fixtures); err != nil {
		return model.Season{}, nil, fmt.Errorf("init season create fixtures failed: %w", err)
	}

	if _, err := s.standingService.Recalculate(ctx, season.ID); err != nil {
		return model.Season{}, nil, fmt.Errorf("init season recalculate standings failed: %w", err)
	}

	season, err = s.seasonReader.GetSeasonByID(ctx, season.ID)
	if err != nil {
		return model.Season{}, nil, fmt.Errorf("init season refresh season failed: %w", err)
	}

	storedFixtures, err := s.matchReader.ListMatchesBySeason(ctx, season.ID)
	if err != nil {
		return model.Season{}, nil, fmt.Errorf("init season list stored fixtures failed: %w", err)
	}

	fixturesByWeek := groupMatchesByWeek(storedFixtures)
	return season, fixturesByWeek, nil
}

// GetStatus returns the latest season status metadata.
func (s *leagueService) GetStatus(ctx context.Context) (model.Season, error) {
	season, err := s.seasonReader.GetLatestSeason(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Season{}, ErrSeasonNotInitialized
		}
		return model.Season{}, fmt.Errorf("get status failed: %w", err)
	}

	return season, nil
}

// GetStandings returns the latest season and current standings table.
func (s *leagueService) GetStandings(ctx context.Context) (model.Season, []model.Standing, error) {
	season, err := s.GetStatus(ctx)
	if err != nil {
		return model.Season{}, nil, err
	}

	standings, err := s.standingService.Recalculate(ctx, season.ID)
	if err != nil {
		return model.Season{}, nil, fmt.Errorf("get standings failed: %w", err)
	}

	return season, standings, nil
}

// PlayNextWeek simulates and stores all fixtures for the next unplayed week.
func (s *leagueService) PlayNextWeek(ctx context.Context) (model.Season, int, []model.Match, []model.Standing, error) {
	season, err := s.GetStatus(ctx)
	if err != nil {
		return model.Season{}, 0, nil, nil, err
	}

	if season.Status == model.SeasonStatusCompleted {
		return model.Season{}, 0, nil, nil, ErrSeasonCompleted
	}

	unplayedMatches, err := s.matchReader.ListUnplayedMatchesBySeason(ctx, season.ID)
	if err != nil {
		return model.Season{}, 0, nil, nil, fmt.Errorf("play next week list unplayed matches failed: %w", err)
	}
	if len(unplayedMatches) == 0 {
		return model.Season{}, 0, nil, nil, ErrNoPendingMatches
	}

	nextWeek := unplayedMatches[0].Week
	weekMatches := filterMatchesForWeek(unplayedMatches, nextWeek)

	playedMatches, err := s.simulateAndPersistMatches(ctx, weekMatches)
	if err != nil {
		return model.Season{}, 0, nil, nil, err
	}

	season, err = s.refreshSeasonProgress(ctx, season.ID)
	if err != nil {
		return model.Season{}, 0, nil, nil, err
	}

	standings, err := s.standingService.Recalculate(ctx, season.ID)
	if err != nil {
		return model.Season{}, 0, nil, nil, fmt.Errorf("play next week recalculate standings failed: %w", err)
	}

	return season, nextWeek, playedMatches, standings, nil
}

// PlayAll simulates and stores every remaining fixture until season completion.
func (s *leagueService) PlayAll(ctx context.Context) (model.Season, map[int][]model.Match, []model.Standing, error) {
	season, err := s.GetStatus(ctx)
	if err != nil {
		return model.Season{}, nil, nil, err
	}

	if season.Status == model.SeasonStatusCompleted {
		standings, standingsErr := s.standingService.Recalculate(ctx, season.ID)
		if standingsErr != nil {
			return model.Season{}, nil, nil, fmt.Errorf("play all load completed standings failed: %w", standingsErr)
		}
		return season, map[int][]model.Match{}, standings, nil
	}

	unplayedMatches, err := s.matchReader.ListUnplayedMatchesBySeason(ctx, season.ID)
	if err != nil {
		return model.Season{}, nil, nil, fmt.Errorf("play all list unplayed matches failed: %w", err)
	}
	if len(unplayedMatches) == 0 {
		return model.Season{}, nil, nil, ErrNoPendingMatches
	}

	teamIDs := uniqueTeamIDs(unplayedMatches)
	teamLookup, err := s.teamReader.GetTeamsByIDs(ctx, teamIDs)
	if err != nil {
		return model.Season{}, nil, nil, fmt.Errorf("play all load teams failed: %w", err)
	}

	resultsByWeek := make(map[int][]model.Match)
	for _, match := range unplayedMatches {
		homeTeam := teamLookup[match.HomeTeamID]
		awayTeam := teamLookup[match.AwayTeamID]
		if homeTeam.ID == 0 || awayTeam.ID == 0 {
			return model.Season{}, nil, nil, fmt.Errorf("play all fixture references unknown team: match_id=%d", match.ID)
		}
		result := s.simulationEngine.Simulate(homeTeam, awayTeam)

		if err := s.matchWriter.UpdateMatchResult(ctx, match.ID, result.HomeGoals, result.AwayGoals, true); err != nil {
			return model.Season{}, nil, nil, fmt.Errorf("play all update match result failed: %w", err)
		}

		played := match.CloneWithResult(result)
		played.HomeTeam = homeTeam
		played.AwayTeam = awayTeam
		resultsByWeek[match.Week] = append(resultsByWeek[match.Week], played)
	}

	season, err = s.refreshSeasonProgress(ctx, season.ID)
	if err != nil {
		return model.Season{}, nil, nil, err
	}

	standings, err := s.standingService.Recalculate(ctx, season.ID)
	if err != nil {
		return model.Season{}, nil, nil, fmt.Errorf("play all recalculate standings failed: %w", err)
	}

	return season, resultsByWeek, standings, nil
}

func (s *leagueService) simulateAndPersistMatches(ctx context.Context, matches []model.Match) ([]model.Match, error) {
	if len(matches) == 0 {
		return []model.Match{}, nil
	}

	teamIDs := uniqueTeamIDs(matches)
	teamLookup, err := s.teamReader.GetTeamsByIDs(ctx, teamIDs)
	if err != nil {
		return nil, fmt.Errorf("simulate and persist load teams failed: %w", err)
	}

	played := make([]model.Match, 0, len(matches))
	for _, match := range matches {
		homeTeam := teamLookup[match.HomeTeamID]
		awayTeam := teamLookup[match.AwayTeamID]
		if homeTeam.ID == 0 || awayTeam.ID == 0 {
			return nil, fmt.Errorf("simulate and persist fixture references unknown team: match_id=%d", match.ID)
		}
		result := s.simulationEngine.Simulate(homeTeam, awayTeam)

		if err := s.matchWriter.UpdateMatchResult(ctx, match.ID, result.HomeGoals, result.AwayGoals, true); err != nil {
			return nil, fmt.Errorf("simulate and persist update match result failed: %w", err)
		}

		completed := match.CloneWithResult(result)
		completed.HomeTeam = homeTeam
		completed.AwayTeam = awayTeam
		played = append(played, completed)
	}

	return played, nil
}

func (s *leagueService) refreshSeasonProgress(ctx context.Context, seasonID int64) (model.Season, error) {
	allMatches, err := s.matchReader.ListMatchesBySeason(ctx, seasonID)
	if err != nil {
		return model.Season{}, fmt.Errorf("refresh season progress list matches failed: %w", err)
	}

	currentWeek, status := deriveSeasonProgress(allMatches)
	if err := s.seasonWriter.UpdateSeasonProgress(ctx, seasonID, currentWeek, status); err != nil {
		return model.Season{}, fmt.Errorf("refresh season progress update season failed: %w", err)
	}

	season, err := s.seasonReader.GetSeasonByID(ctx, seasonID)
	if err != nil {
		return model.Season{}, fmt.Errorf("refresh season progress get season failed: %w", err)
	}

	return season, nil
}

func deriveSeasonProgress(matches []model.Match) (int, string) {
	if len(matches) == 0 {
		return 0, model.SeasonStatusPending
	}

	playedCount := 0
	maxPlayedWeek := 0
	for _, match := range matches {
		if match.IsPlayed {
			playedCount++
			if match.Week > maxPlayedWeek {
				maxPlayedWeek = match.Week
			}
		}
	}

	switch {
	case playedCount == 0:
		return 0, model.SeasonStatusPending
	case playedCount == len(matches):
		return maxPlayedWeek, model.SeasonStatusCompleted
	default:
		return maxPlayedWeek, model.SeasonStatusInProgress
	}
}

// validateFixedTeams ensures required team names and strengths are present exactly as requested.
func validateFixedTeams(teams []model.Team) error {
	if len(teams) != len(requiredTeams) {
		return fmt.Errorf("expected %d teams but found %d", len(requiredTeams), len(teams))
	}

	for _, team := range teams {
		expectedStrength, ok := requiredTeams[team.Name]
		if !ok {
			return fmt.Errorf("unexpected team found in database: %s", team.Name)
		}
		if team.Strength != expectedStrength {
			return fmt.Errorf("team %s has strength %d, expected %d", team.Name, team.Strength, expectedStrength)
		}
	}

	return nil
}

func generateDoubleRoundRobinFixtures(teams []model.Team) []model.Match {
	teamIDs := make([]int64, 0, len(teams))
	for _, team := range teams {
		teamIDs = append(teamIDs, team.ID)
	}
	sort.Slice(teamIDs, func(i, j int) bool { return teamIDs[i] < teamIDs[j] })

	singleLegWeeks := len(teamIDs) - 1
	half := len(teamIDs) / 2
	rotation := append([]int64(nil), teamIDs...)
	fixtures := make([]model.Match, 0, singleLegWeeks*len(teamIDs))

	for round := 0; round < singleLegWeeks; round++ {
		week := round + 1
		for i := 0; i < half; i++ {
			homeID := rotation[i]
			awayID := rotation[len(rotation)-1-i]
			if round%2 == 1 {
				homeID, awayID = awayID, homeID
			}

			fixtures = append(fixtures, model.Match{
				Week:       week,
				HomeTeamID: homeID,
				AwayTeamID: awayID,
			})
		}

		rotation = rotateRoundRobin(rotation)
	}

	firstLegFixtures := append([]model.Match(nil), fixtures...)
	for _, fixture := range firstLegFixtures {
		fixtures = append(fixtures, model.Match{
			Week:       fixture.Week + singleLegWeeks,
			HomeTeamID: fixture.AwayTeamID,
			AwayTeamID: fixture.HomeTeamID,
		})
	}

	sort.SliceStable(fixtures, func(i, j int) bool {
		if fixtures[i].Week != fixtures[j].Week {
			return fixtures[i].Week < fixtures[j].Week
		}
		if fixtures[i].HomeTeamID != fixtures[j].HomeTeamID {
			return fixtures[i].HomeTeamID < fixtures[j].HomeTeamID
		}
		return fixtures[i].AwayTeamID < fixtures[j].AwayTeamID
	})

	return fixtures
}

func rotateRoundRobin(current []int64) []int64 {
	if len(current) <= 2 {
		return current
	}

	next := make([]int64, len(current))
	next[0] = current[0]
	next[1] = current[len(current)-1]
	copy(next[2:], current[1:len(current)-1])
	return next
}

func groupMatchesByWeek(matches []model.Match) map[int][]model.Match {
	grouped := make(map[int][]model.Match)
	for _, match := range matches {
		grouped[match.Week] = append(grouped[match.Week], match)
	}
	return grouped
}

func filterMatchesForWeek(matches []model.Match, week int) []model.Match {
	filtered := make([]model.Match, 0, 2)
	for _, match := range matches {
		if match.Week == week {
			filtered = append(filtered, match)
		}
	}
	return filtered
}

func uniqueTeamIDs(matches []model.Match) []int64 {
	seen := make(map[int64]struct{}, len(matches)*2)
	teamIDs := make([]int64, 0, len(matches)*2)
	for _, match := range matches {
		if _, ok := seen[match.HomeTeamID]; !ok {
			seen[match.HomeTeamID] = struct{}{}
			teamIDs = append(teamIDs, match.HomeTeamID)
		}
		if _, ok := seen[match.AwayTeamID]; !ok {
			seen[match.AwayTeamID] = struct{}{}
			teamIDs = append(teamIDs, match.AwayTeamID)
		}
	}
	return teamIDs
}
