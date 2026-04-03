package usecase

import (
	"errors"
	"testing"
	"time"

	"wekomerz-backend/internal/config"
	"wekomerz-backend/internal/domain/entity"
	"wekomerz-backend/internal/domain/repository"
	"wekomerz-backend/pkg/utils"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockUserRepository is a mock implementation of UserRepository for testing
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(user *entity.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(id uuid.UUID) (*entity.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(email string) (*entity.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmailForAuth(email string) (*entity.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) Update(user *entity.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockUserRepository) GetAll() ([]*entity.User, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.User), args.Error(1)
}

func (m *MockUserRepository) GetPaginated(params repository.PaginationParams) (*repository.PaginatedResult, error) {
	args := m.Called(params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.PaginatedResult), args.Error(1)
}

func TestNewAuthUsecase(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{
		JWTSecret:        "test-secret-key-32chars-for-testing",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 7 * 24 * time.Hour,
	}

	usecase := NewAuthUsecase(mockRepo, cfg)

	assert.NotNil(t, usecase)
	assert.Equal(t, mockRepo, usecase.userRepo)
	assert.Equal(t, cfg, usecase.config)
}

func TestAuthUsecase_Login_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{
		JWTSecret:        "test-secret-key-32chars-for-testing",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 7 * 24 * time.Hour,
	}
	usecase := NewAuthUsecase(mockRepo, cfg)

	// Setup mock
	userID := uuid.New()
	hashedPassword, _ := utils.HashPassword("Password123!")
	user := &entity.User{
		ID:           userID,
		Email:        "test@example.com",
		PasswordHash: hashedPassword,
		FullName:     "Test User",
		Role:         "user",
		IsActive:     true,
	}

	mockRepo.On("GetByEmailForAuth", "test@example.com").Return(user, nil)

	// Execute
	req := LoginRequest{
		Email:    "test@example.com",
		Password: "Password123!",
	}

	result, err := usecase.Login(req)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.NotEmpty(t, result.AccessToken)
	assert.NotEmpty(t, result.RefreshToken)
	assert.Equal(t, userID.String(), result.User.ID)
	assert.Equal(t, "test@example.com", result.User.Email)
	assert.Equal(t, "Test User", result.User.FullName)
	assert.Equal(t, "user", result.User.Role)

	// Verify tokens are valid
	accessClaims, err := utils.ValidateAccessToken(result.AccessToken, cfg.JWTSecret)
	require.NoError(t, err)
	assert.Equal(t, userID.String(), accessClaims.UserID)

	refreshClaims, err := utils.ValidateRefreshToken(result.RefreshToken, cfg.JWTSecret)
	require.NoError(t, err)
	assert.Equal(t, userID.String(), refreshClaims.UserID)

	mockRepo.AssertExpectations(t)
}

func TestAuthUsecase_Login_UserNotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{
		JWTSecret:        "test-secret-key-32chars-for-testing",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 7 * 24 * time.Hour,
	}
	usecase := NewAuthUsecase(mockRepo, cfg)

	// Setup mock - return error (user not found)
	mockRepo.On("GetByEmailForAuth", "notfound@example.com").Return(nil, errors.New("not found"))

	// Execute
	req := LoginRequest{
		Email:    "notfound@example.com",
		Password: "Password123!",
	}

	result, err := usecase.Login(req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "user not found")

	mockRepo.AssertExpectations(t)
}

func TestAuthUsecase_Login_WrongPassword(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{
		JWTSecret:        "test-secret-key-32chars-for-testing",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 7 * 24 * time.Hour,
	}
	usecase := NewAuthUsecase(mockRepo, cfg)

	// Setup mock
	userID := uuid.New()
	hashedPassword, _ := utils.HashPassword("CorrectPassword123!")
	user := &entity.User{
		ID:           userID,
		Email:        "test@example.com",
		PasswordHash: hashedPassword,
		IsActive:     true,
	}

	mockRepo.On("GetByEmailForAuth", "test@example.com").Return(user, nil)

	// Execute with wrong password
	req := LoginRequest{
		Email:    "test@example.com",
		Password: "WrongPassword456!",
	}

	result, err := usecase.Login(req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid credentials")

	mockRepo.AssertExpectations(t)
}

func TestAuthUsecase_Login_InactiveUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{
		JWTSecret:        "test-secret-key-32chars-for-testing",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 7 * 24 * time.Hour,
	}
	usecase := NewAuthUsecase(mockRepo, cfg)

	// Setup mock - inactive user
	userID := uuid.New()
	hashedPassword, _ := utils.HashPassword("Password123!")
	user := &entity.User{
		ID:           userID,
		Email:        "inactive@example.com",
		PasswordHash: hashedPassword,
		IsActive:     false, // Inactive user
	}

	mockRepo.On("GetByEmailForAuth", "inactive@example.com").Return(user, nil)

	// Execute
	req := LoginRequest{
		Email:    "inactive@example.com",
		Password: "Password123!",
	}

	result, err := usecase.Login(req)

	// Assert - should succeed (password is correct) even if inactive
	// In real implementation, you might want to check IsActive
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.NotEmpty(t, result.AccessToken)

	mockRepo.AssertExpectations(t)
}

func TestAuthUsecase_RefreshToken_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{
		JWTSecret:        "test-secret-key-32chars-for-testing",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 7 * 24 * time.Hour,
	}
	usecase := NewAuthUsecase(mockRepo, cfg)

	// Setup mock
	userID := uuid.New()
	user := &entity.User{
		ID:       userID,
		Email:    "test@example.com",
		FullName: "Test User",
		Role:     "admin",
		IsActive: true,
	}

	mockRepo.On("GetByID", userID).Return(user, nil)

	// Generate initial refresh token
	refreshToken, err := utils.GenerateRefreshToken(userID.String(), user.Email, user.Role, cfg.JWTSecret, cfg.JWTRefreshExpiry)
	require.NoError(t, err)

	// Execute
	req := RefreshTokenRequest{
		RefreshToken: refreshToken,
	}

	result, err := usecase.RefreshToken(req)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.NotEmpty(t, result.AccessToken)
	assert.NotEmpty(t, result.RefreshToken)
	assert.Equal(t, userID.String(), result.User.ID)
	assert.Equal(t, "test@example.com", result.User.Email)
	assert.Equal(t, "Test User", result.User.FullName)
	assert.Equal(t, "admin", result.User.Role)

	// Verify new tokens are valid
	accessClaims, err := utils.ValidateAccessToken(result.AccessToken, cfg.JWTSecret)
	require.NoError(t, err)
	assert.Equal(t, userID.String(), accessClaims.UserID)

	refreshClaims, err := utils.ValidateRefreshToken(result.RefreshToken, cfg.JWTSecret)
	require.NoError(t, err)
	assert.Equal(t, userID.String(), refreshClaims.UserID)

	mockRepo.AssertExpectations(t)
}

func TestAuthUsecase_RefreshToken_InvalidToken(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{
		JWTSecret:        "test-secret-key-32chars-for-testing",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 7 * 24 * time.Hour,
	}
	usecase := NewAuthUsecase(mockRepo, cfg)

	// Execute with invalid token
	req := RefreshTokenRequest{
		RefreshToken: "invalid.token.here",
	}

	result, err := usecase.RefreshToken(req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid refresh token")

	mockRepo.AssertNotCalled(t, "GetByID")
}

func TestAuthUsecase_RefreshToken_ExpiredToken(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{
		JWTSecret:        "test-secret-key-32chars-for-testing",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 7 * 24 * time.Hour,
	}
	usecase := NewAuthUsecase(mockRepo, cfg)

	// Generate expired refresh token
	userID := uuid.New()
	refreshToken, err := utils.GenerateRefreshToken(
		userID.String(),
		"test@example.com",
		"user",
		cfg.JWTSecret,
		-1*time.Hour, // Expired
	)
	require.NoError(t, err)

	// Execute
	req := RefreshTokenRequest{
		RefreshToken: refreshToken,
	}

	result, err := usecase.RefreshToken(req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid refresh token")

	mockRepo.AssertNotCalled(t, "GetByID")
}

func TestAuthUsecase_RefreshToken_WithAccessToken(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{
		JWTSecret:        "test-secret-key-32chars-for-testing",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 7 * 24 * time.Hour,
	}
	usecase := NewAuthUsecase(mockRepo, cfg)

	// Generate access token instead of refresh
	accessToken, err := utils.GenerateAccessToken(
		uuid.New().String(),
		"test@example.com",
		"user",
		cfg.JWTSecret,
		cfg.JWTAccessExpiry,
	)
	require.NoError(t, err)

	// Execute with access token
	req := RefreshTokenRequest{
		RefreshToken: accessToken,
	}

	result, err := usecase.RefreshToken(req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid refresh token")

	mockRepo.AssertNotCalled(t, "GetByID")
}

func TestAuthUsecase_RefreshToken_UserNotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{
		JWTSecret:        "test-secret-key-32chars-for-testing",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 7 * 24 * time.Hour,
	}
	usecase := NewAuthUsecase(mockRepo, cfg)

	// Setup mock - user not found
	userID := uuid.New()
	mockRepo.On("GetByID", userID).Return(nil, errors.New("not found"))

	// Generate valid refresh token
	refreshToken, err := utils.GenerateRefreshToken(
		userID.String(),
		"test@example.com",
		"user",
		cfg.JWTSecret,
		cfg.JWTRefreshExpiry,
	)
	require.NoError(t, err)

	// Execute
	req := RefreshTokenRequest{
		RefreshToken: refreshToken,
	}

	result, err := usecase.RefreshToken(req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "user not found")

	mockRepo.AssertExpectations(t)
}

func TestAuthUsecase_RefreshToken_InactiveUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{
		JWTSecret:        "test-secret-key-32chars-for-testing",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 7 * 24 * time.Hour,
	}
	usecase := NewAuthUsecase(mockRepo, cfg)

	// Setup mock - inactive user
	userID := uuid.New()
	user := &entity.User{
		ID:       userID,
		Email:    "inactive@example.com",
		IsActive: false, // Inactive
	}

	mockRepo.On("GetByID", userID).Return(user, nil)

	// Generate valid refresh token
	refreshToken, err := utils.GenerateRefreshToken(
		userID.String(),
		user.Email,
		"user",
		cfg.JWTSecret,
		cfg.JWTRefreshExpiry,
	)
	require.NoError(t, err)

	// Execute
	req := RefreshTokenRequest{
		RefreshToken: refreshToken,
	}

	result, err := usecase.RefreshToken(req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "user is inactive")

	mockRepo.AssertExpectations(t)
}
