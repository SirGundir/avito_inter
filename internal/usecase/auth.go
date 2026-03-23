package usecase

import (
	"context"
	"fmt"
	"time"

	"room-booking-service/internal/entity"
	apperrors "room-booking-service/pkg/errors"
	"room-booking-service/pkg/jwt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// AuthUseCase handles authentication business logic
type AuthUseCase struct {
	userRepo UserRepository
	jwtSvc   *jwt.Service
}

// NewAuthUseCase creates a new auth use case
func NewAuthUseCase(userRepo UserRepository, jwtSvc *jwt.Service) *AuthUseCase {
	return &AuthUseCase{
		userRepo: userRepo,
		jwtSvc:   jwtSvc,
	}
}

// Register creates a new user
func (uc *AuthUseCase) Register(ctx context.Context, email, password string, role entity.Role) (*entity.User, error) {
	// Validate input
	if email == "" {
		return nil, apperrors.ErrEmailRequired
	}
	if password == "" {
		return nil, apperrors.ErrPasswordRequired
	}

	// Validate role
	if role != entity.RoleAdmin && role != entity.RoleUser {
		return nil, apperrors.ErrInvalidRequest
	}

	// Check if user already exists
	existingUser, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil && err != apperrors.ErrNotFound {
		return nil, fmt.Errorf("check existing user: %w", err)
	}
	if existingUser != nil {
		return nil, apperrors.ErrInvalidRequest
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	// Create user
	user := &entity.User{
		ID:        uuid.New(),
		Email:     email,
		Password:  string(hashedPassword),
		Role:      role,
		CreatedAt: time.Now().UTC(),
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

// Login authenticates a user and returns a token
func (uc *AuthUseCase) Login(ctx context.Context, email, password string) (string, *entity.User, error) {
	// Get user by email
	user, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if err == apperrors.ErrNotFound {
			return "", nil, apperrors.ErrUnauthorized
		}
		return "", nil, fmt.Errorf("get user: %w", err)
	}

	// Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, apperrors.ErrUnauthorized
	}

	// Generate token
	token, err := uc.jwtSvc.Generate(user.ID, string(user.Role))
	if err != nil {
		return "", nil, fmt.Errorf("generate token: %w", err)
	}

	return token, user, nil
}

// DummyLogin returns a token for testing purposes (fixed UUIDs)
func (uc *AuthUseCase) DummyLogin(ctx context.Context, role entity.Role) (string, error) {
	// Validate role
	if role != entity.RoleAdmin && role != entity.RoleUser {
		return "", apperrors.ErrInvalidRequest
	}

	var userID uuid.UUID

	if role == entity.RoleAdmin {
		userID = uuid.MustParse(entity.AdminUserID)
	} else {
		userID = uuid.MustParse(entity.RegularUserID)
	}

	// Ensure fixed dummy user exists so booking FK constraints are always satisfied.
	if err := uc.ensureDummyUserExists(ctx, userID, role); err != nil {
		return "", fmt.Errorf("ensure dummy user exists: %w", err)
	}

	token, err := uc.jwtSvc.Generate(userID, string(role))
	if err != nil {
		return "", fmt.Errorf("generate dummy token: %w", err)
	}

	return token, nil
}

func (uc *AuthUseCase) ensureDummyUserExists(ctx context.Context, userID uuid.UUID, role entity.Role) error {
	if _, err := uc.userRepo.GetByID(ctx, userID); err == nil {
		return nil
	} else if err != apperrors.ErrNotFound {
		return err
	}

	email := "user@test.com"
	if role == entity.RoleAdmin {
		email = "admin@test.com"
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &entity.User{
		ID:        userID,
		Email:     email,
		Password:  string(hashedPassword),
		Role:      role,
		CreatedAt: time.Now().UTC(),
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return err
	}

	return nil
}
