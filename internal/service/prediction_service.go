package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"sort"

	"premierleaguesimulator/internal/model"
	"premierleaguesimulator/internal/repository"
)

const defaultMonteCarloIterations = 10000

// NewPredictionService creates the Monte Carlo championship prediction service.
func NewPredictionService(
	seasonReader repository.SeasonReader,
	teamReader repository.TeamReader,
	matchReader repository.MatchReader,
	simulationEngine SimulationEngine,
	iterations int,
) PredictionService {
	if iterations <= 0 {
		iterations = defaultMonteCarloIterations
	}

	return &predictionService{
		seasonReader:     seasonReader,
		teamReader:       teamReader,
		matchReader:      matchReader,
		simulationEngine: simulationEngine,
		iterations:       iterations,
		calculator:       newDefaultStandingsCalculator(),
	}
}

type predictionService struct {
	seasonReader     repository.SeasonReader
	teamReader       repository.TeamReader
	matchReader      repository.MatchReader
	simulationEngine SimulationEngine
	iterations       int
	calculator       standingsCalculator
}

// GetPredictions returns championship probabilities for the latest season.
func (s *predictionService) GetPredictions(ctx context.Context) (model.Season, []model.TeamPrediction, error) {
	season, err := s.seasonReader.GetLatestSeason(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Season{}, nil, ErrSeasonNotInitialized
		}
		return model.Season{}, nil, fmt.Errorf("get predictions get latest season failed: %w", err)
	}

	if season.CurrentWeek < 4 {
		return model.Season{}, nil, ErrPredictionUnavailable
	}

	teams, err := s.teamReader.ListTeams(ctx)
	if err != nil {
		return model.Season{}, nil, fmt.Errorf("get predictions list teams failed: %w", err)
	}
	if len(teams) == 0 {
		return season, []model.TeamPrediction{}, nil
	}

	allMatches, err := s.matchReader.ListMatchesBySeason(ctx, season.ID)
	if err != nil {
		return model.Season{}, nil, fmt.Errorf("get predictions list matches failed: %w", err)
	}

	played := make([]model.Match, 0, len(allMatches))
	unplayed := make([]model.Match, 0, len(allMatches))
	for _, match := range allMatches {
		if match.IsPlayed && match.HomeGoals != nil && match.AwayGoals != nil {
			played = append(played, match)
		} else {
			unplayed = append(unplayed, match)
		}
	}

	if len(unplayed) == 0 {
		standings := s.calculator.Calculate(teams, played)
		if len(standings) == 0 {
			return season, []model.TeamPrediction{}, nil
		}
		predictions := make([]model.TeamPrediction, 0, len(teams))
		championID := standings[0].TeamID
		for _, team := range teams {
			probability := 0.0
			if team.ID == championID {
				probability = 100
			}
			predictions = append(predictions, model.TeamPrediction{
				TeamID:            team.ID,
				TeamName:          team.Name,
				WinProbabilityPct: probability,
			})
		}
		sortPredictions(predictions)
		return season, predictions, nil
	}

	teamLookup := make(map[int64]model.Team, len(teams))
	for _, team := range teams {
		teamLookup[team.ID] = team
	}

	championCounts := make(map[int64]int, len(teams))
	for i := 0; i < s.iterations; i++ {
		simulated := make([]model.Match, len(played))
		copy(simulated, played)

		for _, fixture := range unplayed {
			homeTeam := teamLookup[fixture.HomeTeamID]
			awayTeam := teamLookup[fixture.AwayTeamID]
			result := s.simulationEngine.Simulate(homeTeam, awayTeam)
			simulated = append(simulated, fixture.CloneWithResult(result))
		}

		standings := s.calculator.Calculate(teams, simulated)
		if len(standings) == 0 {
			continue
		}
		championCounts[standings[0].TeamID]++
	}

	predictions := make([]model.TeamPrediction, 0, len(teams))
	for _, team := range teams {
		count := championCounts[team.ID]
		probability := (float64(count) / float64(s.iterations)) * 100
		predictions = append(predictions, model.TeamPrediction{
			TeamID:            team.ID,
			TeamName:          team.Name,
			WinProbabilityPct: probability,
		})
	}

	normalizePredictionPercentages(predictions)
	sortPredictions(predictions)

	return season, predictions, nil
}

func normalizePredictionPercentages(predictions []model.TeamPrediction) {
	if len(predictions) == 0 {
		return
	}

	runningTotal := 0.0
	for idx := 0; idx < len(predictions)-1; idx++ {
		rounded := math.Round(predictions[idx].WinProbabilityPct*100) / 100
		predictions[idx].WinProbabilityPct = rounded
		runningTotal += rounded
	}

	lastValue := math.Round((100-runningTotal)*100) / 100
	if lastValue < 0 {
		lastValue = 0
	}
	predictions[len(predictions)-1].WinProbabilityPct = lastValue
}

func sortPredictions(predictions []model.TeamPrediction) {
	sort.SliceStable(predictions, func(i, j int) bool {
		if predictions[i].WinProbabilityPct != predictions[j].WinProbabilityPct {
			return predictions[i].WinProbabilityPct > predictions[j].WinProbabilityPct
		}
		return predictions[i].TeamName < predictions[j].TeamName
	})
}
