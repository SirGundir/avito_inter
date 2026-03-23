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

func TestCreateBooking_Success(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	slotID := uuid.New()
	now := time.Now().UTC()

	mockBookingRepo := new(MockBookingRepository)
	mockSlotRepo := new(MockSlotRepository)
	mockTxManager := new(MockTransactionManager)

	mockSlotRepo.On("GetByID", ctx, slotID).Return(&entity.Slot{
		ID:     slotID,
		RoomID: uuid.New(),
		Start:  now.Add(1 * time.Hour),
		End:    now.Add(90 * time.Minute),
	}, nil)
	mockBookingRepo.On("IsSlotBooked", ctx, slotID).Return(false, nil)
	mockBookingRepo.On("Create", ctx, mock.AnythingOfType("*entity.Booking")).Return(nil)

	uc := usecase.NewBookingUseCase(mockBookingRepo, mockSlotRepo, mockTxManager, nil)
	booking, err := uc.CreateBooking(ctx, userID, slotID, false)

	assert.NoError(t, err)
	assert.NotNil(t, booking)
	assert.Equal(t, userID, booking.UserID)
	assert.Equal(t, slotID, booking.SlotID)
	assert.Equal(t, entity.BookingStatusActive, booking.Status)
	mockSlotRepo.AssertExpectations(t)
	mockBookingRepo.AssertExpectations(t)
}

func TestCreateBooking_SlotInPast(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	slotID := uuid.New()

	mockBookingRepo := new(MockBookingRepository)
	mockSlotRepo := new(MockSlotRepository)
	mockTxManager := new(MockTransactionManager)

	mockSlotRepo.On("GetByID", ctx, slotID).Return(&entity.Slot{
		ID:    slotID,
		Start: time.Now().UTC().Add(-30 * time.Minute),
		End:   time.Now().UTC().Add(-1 * time.Minute),
	}, nil)

	uc := usecase.NewBookingUseCase(mockBookingRepo, mockSlotRepo, mockTxManager, nil)
	booking, err := uc.CreateBooking(ctx, userID, slotID, false)

	assert.ErrorIs(t, err, apperrors.ErrSlotInPast)
	assert.Nil(t, booking)
	mockSlotRepo.AssertExpectations(t)
}

func TestCreateBooking_AlreadyBooked(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	slotID := uuid.New()

	mockBookingRepo := new(MockBookingRepository)
	mockSlotRepo := new(MockSlotRepository)
	mockTxManager := new(MockTransactionManager)

	mockSlotRepo.On("GetByID", ctx, slotID).Return(&entity.Slot{
		ID:    slotID,
		Start: time.Now().UTC().Add(1 * time.Hour),
		End:   time.Now().UTC().Add(2 * time.Hour),
	}, nil)
	mockBookingRepo.On("IsSlotBooked", ctx, slotID).Return(true, nil)

	uc := usecase.NewBookingUseCase(mockBookingRepo, mockSlotRepo, mockTxManager, nil)
	booking, err := uc.CreateBooking(ctx, userID, slotID, false)

	assert.ErrorIs(t, err, apperrors.ErrSlotAlreadyBooked)
	assert.Nil(t, booking)
	mockSlotRepo.AssertExpectations(t)
	mockBookingRepo.AssertExpectations(t)
}

func TestGetUserBookings_Success(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	mockBookingRepo := new(MockBookingRepository)
	mockSlotRepo := new(MockSlotRepository)
	mockTxManager := new(MockTransactionManager)

	expected := []*entity.Booking{
		{ID: uuid.New(), UserID: userID},
		{ID: uuid.New(), UserID: userID},
	}
	mockBookingRepo.On("GetUserBookings", ctx, userID, true).Return(expected, nil)

	uc := usecase.NewBookingUseCase(mockBookingRepo, mockSlotRepo, mockTxManager, nil)
	bookings, err := uc.GetUserBookings(ctx, userID, true)

	assert.NoError(t, err)
	assert.Len(t, bookings, 2)
	mockBookingRepo.AssertExpectations(t)
}

func TestListAllBookings_NormalizesPagination(t *testing.T) {
	ctx := context.Background()

	mockBookingRepo := new(MockBookingRepository)
	mockSlotRepo := new(MockSlotRepository)
	mockTxManager := new(MockTransactionManager)

	expected := []*entity.Booking{{ID: uuid.New()}, {ID: uuid.New()}}
	mockBookingRepo.On("ListAll", ctx, 1, 20).Return(expected, 2, nil)

	uc := usecase.NewBookingUseCase(mockBookingRepo, mockSlotRepo, mockTxManager, nil)
	bookings, total, err := uc.ListAllBookings(ctx, 0, 999)

	assert.NoError(t, err)
	assert.Equal(t, 2, total)
	assert.Len(t, bookings, 2)
	mockBookingRepo.AssertExpectations(t)
}

func TestCreateBooking_WithConferenceLink_Success(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	slotID := uuid.New()
	now := time.Now().UTC()

	mockBookingRepo := new(MockBookingRepository)
	mockSlotRepo := new(MockSlotRepository)
	mockTxManager := new(MockTransactionManager)
	mockConfSvc := new(MockConferenceService)

	mockSlotRepo.On("GetByID", ctx, slotID).Return(&entity.Slot{
		ID:     slotID,
		RoomID: uuid.New(),
		Start:  now.Add(1 * time.Hour),
		End:    now.Add(90 * time.Minute),
	}, nil)
	mockBookingRepo.On("IsSlotBooked", ctx, slotID).Return(false, nil)
	mockBookingRepo.On("Create", ctx, mock.AnythingOfType("*entity.Booking")).Return(nil)
	mockConfSvc.On("CreateConferenceLink", ctx, mock.AnythingOfType("uuid.UUID"), slotID, userID).
		Return("https://meet.mock/test-link", nil)
	mockBookingRepo.On("UpdateConferenceLink", ctx, mock.AnythingOfType("uuid.UUID"), "https://meet.mock/test-link").
		Return(nil)

	uc := usecase.NewBookingUseCase(mockBookingRepo, mockSlotRepo, mockTxManager, mockConfSvc)
	booking, err := uc.CreateBooking(ctx, userID, slotID, true)

	assert.NoError(t, err)
	assert.NotNil(t, booking)
	assert.NotNil(t, booking.ConferenceLink)
	assert.Equal(t, "https://meet.mock/test-link", *booking.ConferenceLink)
	mockSlotRepo.AssertExpectations(t)
	mockBookingRepo.AssertExpectations(t)
	mockConfSvc.AssertExpectations(t)
}

func TestCreateBooking_WithConferenceLink_ServiceFailure_DoesNotFailBooking(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	slotID := uuid.New()
	now := time.Now().UTC()

	mockBookingRepo := new(MockBookingRepository)
	mockSlotRepo := new(MockSlotRepository)
	mockTxManager := new(MockTransactionManager)
	mockConfSvc := new(MockConferenceService)

	mockSlotRepo.On("GetByID", ctx, slotID).Return(&entity.Slot{
		ID:     slotID,
		RoomID: uuid.New(),
		Start:  now.Add(1 * time.Hour),
		End:    now.Add(90 * time.Minute),
	}, nil)
	mockBookingRepo.On("IsSlotBooked", ctx, slotID).Return(false, nil)
	mockBookingRepo.On("Create", ctx, mock.AnythingOfType("*entity.Booking")).Return(nil)
	mockConfSvc.On("CreateConferenceLink", ctx, mock.AnythingOfType("uuid.UUID"), slotID, userID).
		Return("", assert.AnError)

	uc := usecase.NewBookingUseCase(mockBookingRepo, mockSlotRepo, mockTxManager, mockConfSvc)
	booking, err := uc.CreateBooking(ctx, userID, slotID, true)

	assert.NoError(t, err)
	assert.NotNil(t, booking)
	assert.Nil(t, booking.ConferenceLink)
	mockSlotRepo.AssertExpectations(t)
	mockBookingRepo.AssertExpectations(t)
	mockConfSvc.AssertExpectations(t)
}
