package handler

import (
	"premierleaguesimulator/internal/dto"
	"premierleaguesimulator/internal/model"
)

func toSeasonResponse(season model.Season) dto.SeasonResponse {
	return dto.SeasonResponse{
		ID:          season.ID,
		CurrentWeek: season.CurrentWeek,
		TotalWeeks:  season.TotalWeeks,
		Status:      season.Status,
	}
}

func toTeamResponse(team model.Team) dto.TeamResponse {
	return dto.TeamResponse{
		ID:       team.ID,
		Name:     team.Name,
		Strength: team.Strength,
	}
}

func toMatchResponse(match model.Match) dto.MatchResponse {
	return dto.MatchResponse{
		ID:        match.ID,
		Week:      match.Week,
		SeasonID:  match.SeasonID,
		HomeTeam:  toTeamResponse(match.HomeTeam),
		AwayTeam:  toTeamResponse(match.AwayTeam),
		HomeGoals: match.HomeGoals,
		AwayGoals: match.AwayGoals,
		IsPlayed:  match.IsPlayed,
	}
}

func toMatchResponses(matches []model.Match) []dto.MatchResponse {
	responses := make([]dto.MatchResponse, 0, len(matches))
	for _, match := range matches {
		responses = append(responses, toMatchResponse(match))
	}
	return responses
}

func toStandingsResponseRows(standings []model.Standing) []dto.StandingResponse {
	responses := make([]dto.StandingResponse, 0, len(standings))
	for _, standing := range standings {
		responses = append(responses, dto.StandingResponse{
			Position:       standing.Position,
			Team:           toTeamResponse(standing.Team),
			Played:         standing.Played,
			Won:            standing.Won,
			Drawn:          standing.Drawn,
			Lost:           standing.Lost,
			GoalsFor:       standing.GoalsFor,
			GoalsAgainst:   standing.GoalsAgainst,
			GoalDifference: standing.GoalDifference,
			Points:         standing.Points,
		})
	}
	return responses
}

func toPredictionResponses(predictions []model.TeamPrediction) []dto.PredictionResponse {
	responses := make([]dto.PredictionResponse, 0, len(predictions))
	for _, prediction := range predictions {
		responses = append(responses, dto.PredictionResponse{
			TeamID:            prediction.TeamID,
			TeamName:          prediction.TeamName,
			WinProbabilityPct: prediction.WinProbabilityPct,
		})
	}
	return responses
}
