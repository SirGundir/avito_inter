package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/usecase"
	apperrors "room-booking-service/pkg/errors"
)

func TestScheduleUseCase_CreateSchedule_Success(t *testing.T) {
	ctx := context.Background()
	roomID := uuid.New()

	mockScheduleRepo := new(MockScheduleRepository)
	mockRoomRepo := new(MockRoomRepository)
	mockSlotRepo := new(MockSlotRepositoryForSlotTests)

	mockRoomRepo.On("GetByID", mock.Anything, roomID).Return(&entity.Room{
		ID:   roomID,
		Name: "A",
	}, nil)
	mockScheduleRepo.On("HasSchedule", mock.Anything, roomID).Return(false, nil)
	mockScheduleRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Schedule")).Return(nil)
	mockSlotRepo.On("CreateBatch", mock.Anything, mock.Anything).Return(nil)

	slotUC := usecase.NewSlotUseCase(mockSlotRepo, mockScheduleRepo, mockRoomRepo)
	uc := usecase.NewScheduleUseCase(mockScheduleRepo, mockRoomRepo, slotUC)

	schedule, err := uc.CreateSchedule(ctx, roomID, []int{1, 2, 3, 4, 5}, "09:00", "18:00")

	assert.NoError(t, err)
	assert.NotNil(t, schedule)
	assert.Equal(t, roomID, schedule.RoomID)
	mockRoomRepo.AssertExpectations(t)
	mockScheduleRepo.AssertExpectations(t)
	mockSlotRepo.AssertExpectations(t)
}

func TestScheduleUseCase_CreateSchedule_ValidationErrors(t *testing.T) {
	ctx := context.Background()
	roomID := uuid.New()

	tests := []struct {
		name       string
		days       []int
		startTime  string
		endTime    string
		expectedEr error
	}{
		{
			name:       "invalid days",
			days:       []int{0, 8},
			startTime:  "09:00",
			endTime:    "18:00",
			expectedEr: apperrors.ErrInvalidDaysOfWeek,
		},
		{
			name:       "invalid time format",
			days:       []int{1, 2},
			startTime:  "9am",
			endTime:    "18:00",
			expectedEr: apperrors.ErrInvalidTimeFormat,
		},
		{
			name:       "invalid time range",
			days:       []int{1, 2},
			startTime:  "18:00",
			endTime:    "09:00",
			expectedEr: apperrors.ErrInvalidTimeRange,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockScheduleRepo := new(MockScheduleRepository)
			mockRoomRepo := new(MockRoomRepository)

			mockRoomRepo.On("GetByID", mock.Anything, roomID).Return(&entity.Room{ID: roomID}, nil)
			mockScheduleRepo.On("HasSchedule", mock.Anything, roomID).Return(false, nil)

			uc := usecase.NewScheduleUseCase(mockScheduleRepo, mockRoomRepo, nil)
			schedule, err := uc.CreateSchedule(ctx, roomID, tt.days, tt.startTime, tt.endTime)

			assert.ErrorIs(t, err, tt.expectedEr)
			assert.Nil(t, schedule)
			mockRoomRepo.AssertExpectations(t)
			mockScheduleRepo.AssertExpectations(t)
		})
	}
}

func TestScheduleUseCase_CreateSchedule_AlreadyExists(t *testing.T) {
	ctx := context.Background()
	roomID := uuid.New()

	mockScheduleRepo := new(MockScheduleRepository)
	mockRoomRepo := new(MockRoomRepository)

	mockRoomRepo.On("GetByID", mock.Anything, roomID).Return(&entity.Room{ID: roomID}, nil)
	mockScheduleRepo.On("HasSchedule", mock.Anything, roomID).Return(true, nil)

	uc := usecase.NewScheduleUseCase(mockScheduleRepo, mockRoomRepo, nil)
	schedule, err := uc.CreateSchedule(ctx, roomID, []int{1, 2, 3}, "09:00", "10:00")

	assert.ErrorIs(t, err, apperrors.ErrScheduleExists)
	assert.Nil(t, schedule)
}

func TestScheduleUseCase_GetScheduleByRoomID(t *testing.T) {
	ctx := context.Background()
	roomID := uuid.New()
	expected := &entity.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{1, 3, 5},
		StartTime:  "09:00",
		EndTime:    "18:00",
		CreatedAt:  time.Now().UTC(),
	}

	mockScheduleRepo := new(MockScheduleRepository)
	mockRoomRepo := new(MockRoomRepository)
	mockScheduleRepo.On("GetByRoomID", ctx, roomID).Return(expected, nil)

	uc := usecase.NewScheduleUseCase(mockScheduleRepo, mockRoomRepo, nil)
	got, err := uc.GetScheduleByRoomID(ctx, roomID)

	assert.NoError(t, err)
	assert.Equal(t, expected, got)
	mockScheduleRepo.AssertExpectations(t)
}
