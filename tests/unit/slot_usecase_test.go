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
	"room-booking-service/pkg/errors"
)

// MockSlotRepositoryForSlotTests is a mock of SlotRepository.
type MockSlotRepositoryForSlotTests struct {
	mock.Mock
}

func (m *MockSlotRepositoryForSlotTests) Create(ctx context.Context, slot *entity.Slot) error {
	args := m.Called(ctx, slot)
	return args.Error(0)
}

func (m *MockSlotRepositoryForSlotTests) CreateBatch(ctx context.Context, slots []*entity.Slot) error {
	args := m.Called(ctx, slots)
	return args.Error(0)
}

func (m *MockSlotRepositoryForSlotTests) GetByID(ctx context.Context, id uuid.UUID) (*entity.Slot, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Slot), args.Error(1)
}

func (m *MockSlotRepositoryForSlotTests) GetAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*entity.Slot, error) {
	args := m.Called(ctx, roomID, date)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Slot), args.Error(1)
}

func (m *MockSlotRepositoryForSlotTests) GetLatestSlotDate(ctx context.Context, roomID uuid.UUID) (*time.Time, error) {
	args := m.Called(ctx, roomID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*time.Time), args.Error(1)
}

// MockScheduleRepository for slot tests
type MockScheduleRepository struct {
	mock.Mock
}

func (m *MockScheduleRepository) Create(ctx context.Context, schedule *entity.Schedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockScheduleRepository) GetByRoomID(ctx context.Context, roomID uuid.UUID) (*entity.Schedule, error) {
	args := m.Called(ctx, roomID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Schedule), args.Error(1)
}

func (m *MockScheduleRepository) HasSchedule(ctx context.Context, roomID uuid.UUID) (bool, error) {
	args := m.Called(ctx, roomID)
	return args.Bool(0), args.Error(1)
}

func TestSlotUseCase_GetAvailableSlots(t *testing.T) {
	roomID := uuid.New()
	tomorrow := time.Now().UTC().AddDate(0, 0, 1)

	tests := []struct {
		name           string
		roomID         uuid.UUID
		date           time.Time
		mockRoomSetup  func(*MockRoomRepository)
		mockSchedSetup func(*MockScheduleRepository)
		mockSlotSetup  func(*MockSlotRepositoryForSlotTests)
		expectedCount  int
		expectedError  error
	}{
		{
			name:   "successful get available slots",
			roomID: roomID,
			date:   tomorrow,
			mockRoomSetup: func(m *MockRoomRepository) {
				room := &entity.Room{ID: roomID, Name: "Test Room"}
				m.On("GetByID", mock.Anything, roomID).Return(room, nil)
			},
			mockSchedSetup: func(m *MockScheduleRepository) {
				m.On("HasSchedule", mock.Anything, roomID).Return(true, nil)
				schedule := &entity.Schedule{
					ID:         uuid.New(),
					RoomID:     roomID,
					DaysOfWeek: []int{1, 2, 3, 4, 5}, // Mon-Fri
					StartTime:  "09:00",
					EndTime:    "17:00",
				}
				m.On("GetByRoomID", mock.Anything, roomID).Return(schedule, nil)
			},
			mockSlotSetup: func(m *MockSlotRepositoryForSlotTests) {
				latestDate := tomorrow.AddDate(0, 0, 7)
				m.On("GetLatestSlotDate", mock.Anything, roomID).Return(&latestDate, nil)

				slots := []*entity.Slot{
					{ID: uuid.New(), RoomID: roomID, Start: tomorrow.Add(9 * time.Hour), End: tomorrow.Add(9*time.Hour + 30*time.Minute)},
					{ID: uuid.New(), RoomID: roomID, Start: tomorrow.Add(10 * time.Hour), End: tomorrow.Add(10*time.Hour + 30*time.Minute)},
				}
				m.On("GetAvailableSlots", mock.Anything, roomID, mock.Anything).Return(slots, nil)
			},
			expectedCount: 2,
			expectedError: nil,
		},
		{
			name:   "room not found",
			roomID: uuid.New(),
			date:   tomorrow,
			mockRoomSetup: func(m *MockRoomRepository) {
				m.On("GetByID", mock.Anything, mock.Anything).Return(nil, errors.ErrRoomNotFound)
			},
			mockSchedSetup: func(m *MockScheduleRepository) {},
			mockSlotSetup:  func(m *MockSlotRepositoryForSlotTests) {},
			expectedCount:  0,
			expectedError:  errors.ErrRoomNotFound,
		},
		{
			name:   "no schedule - return empty",
			roomID: roomID,
			date:   tomorrow,
			mockRoomSetup: func(m *MockRoomRepository) {
				room := &entity.Room{ID: roomID, Name: "Test Room"}
				m.On("GetByID", mock.Anything, roomID).Return(room, nil)
			},
			mockSchedSetup: func(m *MockScheduleRepository) {
				m.On("HasSchedule", mock.Anything, roomID).Return(false, nil)
			},
			mockSlotSetup: func(m *MockSlotRepositoryForSlotTests) {},
			expectedCount: 0,
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRoomRepo := new(MockRoomRepository)
			mockSchedRepo := new(MockScheduleRepository)
			mockSlotRepo := new(MockSlotRepositoryForSlotTests)

			tt.mockRoomSetup(mockRoomRepo)
			tt.mockSchedSetup(mockSchedRepo)
			tt.mockSlotSetup(mockSlotRepo)

			uc := usecase.NewSlotUseCase(mockSlotRepo, mockSchedRepo, mockRoomRepo)

			slots, err := uc.GetAvailableSlots(context.Background(), tt.roomID, tt.date)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
				assert.Len(t, slots, tt.expectedCount)
			}

			mockRoomRepo.AssertExpectations(t)
			mockSchedRepo.AssertExpectations(t)
			mockSlotRepo.AssertExpectations(t)
		})
	}
}

func TestSlotUseCase_GenerateSlotsForSchedule(t *testing.T) {
	schedule := &entity.Schedule{
		ID:         uuid.New(),
		RoomID:     uuid.New(),
		DaysOfWeek: []int{1, 2, 3, 4, 5}, // Mon-Fri
		StartTime:  "09:00",
		EndTime:    "12:00", // 3 hours = 6 slots of 30 min each
	}

	mockSlotRepo := new(MockSlotRepositoryForSlotTests)
	mockSlotRepo.On("CreateBatch", mock.Anything, mock.MatchedBy(func(slots []*entity.Slot) bool {
		// Should generate slots for 7 days * weekdays in range
		// For Mon-Fri schedule, expect slots only for weekdays
		return len(slots) > 0
	})).Return(nil)

	mockSchedRepo := new(MockScheduleRepository)
	mockRoomRepo := new(MockRoomRepository)

	uc := usecase.NewSlotUseCase(mockSlotRepo, mockSchedRepo, mockRoomRepo)

	err := uc.GenerateSlotsForSchedule(context.Background(), schedule, 7)

	assert.NoError(t, err)
	mockSlotRepo.AssertExpectations(t)
}

func TestSlotUseCase_GetAvailableSlots_CreateBatchError(t *testing.T) {
	roomID := uuid.New()
	targetDate := time.Now().UTC().AddDate(0, 0, 2)

	mockRoomRepo := new(MockRoomRepository)
	mockSchedRepo := new(MockScheduleRepository)
	mockSlotRepo := new(MockSlotRepositoryForSlotTests)

	mockRoomRepo.On("GetByID", mock.Anything, roomID).Return(&entity.Room{ID: roomID, Name: "R"}, nil)
	mockSchedRepo.On("HasSchedule", mock.Anything, roomID).Return(true, nil)
	mockSchedRepo.On("GetByRoomID", mock.Anything, roomID).Return(&entity.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}, nil)
	mockSlotRepo.On("GetLatestSlotDate", mock.Anything, roomID).Return(nil, nil)
	mockSlotRepo.On("CreateBatch", mock.Anything, mock.Anything).Return(assert.AnError)

	uc := usecase.NewSlotUseCase(mockSlotRepo, mockSchedRepo, mockRoomRepo)
	slots, err := uc.GetAvailableSlots(context.Background(), roomID, targetDate)

	assert.Error(t, err)
	assert.Nil(t, slots)
}
