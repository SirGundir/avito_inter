package usecase

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"room-booking-service/internal/entity"
	apperrors "room-booking-service/pkg/errors"

	"github.com/google/uuid"
)

// ScheduleUseCase handles schedule business logic
type ScheduleUseCase struct {
	scheduleRepo ScheduleRepository
	roomRepo     RoomRepository
	slotUseCase  *SlotUseCase
}

// NewScheduleUseCase creates a new schedule use case
func NewScheduleUseCase(
	scheduleRepo ScheduleRepository,
	roomRepo RoomRepository,
	slotUseCase *SlotUseCase,
) *ScheduleUseCase {
	return &ScheduleUseCase{
		scheduleRepo: scheduleRepo,
		roomRepo:     roomRepo,
		slotUseCase:  slotUseCase,
	}
}

// CreateSchedule creates a new schedule for a room
func (uc *ScheduleUseCase) CreateSchedule(
	ctx context.Context,
	roomID uuid.UUID,
	daysOfWeek []int,
	startTime, endTime string,
) (*entity.Schedule, error) {
	// Validate room exists
	_, err := uc.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	// Check if schedule already exists for this room
	hasSchedule, err := uc.scheduleRepo.HasSchedule(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("check schedule exists: %w", err)
	}
	if hasSchedule {
		return nil, apperrors.ErrScheduleExists
	}

	// Validate days of week
	if !uc.validateDaysOfWeek(daysOfWeek) {
		return nil, apperrors.ErrInvalidDaysOfWeek
	}

	// Validate time format and range
	if !uc.validateTimeFormat(startTime) || !uc.validateTimeFormat(endTime) {
		return nil, apperrors.ErrInvalidTimeFormat
	}

	if !uc.validateTimeRange(startTime, endTime) {
		return nil, apperrors.ErrInvalidTimeRange
	}

	// Create schedule
	schedule := &entity.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
		CreatedAt:  time.Now().UTC(),
	}

	if err := uc.scheduleRepo.Create(ctx, schedule); err != nil {
		return nil, fmt.Errorf("create schedule: %w", err)
	}

	// Generate initial slots (for next 7 days)
	if err := uc.slotUseCase.GenerateSlotsForSchedule(ctx, schedule, 7); err != nil {
		// Log error but don't fail schedule creation
		// Slots can be generated later
		fmt.Printf("warning: failed to generate initial slots: %v\n", err)
	}

	return schedule, nil
}

// GetScheduleByRoomID retrieves a schedule for a room
func (uc *ScheduleUseCase) GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (*entity.Schedule, error) {
	schedule, err := uc.scheduleRepo.GetByRoomID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	return schedule, nil
}

// validateDaysOfWeek checks if days are valid (1-7)
func (uc *ScheduleUseCase) validateDaysOfWeek(days []int) bool {
	if len(days) == 0 {
		return false
	}

	for _, day := range days {
		if day < 1 || day > 7 {
			return false
		}
	}

	return true
}

// validateTimeFormat checks if time is in HH:MM format
func (uc *ScheduleUseCase) validateTimeFormat(timeStr string) bool {
	matched, _ := regexp.MatchString(`^([01]?[0-9]|2[0-3]):[0-5][0-9]$`, timeStr)
	return matched
}

// validateTimeRange checks if end time is after start time
func (uc *ScheduleUseCase) validateTimeRange(startTime, endTime string) bool {
	start, err := time.Parse("15:04", startTime)
	if err != nil {
		return false
	}

	end, err := time.Parse("15:04", endTime)
	if err != nil {
		return false
	}

	return end.After(start)
}
