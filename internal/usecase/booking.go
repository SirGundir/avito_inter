package usecase

import (
	"context"
	"fmt"
	"time"

	"room-booking-service/internal/entity"
	apperrors "room-booking-service/pkg/errors"

	"github.com/google/uuid"
)

// BookingUseCase handles booking business logic
type BookingUseCase struct {
	bookingRepo BookingRepository
	slotRepo    SlotRepository
	txManager   TransactionManager
	confSvc     ConferenceService
}

// NewBookingUseCase creates a new booking use case
func NewBookingUseCase(
	bookingRepo BookingRepository,
	slotRepo SlotRepository,
	txManager TransactionManager,
	confSvc ConferenceService,
) *BookingUseCase {
	return &BookingUseCase{
		bookingRepo: bookingRepo,
		slotRepo:    slotRepo,
		txManager:   txManager,
		confSvc:     confSvc,
	}
}

// CreateBooking creates a new booking with transaction support
func (uc *BookingUseCase) CreateBooking(
	ctx context.Context,
	userID uuid.UUID,
	slotID uuid.UUID,
	createConferenceLink bool,
) (*entity.Booking, error) {
	var booking *entity.Booking

	// Use transaction to ensure atomicity
	err := uc.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		// Get slot to verify it exists and check if it's in the past
		slot, err := uc.slotRepo.GetByID(txCtx, slotID)
		if err != nil {
			return err
		}

		// Check if slot is in the past
		if slot.Start.Before(time.Now().UTC()) {
			return apperrors.ErrSlotInPast
		}

		// Check if slot is already booked
		isBooked, err := uc.bookingRepo.IsSlotBooked(txCtx, slotID)
		if err != nil {
			return fmt.Errorf("check slot booked: %w", err)
		}
		if isBooked {
			return apperrors.ErrSlotAlreadyBooked
		}

		// Create booking
		booking = &entity.Booking{
			ID:             uuid.New(),
			SlotID:         slotID,
			UserID:         userID,
			Status:         entity.BookingStatusActive,
			ConferenceLink: nil,
			CreatedAt:      time.Now().UTC(),
		}

		if err := uc.bookingRepo.Create(txCtx, booking); err != nil {
			return fmt.Errorf("create booking: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	if createConferenceLink && uc.confSvc != nil {
		link, linkErr := uc.confSvc.CreateConferenceLink(ctx, booking.ID, slotID, userID)
		if linkErr != nil {
			// Conference link is optional; booking remains successful without it.
			fmt.Printf("warning: failed to create conference link for booking %s: %v\n", booking.ID, linkErr)
			return booking, nil
		}

		if err := uc.bookingRepo.UpdateConferenceLink(ctx, booking.ID, link); err != nil {
			// Persisting conference link failure should not roll back a successful booking.
			fmt.Printf("warning: failed to save conference link for booking %s: %v\n", booking.ID, err)
			return booking, nil
		}

		booking.ConferenceLink = &link
	}

	return booking, nil
}

// CancelBooking cancels a booking (idempotent operation)
func (uc *BookingUseCase) CancelBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) (*entity.Booking, error) {
	// Get booking
	booking, err := uc.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	// Check ownership
	if booking.UserID != userID {
		return nil, apperrors.ErrNotOwner
	}

	// If already cancelled, return current state (idempotent)
	if booking.Status == entity.BookingStatusCancelled {
		return booking, nil
	}

	// Update status to cancelled
	if err := uc.bookingRepo.UpdateStatus(ctx, bookingID, entity.BookingStatusCancelled); err != nil {
		return nil, fmt.Errorf("update booking status: %w", err)
	}

	// Update booking object
	booking.Status = entity.BookingStatusCancelled

	return booking, nil
}

// GetUserBookings retrieves all bookings for a user
func (uc *BookingUseCase) GetUserBookings(ctx context.Context, userID uuid.UUID, futureOnly bool) ([]*entity.Booking, error) {
	bookings, err := uc.bookingRepo.GetUserBookings(ctx, userID, futureOnly)
	if err != nil {
		return nil, fmt.Errorf("get user bookings: %w", err)
	}

	return bookings, nil
}

// ListAllBookings retrieves all bookings with pagination
func (uc *BookingUseCase) ListAllBookings(ctx context.Context, page, pageSize int) ([]*entity.Booking, int, error) {
	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	bookings, total, err := uc.bookingRepo.ListAll(ctx, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list bookings: %w", err)
	}

	return bookings, total, nil
}
