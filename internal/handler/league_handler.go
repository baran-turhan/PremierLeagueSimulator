package handler

import (
	"net/http"

	"premierleaguesimulator/internal/dto"
	"premierleaguesimulator/internal/service"
)

// LeagueHTTPHandler serves league and prediction endpoints.
type LeagueHTTPHandler struct {
	leagueService     service.LeagueService
	predictionService service.PredictionService
}

// NewLeagueHTTPHandler creates a league HTTP handler instance.
func NewLeagueHTTPHandler(leagueService service.LeagueService, predictionService service.PredictionService) *LeagueHTTPHandler {
	return &LeagueHTTPHandler{
		leagueService:     leagueService,
		predictionService: predictionService,
	}
}

// RegisterRoutes registers all league-related HTTP routes.
func (h *LeagueHTTPHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/league/init", h.initLeague)
	mux.HandleFunc("GET /api/league/status", h.getLeagueStatus)
	mux.HandleFunc("GET /api/league/standings", h.getStandings)
	mux.HandleFunc("POST /api/league/next-week", h.playNextWeek)
	mux.HandleFunc("POST /api/league/play-all", h.playAll)
	mux.HandleFunc("GET /api/league/predictions", h.getPredictions)
}

func (h *LeagueHTTPHandler) initLeague(w http.ResponseWriter, r *http.Request) {
	season, fixturesByWeek, err := h.leagueService.InitSeason(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	fixtureResponse := make(map[int][]dto.MatchResponse, len(fixturesByWeek))
	for week, matches := range fixturesByWeek {
		fixtureResponse[week] = toMatchResponses(matches)
	}

	writeJSON(w, http.StatusCreated, dto.LeagueInitResponse{
		Season:         toSeasonResponse(season),
		FixturesByWeek: fixtureResponse,
	})
}

func (h *LeagueHTTPHandler) getLeagueStatus(w http.ResponseWriter, r *http.Request) {
	season, err := h.leagueService.GetStatus(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toSeasonResponse(season))
}

func (h *LeagueHTTPHandler) getStandings(w http.ResponseWriter, r *http.Request) {
	season, standings, err := h.leagueService.GetStandings(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.StandingsResponse{
		Season:    toSeasonResponse(season),
		Standings: toStandingsResponseRows(standings),
	})
}

func (h *LeagueHTTPHandler) playNextWeek(w http.ResponseWriter, r *http.Request) {
	season, week, matches, standings, err := h.leagueService.PlayNextWeek(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.PlayNextWeekResponse{
		Season:    toSeasonResponse(season),
		Week:      week,
		Matches:   toMatchResponses(matches),
		Standings: toStandingsResponseRows(standings),
	})
}

func (h *LeagueHTTPHandler) playAll(w http.ResponseWriter, r *http.Request) {
	season, resultsByWeek, standings, err := h.leagueService.PlayAll(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	responseResults := make(map[int][]dto.MatchResponse, len(resultsByWeek))
	for week, matches := range resultsByWeek {
		responseResults[week] = toMatchResponses(matches)
	}

	writeJSON(w, http.StatusOK, dto.PlayAllResponse{
		Season:        toSeasonResponse(season),
		ResultsByWeek: responseResults,
		Standings:     toStandingsResponseRows(standings),
	})
}

func (h *LeagueHTTPHandler) getPredictions(w http.ResponseWriter, r *http.Request) {
	season, predictions, err := h.predictionService.GetPredictions(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.PredictionsResponse{
		Season:      toSeasonResponse(season),
		Predictions: toPredictionResponses(predictions),
	})
}
