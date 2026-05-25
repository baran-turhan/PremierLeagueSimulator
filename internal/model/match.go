package model

import "time"

// Match represents one fixture and optional played result.
type Match struct {
	ID         int64     `json:"id"`
	SeasonID   int64     `json:"season_id"`
	Week       int       `json:"week"`
	HomeTeamID int64     `json:"home_team_id"`
	AwayTeamID int64     `json:"away_team_id"`
	HomeGoals  *int      `json:"home_goals,omitempty"`
	AwayGoals  *int      `json:"away_goals,omitempty"`
	IsPlayed   bool      `json:"is_played"`
	HomeTeam   Team      `json:"home_team"`
	AwayTeam   Team      `json:"away_team"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// MatchResult is the score output of the simulation engine.
type MatchResult struct {
	HomeGoals int `json:"home_goals"`
	AwayGoals int `json:"away_goals"`
}

// CloneWithResult returns a copied match marked as played with the provided score.
func (m Match) CloneWithResult(result MatchResult) Match {
	homeGoals := result.HomeGoals
	awayGoals := result.AwayGoals
	m.HomeGoals = &homeGoals
	m.AwayGoals = &awayGoals
	m.IsPlayed = true
	return m
}
