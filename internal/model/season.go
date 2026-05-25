package model

import "time"

const (
	// SeasonStatusPending indicates a season has fixtures but no played weeks yet.
	SeasonStatusPending = "pending"
	// SeasonStatusInProgress indicates a season has started but is not finished.
	SeasonStatusInProgress = "in_progress"
	// SeasonStatusCompleted indicates all season matches have been played.
	SeasonStatusCompleted = "completed"
)

// Season represents one league simulation run.
type Season struct {
	ID          int64     `json:"id"`
	CurrentWeek int       `json:"current_week"`
	TotalWeeks  int       `json:"total_weeks"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
