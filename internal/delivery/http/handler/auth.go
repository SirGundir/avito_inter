package handler

import (
	"encoding/json"
	"net/http"

	"room-booking-service/internal/delivery/http/dto"
	"room-booking-service/internal/entity"
	"room-booking-service/internal/usecase"
	apperrors "room-booking-service/pkg/errors"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	authUseCase *usecase.AuthUseCase
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authUseCase *usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{
		authUseCase: authUseCase,
	}
}

// Register handles user registration
// @Summary Register user
// @Tags auth
// @Accept json
// @Produce json
// @Param payload body dto.RegisterRequest true "Register payload"
// @Success 201 {object} dto.UserResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid request body")
		return
	}

	// Validate role
	var role entity.Role
	switch req.Role {
	case "admin":
		role = entity.RoleAdmin
	case "user":
		role = entity.RoleUser
	default:
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid role")
		return
	}

	user, err := h.authUseCase.Register(r.Context(), req.Email, req.Password, role)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	respondWithJSON(w, http.StatusCreated, dto.UserResponse{User: user})
}

// Login handles user login
// @Summary Login user
// @Tags auth
// @Accept json
// @Produce json
// @Param payload body dto.LoginRequest true "Login payload"
// @Success 200 {object} dto.TokenResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid request body")
		return
	}

	token, _, err := h.authUseCase.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, dto.TokenResponse{Token: token})
}

// DummyLogin handles dummy login for testing
// @Summary Dummy login (test helper)
// @Description Returns JWT with fixed user_id for role admin/user.
// @Tags auth
// @Accept json
// @Produce json
// @Param payload body dto.DummyLoginRequest true "Dummy login payload"
// @Success 200 {object} dto.TokenResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /dummyLogin [post]
func (h *AuthHandler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var req dto.DummyLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid request body")
		return
	}

	// Validate role
	var role entity.Role
	switch req.Role {
	case "admin":
		role = entity.RoleAdmin
	case "user":
		role = entity.RoleUser
	default:
		respondWithError(w, http.StatusBadRequest, apperrors.CodeInvalidRequest, "invalid role")
		return
	}

	token, err := h.authUseCase.DummyLogin(r.Context(), role)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, dto.TokenResponse{Token: token})
}
