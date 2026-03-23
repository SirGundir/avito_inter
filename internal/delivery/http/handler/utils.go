package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"room-booking-service/internal/delivery/http/dto"
	apperrors "room-booking-service/pkg/errors"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// respondWithJSON writes a JSON response
func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

// respondWithError writes an error response
func respondWithError(w http.ResponseWriter, statusCode int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(dto.ErrorResponse{
		Error: dto.ErrorDetail{
			Code:    code,
			Message: message,
		},
	}); err != nil {
		http.Error(w, "failed to encode error response", http.StatusInternalServerError)
	}
}

// handleUseCaseError maps domain errors to HTTP responses
func handleUseCaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperrors.ErrInvalidRequest):
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, err.Error())
	case errors.Is(err, apperrors.ErrUnauthorized):
		respondWithError(w, http.StatusUnauthorized, apperrors.CodeUnauthorized, err.Error())
	case errors.Is(err, apperrors.ErrForbidden):
		respondWithError(w, http.StatusForbidden, apperrors.CodeForbidden, err.Error())
	case errors.Is(err, apperrors.ErrNotFound):
		respondWithError(w, http.StatusNotFound, apperrors.CodeNotFound, err.Error())
	case errors.Is(err, apperrors.ErrRoomNotFound):
		respondWithError(w, http.StatusNotFound, apperrors.CodeRoomNotFound, err.Error())
	case errors.Is(err, apperrors.ErrSlotNotFound):
		respondWithError(w, http.StatusNotFound, apperrors.CodeSlotNotFound, err.Error())
	case errors.Is(err, apperrors.ErrSlotAlreadyBooked):
		respondWithError(w, http.StatusConflict, apperrors.CodeSlotAlreadyBooked, err.Error())
	case errors.Is(err, apperrors.ErrSlotInPast):
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, err.Error())
	case errors.Is(err, apperrors.ErrBookingNotFound):
		respondWithError(w, http.StatusNotFound, apperrors.CodeBookingNotFound, err.Error())
	case errors.Is(err, apperrors.ErrNotOwner):
		respondWithError(w, http.StatusForbidden, apperrors.CodeForbidden, "cannot cancel another user's booking")
	case errors.Is(err, apperrors.ErrScheduleExists):
		respondWithError(w, http.StatusConflict, apperrors.CodeScheduleExists, err.Error())
	case errors.Is(err, apperrors.ErrAdminCannotBook):
		respondWithError(w, http.StatusForbidden, apperrors.CodeForbidden, err.Error())
	case errors.Is(err, apperrors.ErrInvalidDaysOfWeek):
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, err.Error())
	case errors.Is(err, apperrors.ErrInvalidTimeFormat):
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, err.Error())
	case errors.Is(err, apperrors.ErrInvalidTimeRange):
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, err.Error())
	case errors.Is(err, apperrors.ErrEmailRequired):
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, err.Error())
	case errors.Is(err, apperrors.ErrPasswordRequired):
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, err.Error())
	default:
		respondWithError(w, http.StatusInternalServerError, apperrors.CodeInternalError, "internal server error")
	}
}

// InfoHandler returns 200 OK for health checks
// @Summary Health check
// @Description Always returns 200 if service process is alive.
// @Tags system
// @Success 200
// @Router /_info [get]
func InfoHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// parseUUIDFromPath extracts and parses UUID from URL path variable
func parseUUIDFromPath(r *http.Request, key string) (uuid.UUID, error) {
	vars := mux.Vars(r)
	idStr := vars[key]
	return uuid.Parse(idStr)
}

// parseUUIDFromString parses UUID from string
func parseUUIDFromString(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}
