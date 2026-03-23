package handler

import (
	"encoding/json"
	"net/http"

	"room-booking-service/internal/delivery/http/dto"
	"room-booking-service/internal/usecase"
	apperrors "room-booking-service/pkg/errors"
)

// ScheduleHandler handles schedule endpoints
type ScheduleHandler struct {
	scheduleUseCase *usecase.ScheduleUseCase
}

// NewScheduleHandler creates a new schedule handler
func NewScheduleHandler(scheduleUseCase *usecase.ScheduleUseCase) *ScheduleHandler {
	return &ScheduleHandler{
		scheduleUseCase: scheduleUseCase,
	}
}

// CreateSchedule handles schedule creation
// @Summary Create room schedule
// @Tags schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Room ID (UUID)"
// @Param payload body dto.CreateScheduleRequest true "Create schedule payload"
// @Success 201 {object} dto.ScheduleResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /rooms/{roomId}/schedule/create [post]
func (h *ScheduleHandler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	// Get roomId from URL path
	roomIDFromPath, err := parseUUIDFromPath(r, "roomId")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid room ID in path")
		return
	}

	var req dto.CreateScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid request body")
		return
	}

	// Parse roomId from body
	roomIDFromBody, err := parseUUIDFromString(req.RoomID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid room ID in body")
		return
	}

	// Validate that roomId in path matches roomId in body
	if roomIDFromPath != roomIDFromBody {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "room ID in path and body must match")
		return
	}

	schedule, err := h.scheduleUseCase.CreateSchedule(
		r.Context(),
		roomIDFromPath,
		req.DaysOfWeek,
		req.StartTime,
		req.EndTime,
	)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	respondWithJSON(w, http.StatusCreated, dto.ScheduleResponse{Schedule: schedule})
}
