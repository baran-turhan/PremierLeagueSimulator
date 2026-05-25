package service

import (
	"sort"

	"premierleaguesimulator/internal/model"
)

type standingsCalculator interface {
	Calculate(teams []model.Team, matches []model.Match) []model.Standing
}

type defaultStandingsCalculator struct{}

func newDefaultStandingsCalculator() standingsCalculator {
	return defaultStandingsCalculator{}
}

func (c defaultStandingsCalculator) Calculate(teams []model.Team, matches []model.Match) []model.Standing {
	if len(teams) == 0 {
		return []model.Standing{}
	}

	rowsByTeamID := make(map[int64]*model.Standing, len(teams))
	for _, team := range teams {
		row := model.Standing{
			TeamID: team.ID,
			Team:   team,
		}
		rowsByTeamID[team.ID] = &row
	}

	for _, match := range matches {
		if !match.IsPlayed || match.HomeGoals == nil || match.AwayGoals == nil {
			continue
		}

		home := rowsByTeamID[match.HomeTeamID]
		away := rowsByTeamID[match.AwayTeamID]
		if home == nil || away == nil {
			continue
		}

		homeGoals := *match.HomeGoals
		awayGoals := *match.AwayGoals

		home.Played++
		away.Played++
		home.GoalsFor += homeGoals
		home.GoalsAgainst += awayGoals
		away.GoalsFor += awayGoals
		away.GoalsAgainst += homeGoals

		switch {
		case homeGoals > awayGoals:
			home.Won++
			home.Points += 3
			away.Lost++
		case homeGoals < awayGoals:
			away.Won++
			away.Points += 3
			home.Lost++
		default:
			home.Drawn++
			away.Drawn++
			home.Points++
			away.Points++
		}
	}

	rows := make([]model.Standing, 0, len(rowsByTeamID))
	for _, row := range rowsByTeamID {
		row.GoalDifference = row.GoalsFor - row.GoalsAgainst
		rows = append(rows, *row)
	}

	// First, apply standard table ordering before resolving strict ties.
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Points != rows[j].Points {
			return rows[i].Points > rows[j].Points
		}
		if rows[i].GoalDifference != rows[j].GoalDifference {
			return rows[i].GoalDifference > rows[j].GoalDifference
		}
		if rows[i].GoalsFor != rows[j].GoalsFor {
			return rows[i].GoalsFor > rows[j].GoalsFor
		}
		return rows[i].Team.Name < rows[j].Team.Name
	})

	c.applyHeadToHeadTieBreak(rows, matches)

	for idx := range rows {
		rows[idx].Position = idx + 1
	}

	return rows
}

func (c defaultStandingsCalculator) applyHeadToHeadTieBreak(rows []model.Standing, matches []model.Match) {
	for i := 0; i < len(rows); {
		j := i + 1
		for j < len(rows) && hasSamePrimaryRanking(rows[i], rows[j]) {
			j++
		}

		if j-i > 1 {
			tied := append([]model.Standing(nil), rows[i:j]...)
			miniStats := c.calculateMiniTable(tied, matches)

			sort.SliceStable(tied, func(a, b int) bool {
				leftStats := miniStats[tied[a].TeamID]
				rightStats := miniStats[tied[b].TeamID]
				if leftStats.Points != rightStats.Points {
					return leftStats.Points > rightStats.Points
				}
				if leftStats.GoalDifference != rightStats.GoalDifference {
					return leftStats.GoalDifference > rightStats.GoalDifference
				}
				if leftStats.GoalsFor != rightStats.GoalsFor {
					return leftStats.GoalsFor > rightStats.GoalsFor
				}
				return tied[a].Team.Name < tied[b].Team.Name
			})

			copy(rows[i:j], tied)
		}

		i = j
	}
}

func (c defaultStandingsCalculator) calculateMiniTable(group []model.Standing, matches []model.Match) map[int64]model.Standing {
	teamSet := make(map[int64]struct{}, len(group))
	miniTable := make(map[int64]model.Standing, len(group))
	for _, row := range group {
		teamSet[row.TeamID] = struct{}{}
		miniTable[row.TeamID] = model.Standing{TeamID: row.TeamID, Team: row.Team}
	}

	for _, match := range matches {
		if !match.IsPlayed || match.HomeGoals == nil || match.AwayGoals == nil {
			continue
		}

		_, homeInGroup := teamSet[match.HomeTeamID]
		_, awayInGroup := teamSet[match.AwayTeamID]
		if !homeInGroup || !awayInGroup {
			continue
		}

		home := miniTable[match.HomeTeamID]
		away := miniTable[match.AwayTeamID]

		homeGoals := *match.HomeGoals
		awayGoals := *match.AwayGoals

		home.Played++
		away.Played++
		home.GoalsFor += homeGoals
		home.GoalsAgainst += awayGoals
		away.GoalsFor += awayGoals
		away.GoalsAgainst += homeGoals

		switch {
		case homeGoals > awayGoals:
			home.Won++
			home.Points += 3
			away.Lost++
		case homeGoals < awayGoals:
			away.Won++
			away.Points += 3
			home.Lost++
		default:
			home.Drawn++
			away.Drawn++
			home.Points++
			away.Points++
		}

		home.GoalDifference = home.GoalsFor - home.GoalsAgainst
		away.GoalDifference = away.GoalsFor - away.GoalsAgainst
		miniTable[home.TeamID] = home
		miniTable[away.TeamID] = away
	}

	return miniTable
}

func hasSamePrimaryRanking(left, right model.Standing) bool {
	return left.Points == right.Points &&
		left.GoalDifference == right.GoalDifference &&
		left.GoalsFor == right.GoalsFor
}
