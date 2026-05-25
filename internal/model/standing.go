package model

import "time"

// Standing represents one team row in a season standings table.
type Standing struct {
	ID             int64     `json:"id"`
	SeasonID       int64     `json:"season_id"`
	TeamID         int64     `json:"team_id"`
	Played         int       `json:"played"`
	Won            int       `json:"won"`
	Drawn          int       `json:"drawn"`
	Lost           int       `json:"lost"`
	GoalsFor       int       `json:"goals_for"`
	GoalsAgainst   int       `json:"goals_against"`
	GoalDifference int       `json:"goal_difference"`
	Points         int       `json:"points"`
	Position       int       `json:"position"`
	Team           Team      `json:"team"`
	UpdatedAt      time.Time `json:"updated_at"`
}
