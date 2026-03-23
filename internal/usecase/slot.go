package usecase

import (
	"context"
	"fmt"
	"time"

	"room-booking-service/internal/entity"

	"github.com/google/uuid"
)

const (
	SlotDuration = 30 * time.Minute
)

// SlotUseCase handles slot business logic
type SlotUseCase struct {
	slotRepo     SlotRepository
	scheduleRepo ScheduleRepository
	roomRepo     RoomRepository
}

// NewSlotUseCase creates a new slot use case
func NewSlotUseCase(
	slotRepo SlotRepository,
	scheduleRepo ScheduleRepository,
	roomRepo RoomRepository,
) *SlotUseCase {
	return &SlotUseCase{
		slotRepo:     slotRepo,
		scheduleRepo: scheduleRepo,
		roomRepo:     roomRepo,
	}
}

// GetAvailableSlots retrieves available slots for a room on a specific date
// This is the hot path - must be fast (target: <200ms)
func (uc *SlotUseCase) GetAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*entity.Slot, error) {
	// Verify room exists
	_, err := uc.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	// Check if room has a schedule
	hasSchedule, err := uc.scheduleRepo.HasSchedule(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("check schedule: %w", err)
	}

	// If no schedule, return empty list (room is unavailable)
	if !hasSchedule {
		return []*entity.Slot{}, nil
	}

	// Get schedule
	schedule, err := uc.scheduleRepo.GetByRoomID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("get schedule: %w", err)
	}

	// Generate slots for the requested date if they don't exist
	if err := uc.ensureSlotsExist(ctx, schedule, date); err != nil {
		return nil, fmt.Errorf("ensure slots exist: %w", err)
	}

	// Get available slots (optimized query with indexes)
	slots, err := uc.slotRepo.GetAvailableSlots(ctx, roomID, date)
	if err != nil {
		return nil, fmt.Errorf("get available slots: %w", err)
	}

	return slots, nil
}

// ensureSlotsExist generates slots for a date if they don't exist
func (uc *SlotUseCase) ensureSlotsExist(ctx context.Context, schedule *entity.Schedule, date time.Time) error {
	// Check if we already have slots for this date
	latestSlot, err := uc.slotRepo.GetLatestSlotDate(ctx, schedule.RoomID)
	if err != nil {
		return fmt.Errorf("get latest slot: %w", err)
	}

	// If latest slot covers the requested date, we're good
	if latestSlot != nil && !date.After(*latestSlot) {
		return nil
	}

	// Generate slots for the requested date
	slots := uc.generateSlotsForDate(schedule, date)
	if len(slots) == 0 {
		return nil
	}

	if err := uc.slotRepo.CreateBatch(ctx, slots); err != nil {
		return fmt.Errorf("create slots: %w", err)
	}

	return nil
}

// GenerateSlotsForSchedule generates slots for the next N days
func (uc *SlotUseCase) GenerateSlotsForSchedule(ctx context.Context, schedule *entity.Schedule, days int) error {
	now := time.Now().UTC()
	var allSlots []*entity.Slot

	for i := 0; i < days; i++ {
		date := now.AddDate(0, 0, i)
		slots := uc.generateSlotsForDate(schedule, date)
		allSlots = append(allSlots, slots...)
	}

	if len(allSlots) == 0 {
		return nil
	}

	if err := uc.slotRepo.CreateBatch(ctx, allSlots); err != nil {
		return fmt.Errorf("create slots batch: %w", err)
	}

	return nil
}

// generateSlotsForDate generates slots for a specific date based on schedule
func (uc *SlotUseCase) generateSlotsForDate(schedule *entity.Schedule, date time.Time) []*entity.Slot {
	// Get day of week (1=Mon, 7=Sun)
	weekday := int(date.Weekday())
	if weekday == 0 {
		weekday = 7 // Sunday
	}

	// Check if this day is in schedule
	isDayScheduled := false
	for _, day := range schedule.DaysOfWeek {
		if day == weekday {
			isDayScheduled = true
			break
		}
	}

	if !isDayScheduled {
		return nil
	}

	// Parse start and end times
	startTime, _ := time.Parse("15:04", schedule.StartTime)
	endTime, _ := time.Parse("15:04", schedule.EndTime)

	// Create slots for this day
	var slots []*entity.Slot

	// Start of day in UTC
	currentStart := time.Date(
		date.Year(), date.Month(), date.Day(),
		startTime.Hour(), startTime.Minute(), 0, 0, time.UTC,
	)

	endOfDay := time.Date(
		date.Year(), date.Month(), date.Day(),
		endTime.Hour(), endTime.Minute(), 0, 0, time.UTC,
	)

	// Generate 30-minute slots
	for currentStart.Before(endOfDay) {
		slotEnd := currentStart.Add(SlotDuration)

		// Don't create slot if it would extend beyond end time
		if slotEnd.After(endOfDay) {
			break
		}

		slot := &entity.Slot{
			ID:     uuid.New(),
			RoomID: schedule.RoomID,
			Start:  currentStart,
			End:    slotEnd,
		}

		slots = append(slots, slot)
		currentStart = slotEnd
	}

	return slots
}
