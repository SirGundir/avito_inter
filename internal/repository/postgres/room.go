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
)

// RoomRepository implements RoomRepository
type RoomRepository struct {
	db *sqlx.DB
}

// NewRoomRepository creates a new room repository
func NewRoomRepository(db *sqlx.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

// Create creates a new room
func (r *RoomRepository) Create(ctx context.Context, room *entity.Room) error {
	query := `
		INSERT INTO rooms (id, name, description, capacity, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := getDB(ctx, r.db).ExecContext(
		ctx, query,
		room.ID, room.Name, room.Description, room.Capacity, room.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create room: %w", err)
	}

	return nil
}

// GetByID retrieves a room by ID
func (r *RoomRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Room, error) {
	query := `
		SELECT id, name, description, capacity, created_at
		FROM rooms
		WHERE id = $1
	`

	var room entity.Room
	err := getDB(ctx, r.db).GetContext(ctx, &room, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.ErrRoomNotFound
		}
		return nil, fmt.Errorf("get room by id: %w", err)
	}

	return &room, nil
}

// List retrieves all rooms
func (r *RoomRepository) List(ctx context.Context) ([]*entity.Room, error) {
	query := `
		SELECT id, name, description, capacity, created_at
		FROM rooms
		ORDER BY created_at DESC
	`

	var rooms []*entity.Room
	err := getDB(ctx, r.db).SelectContext(ctx, &rooms, query)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}

	return rooms, nil
}
