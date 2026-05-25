package dto

// ErrorResponse is the standard API error payload.
type ErrorResponse struct {
	Error string `json:"error"`
}

// SeasonResponse contains season status metadata.
type SeasonResponse struct {
	ID          int64  `json:"id"`
	CurrentWeek int    `json:"current_week"`
	TotalWeeks  int    `json:"total_weeks"`
	Status      string `json:"status"`
}

// StandingResponse contains one ranked standings row.
type StandingResponse struct {
	Position       int          `json:"position"`
	Team           TeamResponse `json:"team"`
	Played         int          `json:"played"`
	Won            int          `json:"won"`
	Drawn          int          `json:"drawn"`
	Lost           int          `json:"lost"`
	GoalsFor       int          `json:"goals_for"`
	GoalsAgainst   int          `json:"goals_against"`
	GoalDifference int          `json:"goal_difference"`
	Points         int          `json:"points"`
}

// LeagueInitResponse is returned after /api/league/init.
type LeagueInitResponse struct {
	Season         SeasonResponse          `json:"season"`
	FixturesByWeek map[int][]MatchResponse `json:"fixtures_by_week"`
}

// StandingsResponse is returned by /api/league/standings.
type StandingsResponse struct {
	Season    SeasonResponse     `json:"season"`
	Standings []StandingResponse `json:"standings"`
}

// PlayNextWeekResponse is returned after /api/league/next-week.
type PlayNextWeekResponse struct {
	Season    SeasonResponse     `json:"season"`
	Week      int                `json:"week"`
	Matches   []MatchResponse    `json:"matches"`
	Standings []StandingResponse `json:"standings"`
}

// PlayAllResponse is returned after /api/league/play-all.
type PlayAllResponse struct {
	Season        SeasonResponse          `json:"season"`
	ResultsByWeek map[int][]MatchResponse `json:"results_by_week"`
	Standings     []StandingResponse      `json:"standings"`
}

// PredictionResponse contains one championship probability row.
type PredictionResponse struct {
	TeamID            int64   `json:"team_id"`
	TeamName          string  `json:"team_name"`
	WinProbabilityPct float64 `json:"win_probability_pct"`
}

// PredictionsResponse is returned by /api/league/predictions.
type PredictionsResponse struct {
	Season      SeasonResponse       `json:"season"`
	Predictions []PredictionResponse `json:"predictions"`
}
