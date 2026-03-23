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

// SlotRepository implements SlotRepository
type SlotRepository struct {
	db *sqlx.DB
}

// NewSlotRepository creates a new slot repository
func NewSlotRepository(db *sqlx.DB) *SlotRepository {
	return &SlotRepository{db: db}
}

// Create creates a new slot
func (r *SlotRepository) Create(ctx context.Context, slot *entity.Slot) error {
	query := `
		INSERT INTO slots (id, room_id, start_time, end_time)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (room_id, start_time) DO NOTHING
	`

	_, err := getDB(ctx, r.db).ExecContext(
		ctx, query,
		slot.ID, slot.RoomID, slot.Start, slot.End,
	)
	if err != nil {
		return fmt.Errorf("create slot: %w", err)
	}

	return nil
}

// CreateBatch creates multiple slots in a single transaction
func (r *SlotRepository) CreateBatch(ctx context.Context, slots []*entity.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	query := `
		INSERT INTO slots (id, room_id, start_time, end_time)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (room_id, start_time) DO NOTHING
	`

	db := getDB(ctx, r.db)

	for _, slot := range slots {
		_, err := db.ExecContext(ctx, query, slot.ID, slot.RoomID, slot.Start, slot.End)
		if err != nil {
			return fmt.Errorf("create slot batch: %w", err)
		}
	}

	return nil
}

// GetByID retrieves a slot by ID
func (r *SlotRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Slot, error) {
	query := `
		SELECT id, room_id, start_time, end_time
		FROM slots
		WHERE id = $1
	`

	var slot entity.Slot
	err := getDB(ctx, r.db).GetContext(ctx, &slot, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.ErrSlotNotFound
		}
		return nil, fmt.Errorf("get slot by id: %w", err)
	}

	return &slot, nil
}

// GetAvailableSlots retrieves available (not booked) slots for a room on a specific date
// This is the most performance-critical query - optimized with indexes
func (r *SlotRepository) GetAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*entity.Slot, error) {
	// Start and end of the day in UTC
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	// Query with LEFT JOIN to find slots without active bookings
	// Uses idx_slots_room_start_end and idx_bookings_slot_status indexes
	query := `
		SELECT s.id, s.room_id, s.start_time, s.end_time
		FROM slots s
		LEFT JOIN bookings b ON s.id = b.slot_id AND b.status = 'active'
		WHERE s.room_id = $1
			AND s.start_time >= $2
			AND s.start_time < $3
			AND b.id IS NULL
		ORDER BY s.start_time
	`

	var slots []*entity.Slot
	err := getDB(ctx, r.db).SelectContext(ctx, &slots, query, roomID, startOfDay, endOfDay)
	if err != nil {
		return nil, fmt.Errorf("get available slots: %w", err)
	}

	return slots, nil
}

// GetLatestSlotDate returns the latest slot date for a room
func (r *SlotRepository) GetLatestSlotDate(ctx context.Context, roomID uuid.UUID) (*time.Time, error) {
	query := `
		SELECT MAX(start_time)
		FROM slots
		WHERE room_id = $1
	`

	var latestTime sql.NullTime
	err := getDB(ctx, r.db).GetContext(ctx, &latestTime, query, roomID)
	if err != nil {
		return nil, fmt.Errorf("get latest slot date: %w", err)
	}

	if !latestTime.Valid {
		return nil, nil
	}

	return &latestTime.Time, nil
}
