package handler

import (
	"encoding/json"
	"net/http"

	"room-booking-service/internal/delivery/http/dto"
	"room-booking-service/internal/usecase"
	apperrors "room-booking-service/pkg/errors"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// RoomHandler handles room endpoints
type RoomHandler struct {
	roomUseCase *usecase.RoomUseCase
}

// NewRoomHandler creates a new room handler
func NewRoomHandler(roomUseCase *usecase.RoomUseCase) *RoomHandler {
	return &RoomHandler{
		roomUseCase: roomUseCase,
	}
}

// CreateRoom handles room creation
// @Summary Create room
// @Tags rooms
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body dto.CreateRoomRequest true "Create room payload"
// @Success 201 {object} dto.RoomResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /rooms/create [post]
func (h *RoomHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid request body")
		return
	}

	room, err := h.roomUseCase.CreateRoom(r.Context(), req.Name, req.Description, req.Capacity)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	respondWithJSON(w, http.StatusCreated, dto.RoomResponse{Room: room})
}

// ListRooms handles listing all rooms
// @Summary List rooms
// @Tags rooms
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.RoomsResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /rooms/list [get]
func (h *RoomHandler) ListRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.roomUseCase.ListRooms(r.Context())
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	// Convert to interface slice
	roomsInterface := make([]interface{}, len(rooms))
	for i, room := range rooms {
		roomsInterface[i] = room
	}

	respondWithJSON(w, http.StatusOK, dto.RoomsResponse{Rooms: roomsInterface})
}

// GetRoom handles getting a room by ID
func (h *RoomHandler) GetRoom(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomID, err := uuid.Parse(vars["roomId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid room ID")
		return
	}

	room, err := h.roomUseCase.GetRoom(r.Context(), roomID)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, dto.RoomResponse{Room: room})
}
