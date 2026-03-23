package entity

import (
	"time"

	"github.com/google/uuid"
)

// Role represents user role in the system
type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

// BookingStatus represents the status of a booking
type BookingStatus string

const (
	BookingStatusActive    BookingStatus = "active"
	BookingStatusCancelled BookingStatus = "cancelled"
)

// User represents a user in the system
type User struct {
	ID        uuid.UUID `db:"id" json:"id"`
	Email     string    `db:"email" json:"email"`
	Password  string    `db:"password" json:"-"` // Never expose password in JSON
	Role      Role      `db:"role" json:"role"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

// Room represents a meeting room
type Room struct {
	ID          uuid.UUID `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Description *string   `db:"description" json:"description,omitempty"`
	Capacity    *int      `db:"capacity" json:"capacity,omitempty"`
	CreatedAt   time.Time `db:"created_at" json:"createdAt"`
}

// Schedule represents room availability schedule
type Schedule struct {
	ID         uuid.UUID `db:"id" json:"id"`
	RoomID     uuid.UUID `db:"room_id" json:"roomId"`
	DaysOfWeek []int     `db:"days_of_week" json:"daysOfWeek"` // 1=Mon, 7=Sun
	StartTime  string    `db:"start_time" json:"startTime"`    // HH:MM format
	EndTime    string    `db:"end_time" json:"endTime"`        // HH:MM format
	CreatedAt  time.Time `db:"created_at" json:"createdAt"`
}

// Slot represents a bookable time slot
type Slot struct {
	ID     uuid.UUID `db:"id" json:"id"`
	RoomID uuid.UUID `db:"room_id" json:"roomId"`
	Start  time.Time `db:"start_time" json:"start"`
	End    time.Time `db:"end_time" json:"end"`
}

// Booking represents a room booking
type Booking struct {
	ID             uuid.UUID     `db:"id" json:"id"`
	SlotID         uuid.UUID     `db:"slot_id" json:"slotId"`
	UserID         uuid.UUID     `db:"user_id" json:"userId"`
	Status         BookingStatus `db:"status" json:"status"`
	ConferenceLink *string       `db:"conference_link" json:"conferenceLink,omitempty"`
	CreatedAt      time.Time     `db:"created_at" json:"createdAt"`
}

// Fixed UUIDs for dummy login
const (
	AdminUserID   = "00000000-0000-0000-0000-000000000001"
	RegularUserID = "00000000-0000-0000-0000-000000000002"
)
