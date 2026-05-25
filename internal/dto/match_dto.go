package dto

// TeamResponse represents a team payload used inside match and standings responses.
type TeamResponse struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Strength int    `json:"strength"`
}

// MatchResponse represents one fixture or match result in API responses.
type MatchResponse struct {
	ID        int64        `json:"id"`
	Week      int          `json:"week"`
	SeasonID  int64        `json:"season_id"`
	HomeTeam  TeamResponse `json:"home_team"`
	AwayTeam  TeamResponse `json:"away_team"`
	HomeGoals *int         `json:"home_goals,omitempty"`
	AwayGoals *int         `json:"away_goals,omitempty"`
	IsPlayed  bool         `json:"is_played"`
}

// WeekMatchesResponse is returned for /api/matches/week/:week.
type WeekMatchesResponse struct {
	SeasonID int64           `json:"season_id"`
	Week     int             `json:"week"`
	Matches  []MatchResponse `json:"matches"`
}

// UpdateMatchRequest is the request body for editing a match score.
type UpdateMatchRequest struct {
	HomeGoals int `json:"home_goals"`
	AwayGoals int `json:"away_goals"`
}
