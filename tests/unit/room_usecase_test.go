package usecase_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/usecase"
	"room-booking-service/pkg/errors"
)

// MockRoomRepository is a mock of RoomRepository
type MockRoomRepository struct {
	mock.Mock
}

func (m *MockRoomRepository) Create(ctx context.Context, room *entity.Room) error {
	args := m.Called(ctx, room)
	return args.Error(0)
}

func (m *MockRoomRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Room, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Room), args.Error(1)
}

func (m *MockRoomRepository) List(ctx context.Context) ([]*entity.Room, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Room), args.Error(1)
}

func TestRoomUseCase_CreateRoom(t *testing.T) {
	tests := []struct {
		name          string
		roomName      string
		description   *string
		capacity      *int
		mockSetup     func(*MockRoomRepository)
		expectedError error
	}{
		{
			name:     "successful room creation",
			roomName: "Conference Room A",
			description: func() *string {
				s := "Main conference room"
				return &s
			}(),
			capacity: func() *int {
				c := 20
				return &c
			}(),
			mockSetup: func(m *MockRoomRepository) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*entity.Room")).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:     "empty name not allowed",
			roomName: "",
			mockSetup: func(m *MockRoomRepository) {
				// No mock needed - validation fails before repository call
			},
			expectedError: errors.ErrInvalidRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRoomRepository)
			tt.mockSetup(mockRepo)

			uc := usecase.NewRoomUseCase(mockRepo)

			room, err := uc.CreateRoom(context.Background(), tt.roomName, tt.description, tt.capacity)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
				assert.Nil(t, room)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, room)
				assert.Equal(t, tt.roomName, room.Name)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestRoomUseCase_GetRoom(t *testing.T) {
	roomID := uuid.New()

	tests := []struct {
		name          string
		roomID        uuid.UUID
		mockSetup     func(*MockRoomRepository)
		expectedError error
	}{
		{
			name:   "successful get room",
			roomID: roomID,
			mockSetup: func(m *MockRoomRepository) {
				room := &entity.Room{
					ID:   roomID,
					Name: "Test Room",
				}
				m.On("GetByID", mock.Anything, roomID).Return(room, nil)
			},
			expectedError: nil,
		},
		{
			name:   "room not found",
			roomID: uuid.New(),
			mockSetup: func(m *MockRoomRepository) {
				m.On("GetByID", mock.Anything, mock.Anything).Return(nil, errors.ErrRoomNotFound)
			},
			expectedError: errors.ErrRoomNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRoomRepository)
			tt.mockSetup(mockRepo)

			uc := usecase.NewRoomUseCase(mockRepo)

			room, err := uc.GetRoom(context.Background(), tt.roomID)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
				assert.Nil(t, room)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, room)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestRoomUseCase_ListRooms(t *testing.T) {
	tests := []struct {
		name          string
		mockSetup     func(*MockRoomRepository)
		expectedCount int
		expectedError error
	}{
		{
			name: "successful list rooms",
			mockSetup: func(m *MockRoomRepository) {
				rooms := []*entity.Room{
					{ID: uuid.New(), Name: "Room 1"},
					{ID: uuid.New(), Name: "Room 2"},
					{ID: uuid.New(), Name: "Room 3"},
				}
				m.On("List", mock.Anything).Return(rooms, nil)
			},
			expectedCount: 3,
			expectedError: nil,
		},
		{
			name: "empty list",
			mockSetup: func(m *MockRoomRepository) {
				m.On("List", mock.Anything).Return([]*entity.Room{}, nil)
			},
			expectedCount: 0,
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRoomRepository)
			tt.mockSetup(mockRepo)

			uc := usecase.NewRoomUseCase(mockRepo)

			rooms, err := uc.ListRooms(context.Background())

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
				assert.Len(t, rooms, tt.expectedCount)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
