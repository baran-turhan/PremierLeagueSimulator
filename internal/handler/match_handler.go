package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"premierleaguesimulator/internal/dto"
	"premierleaguesimulator/internal/service"
)

// MatchHTTPHandler serves match query and edit endpoints.
type MatchHTTPHandler struct {
	matchService service.MatchService
}

// NewMatchHTTPHandler creates a match HTTP handler instance.
func NewMatchHTTPHandler(matchService service.MatchService) *MatchHTTPHandler {
	return &MatchHTTPHandler{matchService: matchService}
}

// RegisterRoutes registers all match-related HTTP routes.
func (h *MatchHTTPHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/matches/week/{week}", h.getMatchesByWeek)
	mux.HandleFunc("PUT /api/matches/{id}", h.updateMatchResult)
}

func (h *MatchHTTPHandler) getMatchesByWeek(w http.ResponseWriter, r *http.Request) {
	weekValue := r.PathValue("week")
	week, err := strconv.Atoi(weekValue)
	if err != nil {
		writeError(w, fmt.Errorf("%w: invalid week parameter", service.ErrInvalidMatchWeek))
		return
	}

	matches, err := h.matchService.GetMatchesByWeek(r.Context(), week)
	if err != nil {
		writeError(w, err)
		return
	}

	seasonID := int64(0)
	if len(matches) > 0 {
		seasonID = matches[0].SeasonID
	}

	writeJSON(w, http.StatusOK, dto.WeekMatchesResponse{
		SeasonID: seasonID,
		Week:     week,
		Matches:  toMatchResponses(matches),
	})
}

func (h *MatchHTTPHandler) updateMatchResult(w http.ResponseWriter, r *http.Request) {
	idValue := r.PathValue("id")
	matchID, err := strconv.ParseInt(idValue, 10, 64)
	if err != nil || matchID <= 0 {
		writeError(w, fmt.Errorf("%w", service.ErrInvalidMatchID))
		return
	}

	request := dto.UpdateMatchRequest{}
	if err := decodeJSONBody(r, &request); err != nil {
		writeError(w, err)
		return
	}

	season, standings, err := h.matchService.UpdateMatchResult(r.Context(), matchID, request.HomeGoals, request.AwayGoals)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.StandingsResponse{
		Season:    toSeasonResponse(season),
		Standings: toStandingsResponseRows(standings),
	})
}
