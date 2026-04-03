package usecase

import (
	"errors"
	"wekomerz-backend/internal/config"
	"wekomerz-backend/internal/domain/repository"
	"wekomerz-backend/pkg/utils"

	"github.com/google/uuid"
)

type AuthUsecase struct {
	userRepo repository.UserRepository
	config   *config.Config
}

func NewAuthUsecase(userRepo repository.UserRepository, cfg *config.Config) *AuthUsecase {
	return &AuthUsecase{
		userRepo: userRepo,
		config:   cfg,
	}
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UserResponse struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         UserResponse `json:"user"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

func (u *AuthUsecase) Login(req LoginRequest) (*LoginResponse, error) {
	// Get user by email
	user, err := u.userRepo.GetByEmailForAuth(req.Email)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if user == nil {
		return nil, errors.New("invalid credentials")
	}

	// Check password
	if !utils.CheckPassword(user.PasswordHash, req.Password) {
		return nil, errors.New("invalid credentials")
	}

	// Generate tokens
	accessToken, err := utils.GenerateAccessToken(user.ID.String(), user.Email, user.Role, u.config.JWTSecret, u.config.JWTAccessExpiry)
	if err != nil {
		return nil, err
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID.String(), user.Email, user.Role, u.config.JWTSecret, u.config.JWTRefreshExpiry)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: UserResponse{
			ID:       user.ID.String(),
			Email:    user.Email,
			FullName: user.FullName,
			Role:     user.Role,
		},
	}, nil
}

func (u *AuthUsecase) RefreshToken(req RefreshTokenRequest) (*LoginResponse, error) {
	// Validate refresh token and generate new tokens
	accessToken, refreshToken, err := utils.RefreshTokens(
		req.RefreshToken,
		u.config.JWTSecret,
		u.config.JWTAccessExpiry,
		u.config.JWTRefreshExpiry,
	)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	// Validate refresh token to get user info
	claims, err := utils.ValidateRefreshToken(req.RefreshToken, u.config.JWTSecret)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	// Parse user ID from string to UUID
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, errors.New("invalid user ID in token")
	}

	// Get user from database
	user, err := u.userRepo.GetByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if !user.IsActive {
		return nil, errors.New("user is inactive")
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: UserResponse{
			ID:       user.ID.String(),
			Email:    user.Email,
			FullName: user.FullName,
			Role:     user.Role,
		},
	}, nil
}
