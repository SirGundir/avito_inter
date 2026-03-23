package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"room-booking-service/internal/delivery/http/dto"
	"room-booking-service/internal/delivery/http/middleware"
	"room-booking-service/internal/usecase"
	apperrors "room-booking-service/pkg/errors"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// BookingHandler handles booking endpoints
type BookingHandler struct {
	bookingUseCase *usecase.BookingUseCase
}

// NewBookingHandler creates a new booking handler
func NewBookingHandler(bookingUseCase *usecase.BookingUseCase) *BookingHandler {
	return &BookingHandler{
		bookingUseCase: bookingUseCase,
	}
}

// CreateBooking handles booking creation
// @Summary Create booking
// @Tags bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body dto.CreateBookingRequest true "Create booking payload"
// @Success 201 {object} dto.BookingResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/create [post]
func (h *BookingHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context
	userID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, apperrors.CodeUnauthorized, "unauthorized")
		return
	}

	// Verify user is not admin
	role, err := middleware.GetRoleFromContext(r.Context())
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, apperrors.CodeUnauthorized, "unauthorized")
		return
	}

	if role == "admin" {
		respondWithError(w, http.StatusForbidden, apperrors.CodeForbidden, "admin cannot create bookings")
		return
	}

	var req dto.CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid request body")
		return
	}

	booking, err := h.bookingUseCase.CreateBooking(r.Context(), userID, req.SlotID, req.CreateConferenceLink)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	respondWithJSON(w, http.StatusCreated, dto.BookingResponse{Booking: booking})
}

// CancelBooking handles booking cancellation
// @Summary Cancel booking
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Param bookingId path string true "Booking ID (UUID)"
// @Success 200 {object} dto.BookingResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/{bookingId}/cancel [post]
func (h *BookingHandler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context
	userID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, apperrors.CodeUnauthorized, "unauthorized")
		return
	}

	// Get booking ID from path
	vars := mux.Vars(r)
	bookingID, err := uuid.Parse(vars["bookingId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid booking ID")
		return
	}

	booking, err := h.bookingUseCase.CancelBooking(r.Context(), bookingID, userID)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, dto.BookingResponse{Booking: booking})
}

// GetMyBookings handles getting current user's bookings
// @Summary List my bookings
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.BookingsResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/my [get]
func (h *BookingHandler) GetMyBookings(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context
	userID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, apperrors.CodeUnauthorized, "unauthorized")
		return
	}

	// Get future bookings only (as per requirements)
	bookings, err := h.bookingUseCase.GetUserBookings(r.Context(), userID, true)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	// Convert to interface slice
	bookingsInterface := make([]interface{}, len(bookings))
	for i, booking := range bookings {
		bookingsInterface[i] = booking
	}

	respondWithJSON(w, http.StatusOK, dto.BookingsResponse{Bookings: bookingsInterface})
}

// ListAllBookings handles listing all bookings with pagination (admin only)
// @Summary List all bookings (admin)
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number (>=1)" default(1)
// @Param pageSize query int false "Page size (1..100)" default(20)
// @Success 200 {object} dto.BookingsResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/list [get]
func (h *BookingHandler) ListAllBookings(w http.ResponseWriter, r *http.Request) {
	// Parse pagination parameters
	page := 1
	pageSize := 20

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil || p < 1 {
			respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid page: must be integer >= 1")
			return
		}
		page = p
	}

	if pageSizeStr := r.URL.Query().Get("pageSize"); pageSizeStr != "" {
		ps, err := strconv.Atoi(pageSizeStr)
		if err != nil || ps < 1 || ps > 100 {
			respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid pageSize: must be integer in range 1..100")
			return
		}
		pageSize = ps
	}

	bookings, total, err := h.bookingUseCase.ListAllBookings(r.Context(), page, pageSize)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	// Convert to interface slice
	bookingsInterface := make([]interface{}, len(bookings))
	for i, booking := range bookings {
		bookingsInterface[i] = booking
	}

	respondWithJSON(w, http.StatusOK, dto.BookingsResponse{
		Bookings: bookingsInterface,
		Pagination: &dto.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	})
}
