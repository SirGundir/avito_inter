package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"room-booking-service/internal/entity"
	apperrors "room-booking-service/pkg/errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// ScheduleRepository implements ScheduleRepository
type ScheduleRepository struct {
	db *sqlx.DB
}

// NewScheduleRepository creates a new schedule repository
func NewScheduleRepository(db *sqlx.DB) *ScheduleRepository {
	return &ScheduleRepository{db: db}
}

// Create creates a new schedule
func (r *ScheduleRepository) Create(ctx context.Context, schedule *entity.Schedule) error {
	query := `
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := getDB(ctx, r.db).ExecContext(
		ctx, query,
		schedule.ID,
		schedule.RoomID,
		pq.Array(schedule.DaysOfWeek),
		schedule.StartTime,
		schedule.EndTime,
		schedule.CreatedAt,
	)
	if err != nil {
		// Check for unique constraint violation
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return apperrors.ErrScheduleExists
		}
		return fmt.Errorf("create schedule: %w", err)
	}

	return nil
}

// GetByRoomID retrieves a schedule by room ID
func (r *ScheduleRepository) GetByRoomID(ctx context.Context, roomID uuid.UUID) (*entity.Schedule, error) {
	query := `
		SELECT id, room_id, days_of_week, start_time, end_time, created_at
		FROM schedules
		WHERE room_id = $1
	`

	var schedule entity.Schedule
	var daysOfWeek []int64

	err := getDB(ctx, r.db).QueryRowContext(ctx, query, roomID).Scan(
		&schedule.ID,
		&schedule.RoomID,
		pq.Array(&daysOfWeek),
		&schedule.StartTime,
		&schedule.EndTime,
		&schedule.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("get schedule by room id: %w", err)
	}

	// Convert []int64 to []int
	schedule.DaysOfWeek = make([]int, len(daysOfWeek))
	for i, v := range daysOfWeek {
		schedule.DaysOfWeek[i] = int(v)
	}

	return &schedule, nil
}

// HasSchedule checks if a room has a schedule
func (r *ScheduleRepository) HasSchedule(ctx context.Context, roomID uuid.UUID) (bool, error) {
	query := `
		SELECT EXISTS(SELECT 1 FROM schedules WHERE room_id = $1)
	`

	var exists bool
	err := getDB(ctx, r.db).GetContext(ctx, &exists, query, roomID)
	if err != nil {
		return false, fmt.Errorf("check schedule exists: %w", err)
	}

	return exists, nil
}
