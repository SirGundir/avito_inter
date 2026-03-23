package usecase_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/usecase"
	"room-booking-service/pkg/errors"
	"room-booking-service/pkg/jwt"
)

// MockUserRepository is a mock of UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *entity.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func TestAuthUseCase_Register(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		password    string
		role        entity.Role
		setupMock   func(*MockUserRepository)
		wantErr     error
		errContains string
	}{
		{
			name:     "successful registration",
			email:    "test@example.com",
			password: "password123",
			role:     entity.RoleUser,
			setupMock: func(m *MockUserRepository) {
				m.On("GetByEmail", mock.Anything, "test@example.com").
					Return(nil, errors.ErrNotFound)
				m.On("Create", mock.Anything, mock.MatchedBy(func(u *entity.User) bool {
					return u.Email == "test@example.com" && u.Role == entity.RoleUser
				})).Return(nil)
			},
			wantErr: nil,
		},
		{
			name:     "email already exists",
			email:    "existing@example.com",
			password: "password123",
			role:     entity.RoleUser,
			setupMock: func(m *MockUserRepository) {
				m.On("GetByEmail", mock.Anything, "existing@example.com").
					Return(&entity.User{Email: "existing@example.com"}, nil)
			},
			wantErr: errors.ErrInvalidRequest,
		},
		{
			name:     "empty email",
			email:    "",
			password: "password123",
			role:     entity.RoleUser,
			setupMock: func(m *MockUserRepository) {
				// No mock setup needed
			},
			wantErr: errors.ErrEmailRequired,
		},
		{
			name:     "empty password",
			email:    "test@example.com",
			password: "",
			role:     entity.RoleUser,
			setupMock: func(m *MockUserRepository) {
				// No mock setup needed
			},
			wantErr: errors.ErrPasswordRequired,
		},
		{
			name:     "invalid role",
			email:    "test@example.com",
			password: "password123",
			role:     entity.Role("invalid"),
			setupMock: func(m *MockUserRepository) {
				// No mock setup needed
			},
			wantErr: errors.ErrInvalidRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			tt.setupMock(mockRepo)

			jwtSvc := jwt.NewService("test-secret")
			uc := usecase.NewAuthUseCase(mockRepo, jwtSvc)

			user, err := uc.Register(context.Background(), tt.email, tt.password, tt.role)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, tt.email, user.Email)
				assert.Equal(t, tt.role, user.Role)
				// Verify password is hashed
				err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(tt.password))
				assert.NoError(t, err, "password should be properly hashed")
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestAuthUseCase_Login(t *testing.T) {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	tests := []struct {
		name      string
		email     string
		password  string
		setupMock func(*MockUserRepository)
		wantErr   error
		wantToken bool
	}{
		{
			name:     "successful login",
			email:    "test@example.com",
			password: "password123",
			setupMock: func(m *MockUserRepository) {
				m.On("GetByEmail", mock.Anything, "test@example.com").
					Return(&entity.User{
						ID:       uuid.New(),
						Email:    "test@example.com",
						Password: string(hashedPassword),
						Role:     entity.RoleUser,
					}, nil)
			},
			wantErr:   nil,
			wantToken: true,
		},
		{
			name:     "user not found",
			email:    "notfound@example.com",
			password: "password123",
			setupMock: func(m *MockUserRepository) {
				m.On("GetByEmail", mock.Anything, "notfound@example.com").
					Return(nil, errors.ErrNotFound)
			},
			wantErr:   errors.ErrUnauthorized,
			wantToken: false,
		},
		{
			name:     "wrong password",
			email:    "test@example.com",
			password: "wrongpassword",
			setupMock: func(m *MockUserRepository) {
				m.On("GetByEmail", mock.Anything, "test@example.com").
					Return(&entity.User{
						ID:       uuid.New(),
						Email:    "test@example.com",
						Password: string(hashedPassword),
						Role:     entity.RoleUser,
					}, nil)
			},
			wantErr:   errors.ErrUnauthorized,
			wantToken: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			tt.setupMock(mockRepo)

			jwtSvc := jwt.NewService("test-secret")
			uc := usecase.NewAuthUseCase(mockRepo, jwtSvc)

			token, user, err := uc.Login(context.Background(), tt.email, tt.password)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Empty(t, token)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)
				assert.NotNil(t, user)
				assert.Equal(t, tt.email, user.Email)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestAuthUseCase_DummyLogin(t *testing.T) {
	tests := []struct {
		name        string
		role        entity.Role
		setupMock   func(*MockUserRepository)
		wantErr     error
		wantToken   bool
		checkUserID string
	}{
		{
			name: "admin dummy login",
			role: entity.RoleAdmin,
			setupMock: func(m *MockUserRepository) {
				adminID := uuid.MustParse(entity.AdminUserID)
				m.On("GetByID", mock.Anything, adminID).Return(&entity.User{
					ID:    adminID,
					Email: "admin@test.com",
					Role:  entity.RoleAdmin,
				}, nil)
			},
			wantErr:     nil,
			wantToken:   true,
			checkUserID: entity.AdminUserID,
		},
		{
			name: "user dummy login",
			role: entity.RoleUser,
			setupMock: func(m *MockUserRepository) {
				userID := uuid.MustParse(entity.RegularUserID)
				m.On("GetByID", mock.Anything, userID).Return(&entity.User{
					ID:    userID,
					Email: "user@test.com",
					Role:  entity.RoleUser,
				}, nil)
			},
			wantErr:     nil,
			wantToken:   true,
			checkUserID: entity.RegularUserID,
		},
		{
			name:      "invalid role",
			role:      entity.Role("invalid"),
			setupMock: func(m *MockUserRepository) {},
			wantErr:   errors.ErrInvalidRequest,
			wantToken: false,
		},
		{
			name: "creates missing dummy user",
			role: entity.RoleUser,
			setupMock: func(m *MockUserRepository) {
				userID := uuid.MustParse(entity.RegularUserID)
				m.On("GetByID", mock.Anything, userID).Return(nil, errors.ErrNotFound)
				m.On("Create", mock.Anything, mock.MatchedBy(func(u *entity.User) bool {
					return u.ID == userID && u.Role == entity.RoleUser
				})).Return(nil)
			},
			wantErr:     nil,
			wantToken:   true,
			checkUserID: entity.RegularUserID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			tt.setupMock(mockRepo)
			jwtSvc := jwt.NewService("test-secret")
			uc := usecase.NewAuthUseCase(mockRepo, jwtSvc)

			token, err := uc.DummyLogin(context.Background(), tt.role)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)

				// Verify token contains correct user ID
				claims, err := jwtSvc.Verify(token)
				assert.NoError(t, err)
				assert.Equal(t, tt.checkUserID, claims.UserID.String())
				assert.Equal(t, string(tt.role), claims.Role)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
