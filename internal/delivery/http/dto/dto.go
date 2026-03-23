package dto

import "github.com/google/uuid"

// Error response DTOs
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Auth DTOs
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type DummyLoginRequest struct {
	Role string `json:"role"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

type UserResponse struct {
	User interface{} `json:"user"`
}

// Room DTOs
type CreateRoomRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Capacity    *int    `json:"capacity,omitempty"`
}

type RoomResponse struct {
	Room interface{} `json:"room"`
}

type RoomsResponse struct {
	Rooms []interface{} `json:"rooms"`
}

// Schedule DTOs
type CreateScheduleRequest struct {
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

type ScheduleResponse struct {
	Schedule interface{} `json:"schedule"`
}

// Slot DTOs
type SlotsResponse struct {
	Slots []interface{} `json:"slots"`
}

// Booking DTOs
type CreateBookingRequest struct {
	SlotID               uuid.UUID `json:"slotId"`
	CreateConferenceLink bool      `json:"createConferenceLink"`
}

type BookingResponse struct {
	Booking interface{} `json:"booking"`
}

type BookingsResponse struct {
	Bookings   []interface{} `json:"bookings"`
	Pagination *Pagination   `json:"pagination,omitempty"`
}

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}
