package service

import "errors"

var (
	// ErrSeasonNotInitialized is returned when season-dependent endpoints are called before initialization.
	ErrSeasonNotInitialized = errors.New("season is not initialized")
	// ErrSeasonCompleted is returned when trying to simulate additional weeks after completion.
	ErrSeasonCompleted = errors.New("season is already completed")
	// ErrNoPendingMatches is returned when there are no unplayed matches left in the season.
	ErrNoPendingMatches = errors.New("no unplayed matches remain")
	// ErrPredictionUnavailable is returned when prediction endpoint is called before week 4.
	ErrPredictionUnavailable = errors.New("predictions are available from week 4 onwards")
	// ErrInvalidMatchWeek is returned for week values outside a valid positive range.
	ErrInvalidMatchWeek = errors.New("week must be a positive integer")
	// ErrInvalidScore is returned when score values are negative.
	ErrInvalidScore = errors.New("scores must be zero or greater")
	// ErrInvalidMatchID is returned when a match id path parameter is malformed.
	ErrInvalidMatchID = errors.New("invalid match id")
	// ErrMatchNotFound is returned when an update is requested for a missing match.
	ErrMatchNotFound = errors.New("match not found")
	// ErrMatchNotPlayed is returned when an edit is requested for a match that has no result yet.
	ErrMatchNotPlayed = errors.New("match has not been played yet")
	// ErrWeekNotFound is returned when no fixtures exist for the requested week.
	ErrWeekNotFound = errors.New("week not found")
)
