package handler

import (
	"net/http"
	"time"

	"room-booking-service/internal/delivery/http/dto"
	"room-booking-service/internal/usecase"
	apperrors "room-booking-service/pkg/errors"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// SlotHandler handles slot endpoints
type SlotHandler struct {
	slotUseCase *usecase.SlotUseCase
}

// NewSlotHandler creates a new slot handler
func NewSlotHandler(slotUseCase *usecase.SlotUseCase) *SlotHandler {
	return &SlotHandler{
		slotUseCase: slotUseCase,
	}
}

// GetAvailableSlots handles getting available slots for a room on a specific date
// @Summary List available slots
// @Tags slots
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Room ID (UUID)"
// @Param date query string true "Date in YYYY-MM-DD"
// @Success 200 {object} dto.SlotsResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /rooms/{roomId}/slots/list [get]
func (h *SlotHandler) GetAvailableSlots(w http.ResponseWriter, r *http.Request) {
	// Get room ID from path
	vars := mux.Vars(r)
	roomID, err := uuid.Parse(vars["roomId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid room ID")
		return
	}

	// Get date from query params
	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "date parameter is required")
		return
	}

	// Parse date (ISO 8601 format: YYYY-MM-DD)
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid date format")
		return
	}

	// Get available slots
	slots, err := h.slotUseCase.GetAvailableSlots(r.Context(), roomID, date)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	// Convert to interface slice
	slotsInterface := make([]interface{}, len(slots))
	for i, slot := range slots {
		slotsInterface[i] = slot
	}

	respondWithJSON(w, http.StatusOK, dto.SlotsResponse{Slots: slotsInterface})
}
