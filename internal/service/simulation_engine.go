package service

import (
	"math"
	"math/rand"
	"sync"
	"time"

	"premierleaguesimulator/internal/model"
)

// WeightedSimulationEngine simulates scores using strength-based probabilities and home advantage.
type WeightedSimulationEngine struct {
	rng *rand.Rand
	mu  sync.Mutex
}

// NewWeightedSimulationEngine creates a simulation engine implementation.
func NewWeightedSimulationEngine(seed int64) SimulationEngine {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}

	return &WeightedSimulationEngine{
		rng: rand.New(rand.NewSource(seed)),
	}
}

// Simulate returns a random scoreline based on team strengths and a home advantage factor.
func (e *WeightedSimulationEngine) Simulate(home, away model.Team) model.MatchResult {
	e.mu.Lock()
	defer e.mu.Unlock()

	homeStrength := float64(home.Strength) * 1.10
	awayStrength := float64(away.Strength)
	totalStrength := homeStrength + awayStrength
	if totalStrength <= 0 {
		totalStrength = 1
	}

	strengthBias := (homeStrength - awayStrength) / totalStrength
	drawProb := clamp(0.27-0.08*math.Abs(strengthBias), 0.15, 0.30)
	homeWinProb := clamp(0.50+0.35*strengthBias+0.05, 0.10, 0.80)
	awayWinProb := 1 - drawProb - homeWinProb
	if awayWinProb < 0.05 {
		awayWinProb = 0.05
		homeWinProb = 1 - drawProb - awayWinProb
	}

	outcomeRoll := e.rng.Float64()
	outcome := "draw"
	switch {
	case outcomeRoll < homeWinProb:
		outcome = "home_win"
	case outcomeRoll < homeWinProb+drawProb:
		outcome = "draw"
	default:
		outcome = "away_win"
	}

	homeLambda := 0.8 + homeStrength/25
	awayLambda := 0.7 + awayStrength/25
	switch outcome {
	case "home_win":
		homeLambda += 0.8
		awayLambda -= 0.2
	case "away_win":
		homeLambda -= 0.2
		awayLambda += 0.8
	default:
		homeLambda += 0.1
		awayLambda += 0.1
	}

	homeGoals := poissonGoalCount(e.rng, clamp(homeLambda, 0.1, 3.8))
	awayGoals := poissonGoalCount(e.rng, clamp(awayLambda, 0.1, 3.8))

	switch outcome {
	case "home_win":
		if homeGoals <= awayGoals {
			homeGoals = awayGoals + 1
		}
	case "away_win":
		if awayGoals <= homeGoals {
			awayGoals = homeGoals + 1
		}
	default:
		if homeGoals != awayGoals {
			mean := int(math.Round(float64(homeGoals+awayGoals) / 2))
			homeGoals = mean
			awayGoals = mean
		}
	}

	if homeGoals > 9 {
		homeGoals = 9
	}
	if awayGoals > 9 {
		awayGoals = 9
	}

	return model.MatchResult{
		HomeGoals: homeGoals,
		AwayGoals: awayGoals,
	}
}

func poissonGoalCount(rng *rand.Rand, lambda float64) int {
	l := math.Exp(-lambda)
	k := 0
	p := 1.0

	for p > l {
		k++
		p *= rng.Float64()
	}

	return k - 1
}

func clamp(value, minValue, maxValue float64) float64 {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}
