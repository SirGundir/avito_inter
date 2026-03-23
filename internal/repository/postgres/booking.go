package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"room-booking-service/internal/entity"
	apperrors "room-booking-service/pkg/errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// BookingRepository implements BookingRepository
type BookingRepository struct {
	db *sqlx.DB
}

// NewBookingRepository creates a new booking repository
func NewBookingRepository(db *sqlx.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

// Create creates a new booking
func (r *BookingRepository) Create(ctx context.Context, booking *entity.Booking) error {
	query := `
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := getDB(ctx, r.db).ExecContext(
		ctx, query,
		booking.ID, booking.SlotID, booking.UserID, booking.Status, booking.ConferenceLink, booking.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create booking: %w", err)
	}

	return nil
}

// GetByID retrieves a booking by ID
func (r *BookingRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Booking, error) {
	query := `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		WHERE id = $1
	`

	var booking entity.Booking
	err := getDB(ctx, r.db).GetContext(ctx, &booking, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.ErrBookingNotFound
		}
		return nil, fmt.Errorf("get booking by id: %w", err)
	}

	return &booking, nil
}

// GetBySlotID retrieves an active booking by slot ID
func (r *BookingRepository) GetBySlotID(ctx context.Context, slotID uuid.UUID) (*entity.Booking, error) {
	query := `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		WHERE slot_id = $1 AND status = 'active'
	`

	var booking entity.Booking
	err := getDB(ctx, r.db).GetContext(ctx, &booking, query, slotID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("get booking by slot id: %w", err)
	}

	return &booking, nil
}

// GetUserBookings retrieves all bookings for a user
func (r *BookingRepository) GetUserBookings(ctx context.Context, userID uuid.UUID, futureOnly bool) ([]*entity.Booking, error) {
	query := `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		FROM bookings b
		JOIN slots s ON b.slot_id = s.id
		WHERE b.user_id = $1
	`

	if futureOnly {
		query += ` AND s.start_time >= $2`
	}

	query += ` ORDER BY b.created_at DESC`

	var bookings []*entity.Booking
	var err error

	if futureOnly {
		err = getDB(ctx, r.db).SelectContext(ctx, &bookings, query, userID, time.Now().UTC())
	} else {
		err = getDB(ctx, r.db).SelectContext(ctx, &bookings, query, userID)
	}

	if err != nil {
		return nil, fmt.Errorf("get user bookings: %w", err)
	}

	return bookings, nil
}

// ListAll retrieves all bookings with pagination
func (r *BookingRepository) ListAll(ctx context.Context, page, pageSize int) ([]*entity.Booking, int, error) {
	// Calculate offset
	offset := (page - 1) * pageSize

	// Get total count
	var total int
	countQuery := `SELECT COUNT(*) FROM bookings`
	err := getDB(ctx, r.db).GetContext(ctx, &total, countQuery)
	if err != nil {
		return nil, 0, fmt.Errorf("count bookings: %w", err)
	}

	// Get paginated results
	query := `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	var bookings []*entity.Booking
	err = getDB(ctx, r.db).SelectContext(ctx, &bookings, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list bookings: %w", err)
	}

	return bookings, total, nil
}

// UpdateStatus updates booking status
func (r *BookingRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status entity.BookingStatus) error {
	query := `
		UPDATE bookings
		SET status = $1
		WHERE id = $2
	`

	_, err := getDB(ctx, r.db).ExecContext(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("update booking status: %w", err)
	}

	return nil
}

// UpdateConferenceLink updates booking conference link.
func (r *BookingRepository) UpdateConferenceLink(ctx context.Context, id uuid.UUID, conferenceLink string) error {
	query := `
		UPDATE bookings
		SET conference_link = $1
		WHERE id = $2
	`

	_, err := getDB(ctx, r.db).ExecContext(ctx, query, conferenceLink, id)
	if err != nil {
		return fmt.Errorf("update booking conference link: %w", err)
	}

	return nil
}

// IsSlotBooked checks if a slot is already booked with an active booking
func (r *BookingRepository) IsSlotBooked(ctx context.Context, slotID uuid.UUID) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM bookings
			WHERE slot_id = $1 AND status = 'active'
		)
	`

	var exists bool
	err := getDB(ctx, r.db).GetContext(ctx, &exists, query, slotID)
	if err != nil {
		return false, fmt.Errorf("check slot booked: %w", err)
	}

	return exists, nil
}
