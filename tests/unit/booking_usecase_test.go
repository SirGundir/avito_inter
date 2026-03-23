package usecase_test

import (
	"context"
	"testing"
	"time"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/usecase"
	apperrors "room-booking-service/pkg/errors"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockBookingRepository is a mock of BookingRepository
type MockBookingRepository struct {
	mock.Mock
}

func (m *MockBookingRepository) Create(ctx context.Context, booking *entity.Booking) error {
	args := m.Called(ctx, booking)
	return args.Error(0)
}

func (m *MockBookingRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Booking, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Booking), args.Error(1)
}

func (m *MockBookingRepository) GetBySlotID(ctx context.Context, slotID uuid.UUID) (*entity.Booking, error) {
	args := m.Called(ctx, slotID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Booking), args.Error(1)
}

func (m *MockBookingRepository) GetUserBookings(ctx context.Context, userID uuid.UUID, futureOnly bool) ([]*entity.Booking, error) {
	args := m.Called(ctx, userID, futureOnly)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Booking), args.Error(1)
}

func (m *MockBookingRepository) ListAll(ctx context.Context, page, pageSize int) ([]*entity.Booking, int, error) {
	args := m.Called(ctx, page, pageSize)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*entity.Booking), args.Int(1), args.Error(2)
}

func (m *MockBookingRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status entity.BookingStatus) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockBookingRepository) UpdateConferenceLink(ctx context.Context, id uuid.UUID, conferenceLink string) error {
	args := m.Called(ctx, id, conferenceLink)
	return args.Error(0)
}

func (m *MockBookingRepository) IsSlotBooked(ctx context.Context, slotID uuid.UUID) (bool, error) {
	args := m.Called(ctx, slotID)
	return args.Bool(0), args.Error(1)
}

type MockConferenceService struct {
	mock.Mock
}

func (m *MockConferenceService) CreateConferenceLink(ctx context.Context, bookingID, slotID, userID uuid.UUID) (string, error) {
	args := m.Called(ctx, bookingID, slotID, userID)
	return args.String(0), args.Error(1)
}

// MockSlotRepository is a mock of SlotRepository
type MockSlotRepository struct {
	mock.Mock
}

func (m *MockSlotRepository) Create(ctx context.Context, slot *entity.Slot) error {
	args := m.Called(ctx, slot)
	return args.Error(0)
}

func (m *MockSlotRepository) CreateBatch(ctx context.Context, slots []*entity.Slot) error {
	args := m.Called(ctx, slots)
	return args.Error(0)
}

func (m *MockSlotRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Slot, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Slot), args.Error(1)
}

func (m *MockSlotRepository) GetAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*entity.Slot, error) {
	args := m.Called(ctx, roomID, date)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Slot), args.Error(1)
}

func (m *MockSlotRepository) GetLatestSlotDate(ctx context.Context, roomID uuid.UUID) (*time.Time, error) {
	args := m.Called(ctx, roomID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*time.Time), args.Error(1)
}

// MockTransactionManager is a mock of TransactionManager
type MockTransactionManager struct {
	mock.Mock
}

func (m *MockTransactionManager) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func TestCancelBooking_Success(t *testing.T) {
	// Arrange
	ctx := context.Background()
	bookingID := uuid.New()
	userID := uuid.New()

	mockBookingRepo := new(MockBookingRepository)
	mockSlotRepo := new(MockSlotRepository)
	mockTxManager := new(MockTransactionManager)

	existingBooking := &entity.Booking{
		ID:     bookingID,
		UserID: userID,
		Status: entity.BookingStatusActive,
	}

	mockBookingRepo.On("GetByID", ctx, bookingID).Return(existingBooking, nil)
	mockBookingRepo.On("UpdateStatus", ctx, bookingID, entity.BookingStatusCancelled).Return(nil)

	uc := usecase.NewBookingUseCase(mockBookingRepo, mockSlotRepo, mockTxManager, nil)

	// Act
	result, err := uc.CancelBooking(ctx, bookingID, userID)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, entity.BookingStatusCancelled, result.Status)
	mockBookingRepo.AssertExpectations(t)
}

func TestCancelBooking_NotOwner(t *testing.T) {
	// Arrange
	ctx := context.Background()
	bookingID := uuid.New()
	userID := uuid.New()
	differentUserID := uuid.New()

	mockBookingRepo := new(MockBookingRepository)
	mockSlotRepo := new(MockSlotRepository)
	mockTxManager := new(MockTransactionManager)

	existingBooking := &entity.Booking{
		ID:     bookingID,
		UserID: differentUserID, // Different user owns this booking
		Status: entity.BookingStatusActive,
	}

	mockBookingRepo.On("GetByID", ctx, bookingID).Return(existingBooking, nil)

	uc := usecase.NewBookingUseCase(mockBookingRepo, mockSlotRepo, mockTxManager, nil)

	// Act
	result, err := uc.CancelBooking(ctx, bookingID, userID)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, apperrors.ErrNotOwner)
	mockBookingRepo.AssertExpectations(t)
}

func TestCancelBooking_Idempotent(t *testing.T) {
	// Arrange
	ctx := context.Background()
	bookingID := uuid.New()
	userID := uuid.New()

	mockBookingRepo := new(MockBookingRepository)
	mockSlotRepo := new(MockSlotRepository)
	mockTxManager := new(MockTransactionManager)

	alreadyCancelledBooking := &entity.Booking{
		ID:     bookingID,
		UserID: userID,
		Status: entity.BookingStatusCancelled, // Already cancelled
	}

	mockBookingRepo.On("GetByID", ctx, bookingID).Return(alreadyCancelledBooking, nil)

	uc := usecase.NewBookingUseCase(mockBookingRepo, mockSlotRepo, mockTxManager, nil)

	// Act
	result, err := uc.CancelBooking(ctx, bookingID, userID)

	// Assert
	assert.NoError(t, err) // Should not error on idempotent cancellation
	assert.NotNil(t, result)
	assert.Equal(t, entity.BookingStatusCancelled, result.Status)
	mockBookingRepo.AssertExpectations(t)
}
