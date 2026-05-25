package model

// TeamPrediction contains one team's probability of becoming champion.
type TeamPrediction struct {
	TeamID            int64   `json:"team_id"`
	TeamName          string  `json:"team_name"`
	WinProbabilityPct float64 `json:"win_probability_pct"`
}
