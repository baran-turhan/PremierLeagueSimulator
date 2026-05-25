package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"premierleaguesimulator/internal/dto"
	"premierleaguesimulator/internal/service"
)

type badRequestError struct {
	message string
}

func (e badRequestError) Error() string {
	return e.message
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(payload); err != nil {
		http.Error(w, `{"error":"failed to encode response"}`, http.StatusInternalServerError)
	}
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "internal server error"

	switch {
	case errors.Is(err, service.ErrSeasonNotInitialized):
		status = http.StatusNotFound
		message = err.Error()
	case errors.Is(err, service.ErrSeasonCompleted):
		status = http.StatusConflict
		message = err.Error()
	case errors.Is(err, service.ErrNoPendingMatches):
		status = http.StatusConflict
		message = err.Error()
	case errors.Is(err, service.ErrPredictionUnavailable):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, service.ErrInvalidMatchWeek):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, service.ErrInvalidScore):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, service.ErrInvalidMatchID):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, service.ErrMatchNotFound):
		status = http.StatusNotFound
		message = err.Error()
	case errors.Is(err, service.ErrMatchNotPlayed):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, service.ErrWeekNotFound):
		status = http.StatusNotFound
		message = err.Error()
	default:
		var requestErr badRequestError
		if errors.As(err, &requestErr) {
			status = http.StatusBadRequest
			message = requestErr.Error()
		} else {
			message = err.Error()
		}
	}

	writeJSON(w, status, dto.ErrorResponse{Error: message})
}

// decodeJSONBody parses and validates one JSON object payload.
func decodeJSONBody(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return badRequestError{message: fmt.Sprintf("invalid JSON body: %v", err)}
	}

	if err := decoder.Decode(&struct{}{}); err == nil {
		return badRequestError{message: "invalid JSON body: only one JSON object is allowed"}
	}

	return nil
}
