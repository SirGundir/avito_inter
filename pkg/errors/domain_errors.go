package errors

import "errors"

// Domain errors
var (
	// General errors
	ErrInvalidRequest = errors.New("invalid request")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrNotFound       = errors.New("not found")
	ErrInternalError  = errors.New("internal server error")

	// Room errors
	ErrRoomNotFound = errors.New("room not found")

	// Schedule errors
	ErrScheduleExists    = errors.New("schedule already exists for this room")
	ErrInvalidDaysOfWeek = errors.New("invalid days of week")
	ErrInvalidTimeFormat = errors.New("invalid time format")
	ErrInvalidTimeRange  = errors.New("end time must be after start time")

	// Slot errors
	ErrSlotNotFound      = errors.New("slot not found")
	ErrSlotAlreadyBooked = errors.New("slot already booked")
	ErrSlotInPast        = errors.New("cannot book slot in the past")

	// Booking errors
	ErrBookingNotFound = errors.New("booking not found")
	ErrNotOwner        = errors.New("cannot cancel another user's booking")
	ErrAdminCannotBook = errors.New("admin cannot create bookings")

	// Validation errors
	ErrEmailRequired    = errors.New("email is required")
	ErrPasswordRequired = errors.New("password is required")
	ErrInvalidEmail     = errors.New("invalid email format")
)

// Error codes for API responses
const (
	CodeInvalidRequest    = "INVALID_REQUEST"
	CodeUnauthorized      = "UNAUTHORIZED"
	CodeForbidden         = "FORBIDDEN"
	CodeNotFound          = "NOT_FOUND"
	CodeRoomNotFound      = "ROOM_NOT_FOUND"
	CodeSlotNotFound      = "SLOT_NOT_FOUND"
	CodeSlotAlreadyBooked = "SLOT_ALREADY_BOOKED"
	CodeBookingNotFound   = "BOOKING_NOT_FOUND"
	CodeScheduleExists    = "SCHEDULE_EXISTS"
	CodeInternalError     = "INTERNAL_ERROR"
)
