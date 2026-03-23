package usecase

import (
	"context"
	"time"

	"room-booking-service/internal/entity"

	"github.com/google/uuid"
)

// UserRepository defines methods for user data access
type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
}

// RoomRepository defines methods for room data access
type RoomRepository interface {
	Create(ctx context.Context, room *entity.Room) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Room, error)
	List(ctx context.Context) ([]*entity.Room, error)
}

// ScheduleRepository defines methods for schedule data access
type ScheduleRepository interface {
	Create(ctx context.Context, schedule *entity.Schedule) error
	GetByRoomID(ctx context.Context, roomID uuid.UUID) (*entity.Schedule, error)
	HasSchedule(ctx context.Context, roomID uuid.UUID) (bool, error)
}

// SlotRepository defines methods for slot data access
type SlotRepository interface {
	Create(ctx context.Context, slot *entity.Slot) error
	CreateBatch(ctx context.Context, slots []*entity.Slot) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Slot, error)
	GetAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*entity.Slot, error)
	GetLatestSlotDate(ctx context.Context, roomID uuid.UUID) (*time.Time, error)
}

// BookingRepository defines methods for booking data access
type BookingRepository interface {
	Create(ctx context.Context, booking *entity.Booking) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Booking, error)
	GetBySlotID(ctx context.Context, slotID uuid.UUID) (*entity.Booking, error)
	GetUserBookings(ctx context.Context, userID uuid.UUID, futureOnly bool) ([]*entity.Booking, error)
	ListAll(ctx context.Context, page, pageSize int) ([]*entity.Booking, int, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status entity.BookingStatus) error
	UpdateConferenceLink(ctx context.Context, id uuid.UUID, conferenceLink string) error
	IsSlotBooked(ctx context.Context, slotID uuid.UUID) (bool, error)
}

// TransactionManager defines transaction management interface
type TransactionManager interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// ConferenceService defines a conference-link provider.
type ConferenceService interface {
	CreateConferenceLink(ctx context.Context, bookingID, slotID, userID uuid.UUID) (string, error)
}
