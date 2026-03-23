package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"room-booking-service/internal/delivery/http/handler"
	"room-booking-service/internal/delivery/http/middleware"
	"room-booking-service/internal/integration/conference"
	"room-booking-service/internal/repository/postgres"
	"room-booking-service/internal/usecase"
	"room-booking-service/pkg/config"
	"room-booking-service/pkg/jwt"
)

//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.4 init -g cmd/api/main.go -o docs/swagger --parseDependency --parseInternal

// @title Room Booking Service API
// @version 1.0
// @description Service for booking meeting rooms with JWT auth and role-based access.
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	db, err := sqlx.Connect("postgres", cfg.Database.DSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("Failed to close DB connection: %v", err)
		}
	}()

	// Run migrations
	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize JWT service
	jwtSvc := jwt.NewService(cfg.JWT.Secret)

	// Initialize repositories
	userRepo := postgres.NewUserRepository(db)
	roomRepo := postgres.NewRoomRepository(db)
	scheduleRepo := postgres.NewScheduleRepository(db)
	slotRepo := postgres.NewSlotRepository(db)
	bookingRepo := postgres.NewBookingRepository(db)
	txManager := postgres.NewTxManager(db)

	// Initialize use cases
	slotUseCase := usecase.NewSlotUseCase(slotRepo, scheduleRepo, roomRepo)
	scheduleUseCase := usecase.NewScheduleUseCase(scheduleRepo, roomRepo, slotUseCase)

	authUseCase := usecase.NewAuthUseCase(userRepo, jwtSvc)
	roomUseCase := usecase.NewRoomUseCase(roomRepo)
	confSvc := conference.NewClient(
		cfg.Conference.BaseURL,
		time.Duration(cfg.Conference.TimeoutMS)*time.Millisecond,
	)
	bookingUseCase := usecase.NewBookingUseCase(bookingRepo, slotRepo, txManager, confSvc)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authUseCase)
	roomHandler := handler.NewRoomHandler(roomUseCase)
	scheduleHandler := handler.NewScheduleHandler(scheduleUseCase)
	slotHandler := handler.NewSlotHandler(slotUseCase)
	bookingHandler := handler.NewBookingHandler(bookingUseCase)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtSvc)

	// Setup router
	r := mux.NewRouter()

	// Health check endpoint
	r.HandleFunc("/_info", handler.InfoHandler).Methods("GET")

	// Swagger documentation
	r.HandleFunc("/swagger", handler.SwaggerUIHandler).Methods("GET")
	r.HandleFunc("/api.yaml", handler.SwaggerSpecHandler).Methods("GET")

	// Auth routes (no authentication required)
	r.HandleFunc("/register", authHandler.Register).Methods("POST")
	r.HandleFunc("/login", authHandler.Login).Methods("POST")
	r.HandleFunc("/dummyLogin", authHandler.DummyLogin).Methods("POST")

	// Protected routes (require authentication)
	protected := r.PathPrefix("/").Subrouter()
	protected.Use(authMiddleware.Authenticate)

	// Room routes
	adminRooms := protected.PathPrefix("/rooms").Subrouter()
	adminRooms.Use(func(next http.Handler) http.Handler {
		return authMiddleware.RequireRole("admin", next)
	})
	adminRooms.HandleFunc("/create", roomHandler.CreateRoom).Methods("POST")

	protected.HandleFunc("/rooms/list", roomHandler.ListRooms).Methods("GET")

	// Schedule routes (admin only) - matches /rooms/{roomId}/schedule/create
	protected.Handle("/rooms/{roomId}/schedule/create", authMiddleware.RequireRole("admin",
		http.HandlerFunc(scheduleHandler.CreateSchedule))).Methods("POST")

	// Slot routes (available to all authenticated users) - matches /rooms/{roomId}/slots/list
	protected.HandleFunc("/rooms/{roomId}/slots/list", slotHandler.GetAvailableSlots).Methods("GET")

	// Booking routes
	userBookings := protected.PathPrefix("/bookings").Subrouter()
	userBookings.Use(func(next http.Handler) http.Handler {
		return authMiddleware.RequireRole("user", next)
	})
	userBookings.HandleFunc("/create", bookingHandler.CreateBooking).Methods("POST")
	userBookings.HandleFunc("/my", bookingHandler.GetMyBookings).Methods("GET")
	userBookings.HandleFunc("/{bookingId}/cancel", bookingHandler.CancelBooking).Methods("POST")

	adminBookings := protected.PathPrefix("/bookings").Subrouter()
	adminBookings.Use(func(next http.Handler) http.Handler {
		return authMiddleware.RequireRole("admin", next)
	})
	adminBookings.HandleFunc("/list", bookingHandler.ListAllBookings).Methods("GET")

	// Start server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting server on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// runMigrations runs database migrations
func runMigrations(db *sqlx.DB) error {
	// Track applied migrations so restarts don't re-run the same SQL files.
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			name TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`); err != nil {
		return fmt.Errorf("ensure schema_migrations table: %w", err)
	}

	migrations := []string{
		"migrations/001_init.sql",
		"migrations/002_seed_test_users.sql",
	}

	for _, migration := range migrations {
		var alreadyApplied bool
		if err := db.Get(&alreadyApplied,
			`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name = $1)`,
			migration,
		); err != nil {
			return fmt.Errorf("check migration %s status: %w", migration, err)
		}
		if alreadyApplied {
			log.Printf("Skipping already applied migration: %s", migration)
			continue
		}

		content, err := os.ReadFile(migration)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", migration, err)
		}

		tx, err := db.Beginx()
		if err != nil {
			return fmt.Errorf("begin transaction for migration %s: %w", migration, err)
		}

		if _, err := tx.Exec(string(content)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("execute migration %s: %w", migration, err)
		}

		if _, err := tx.Exec(`INSERT INTO schema_migrations (name) VALUES ($1)`, migration); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %s: %w", migration, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", migration, err)
		}

		log.Printf("Applied migration: %s", migration)
	}

	return nil
}
