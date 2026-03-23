package integration_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/repository/postgres"
	"room-booking-service/internal/usecase"
	apperrors "room-booking-service/pkg/errors"
)

var testDB *sqlx.DB

func TestMain(m *testing.M) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("TEST_DB_HOST", "localhost"),
		getEnv("TEST_DB_PORT", "5433"),
		getEnv("TEST_DB_USER", "postgres"),
		getEnv("TEST_DB_PASSWORD", "postgres"),
		getEnv("TEST_DB_NAME", "room_booking_test"),
	)

	var err error
	testDB, err = sqlx.Connect("postgres", dsn)
	if err != nil {
		fmt.Printf("Failed to connect to test DB: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		_ = testDB.Close()
	}()

	if err := runMigrations(testDB); err != nil {
		fmt.Printf("Failed to run migrations: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()
	os.Exit(code)
}

func runMigrations(db *sqlx.DB) error {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		return fmt.Errorf("resolve test file path")
	}
	projectRoot := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))

	migrations := []string{
		filepath.Join(projectRoot, "migrations", "001_init.sql"),
		filepath.Join(projectRoot, "migrations", "002_seed_test_users.sql"),
	}

	for _, migration := range migrations {
		content, err := os.ReadFile(migration)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", migration, err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			return fmt.Errorf("execute migration %s: %w", migration, err)
		}
	}

	return nil
}

func cleanupDatabase(t *testing.T) {
	// Keep seeded users so /dummyLogin-fixed IDs remain valid across suites.
	tables := []string{"bookings", "slots", "schedules", "rooms"}
	for _, table := range tables {
		_, err := testDB.Exec(fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", table))
		require.NoError(t, err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func nextWeekdayDate(now time.Time) time.Time {
	d := now.AddDate(0, 0, 1)
	for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		d = d.AddDate(0, 0, 1)
	}
	return d
}

func TestIntegration_BookingFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	cleanupDatabase(t)
	ctx := context.Background()

	userRepo := postgres.NewUserRepository(testDB)
	roomRepo := postgres.NewRoomRepository(testDB)
	scheduleRepo := postgres.NewScheduleRepository(testDB)
	slotRepo := postgres.NewSlotRepository(testDB)
	bookingRepo := postgres.NewBookingRepository(testDB)
	txManager := postgres.NewTxManager(testDB)

	roomUC := usecase.NewRoomUseCase(roomRepo)
	slotUC := usecase.NewSlotUseCase(slotRepo, scheduleRepo, roomRepo)
	scheduleUC := usecase.NewScheduleUseCase(scheduleRepo, roomRepo, slotUC)
	bookingUC := usecase.NewBookingUseCase(bookingRepo, slotRepo, txManager, nil)

	room, err := roomUC.CreateRoom(ctx, "Integration room", nil, nil)
	require.NoError(t, err)

	_, err = scheduleUC.CreateSchedule(ctx, room.ID, []int{1, 2, 3, 4, 5}, "09:00", "17:00")
	require.NoError(t, err)

	targetDate := nextWeekdayDate(time.Now().UTC())
	slots, err := slotUC.GetAvailableSlots(ctx, room.ID, targetDate)
	require.NoError(t, err)
	require.NotEmpty(t, slots)

	userID := uuid.New()
	email := fmt.Sprintf("integration-user-%s@test.com", userID.String())
	require.NoError(t, userRepo.Create(ctx, &entity.User{
		ID:        userID,
		Email:     email,
		Password:  "hashed",
		Role:      entity.RoleUser,
		CreatedAt: time.Now().UTC(),
	}))

	booking, err := bookingUC.CreateBooking(ctx, userID, slots[0].ID, false)
	require.NoError(t, err)
	assert.Equal(t, entity.BookingStatusActive, booking.Status)

	_, err = bookingUC.CreateBooking(ctx, userID, slots[0].ID, false)
	assert.ErrorIs(t, err, apperrors.ErrSlotAlreadyBooked)

	cancelled, err := bookingUC.CancelBooking(ctx, booking.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, entity.BookingStatusCancelled, cancelled.Status)

	cancelledAgain, err := bookingUC.CancelBooking(ctx, booking.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, entity.BookingStatusCancelled, cancelledAgain.Status)
}
