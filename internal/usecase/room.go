package usecase

import (
	"context"
	"fmt"
	"time"

	"room-booking-service/internal/entity"
	apperrors "room-booking-service/pkg/errors"

	"github.com/google/uuid"
)

// RoomUseCase handles room business logic
type RoomUseCase struct {
	roomRepo RoomRepository
}

// NewRoomUseCase creates a new room use case
func NewRoomUseCase(roomRepo RoomRepository) *RoomUseCase {
	return &RoomUseCase{
		roomRepo: roomRepo,
	}
}

// CreateRoom creates a new meeting room
func (uc *RoomUseCase) CreateRoom(ctx context.Context, name string, description *string, capacity *int) (*entity.Room, error) {
	if name == "" {
		return nil, apperrors.ErrInvalidRequest
	}

	room := &entity.Room{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
		CreatedAt:   time.Now().UTC(),
	}

	if err := uc.roomRepo.Create(ctx, room); err != nil {
		return nil, fmt.Errorf("create room: %w", err)
	}

	return room, nil
}

// GetRoom retrieves a room by ID
func (uc *RoomUseCase) GetRoom(ctx context.Context, id uuid.UUID) (*entity.Room, error) {
	room, err := uc.roomRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return room, nil
}

// ListRooms retrieves all rooms
func (uc *RoomUseCase) ListRooms(ctx context.Context) ([]*entity.Room, error) {
	rooms, err := uc.roomRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}

	return rooms, nil
}
