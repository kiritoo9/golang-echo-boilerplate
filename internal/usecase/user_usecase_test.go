package usecase

import (
	"errors"
	"testing"

	"wekomerz-backend/internal/config"
	"wekomerz-backend/internal/domain/entity"
	"wekomerz-backend/internal/domain/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestNewUserUsecase(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{
		JWTSecret:        "test-secret-key-32chars-for-testing",
		JWTAccessExpiry:  15 * 0,
		JWTRefreshExpiry: 7 * 0,
	}

	usecase := NewUserUsecase(mockRepo, cfg)

	assert.NotNil(t, usecase)
	assert.Equal(t, mockRepo, usecase.userRepo)
	assert.Equal(t, cfg, usecase.config)
}

func TestUserUsecase_Create_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock - email doesn't exist yet
	mockRepo.On("GetByEmail", "newuser@example.com").Return(nil, errors.New("not found"))
	mockRepo.On("Create", mock.AnythingOfType("*entity.User")).Return(nil)

	req := CreateUserRequest{
		FullName: "New User",
		Email:    "newuser@example.com",
		Password: "Password123!",
		Role:     "user",
	}

	result, err := usecase.Create(req)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, "New User", result.FullName)
	assert.Equal(t, "newuser@example.com", result.Email)
	assert.Equal(t, "user", result.Role)
	assert.True(t, result.IsActive)
	assert.NotEmpty(t, result.ID)
	assert.Empty(t, result.PasswordHash, "Password hash should be removed from response")

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Create_DuplicateEmail(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock - email already exists
	existingUser := &entity.User{
		ID:    uuid.New(),
		Email: "existing@example.com",
	}
	mockRepo.On("GetByEmail", "existing@example.com").Return(existingUser, nil)

	req := CreateUserRequest{
		FullName: "Duplicate User",
		Email:    "existing@example.com",
		Password: "Password123!",
		Role:     "user",
	}

	result, err := usecase.Create(req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "email already exists")

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_GetByID_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock
	userID := uuid.New()
	user := &entity.User{
		ID:           userID,
		Email:        "test@example.com",
		FullName:     "Test User",
		Role:         "user",
		PasswordHash: "hashedpassword",
		IsActive:     true,
	}
	mockRepo.On("GetByID", userID).Return(user, nil)

	result, err := usecase.GetByID(userID)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, userID, result.ID)
	assert.Equal(t, "test@example.com", result.Email)
	assert.Equal(t, "Test User", result.FullName)
	assert.Equal(t, "user", result.Role)
	assert.True(t, result.IsActive)
	assert.Empty(t, result.PasswordHash, "Password hash should be removed from response")

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_GetByID_NotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock - user not found
	userID := uuid.New()
	mockRepo.On("GetByID", userID).Return(nil, errors.New("not found"))

	result, err := usecase.GetByID(userID)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "user not found")

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_GetAll_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock
	users := []*entity.User{
		{
			ID:           uuid.New(),
			Email:        "user1@example.com",
			FullName:     "User One",
			Role:         "user",
			PasswordHash: "hash1",
			IsActive:     true,
		},
		{
			ID:           uuid.New(),
			Email:        "user2@example.com",
			FullName:     "User Two",
			Role:         "admin",
			PasswordHash: "hash2",
			IsActive:     true,
		},
	}
	mockRepo.On("GetAll").Return(users, nil)

	result, err := usecase.GetAll()

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Len(t, result, 2)
	assert.Equal(t, "user1@example.com", result[0].Email)
	assert.Equal(t, "user2@example.com", result[1].Email)
	assert.Empty(t, result[0].PasswordHash, "Password hash should be removed from response")
	assert.Empty(t, result[1].PasswordHash, "Password hash should be removed from response")

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_GetPaginated_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock
	req := GetUsersRequest{
		Page:   1,
		Limit:  10,
		Search: "test",
		Order:  "created_at",
		Dir:    "DESC",
	}

	users := []*entity.User{
		{
			ID:           uuid.New(),
			Email:        "test@example.com",
			FullName:     "Test User",
			Role:         "user",
			PasswordHash: "hashedpassword",
			IsActive:     true,
		},
	}

	expectedResult := &repository.PaginatedResult{
		Users: users,
		Total: 1,
		Page:  1,
		Limit: 10,
		Order: "created_at",
		Dir:   "DESC",
	}

	mockRepo.On("GetPaginated", mock.MatchedBy(func(p repository.PaginationParams) bool {
		return p.Page == 1 && p.Limit == 10 && p.Search == "test"
	})).Return(expectedResult, nil)

	result, err := usecase.GetPaginated(req)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Len(t, result.Users, 1)
	assert.Equal(t, int64(1), result.Total)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.Limit)
	assert.Equal(t, "test@example.com", result.Users[0].Email)
	assert.Empty(t, result.Users[0].PasswordHash, "Password hash should be removed from response")

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Update_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock
	userID := uuid.New()
	existingUser := &entity.User{
		ID:           userID,
		Email:        "old@example.com",
		FullName:     "Old Name",
		Role:         "user",
		PasswordHash: "oldhash",
		IsActive:     true,
	}

	mockRepo.On("GetByID", userID).Return(existingUser, nil)
	mockRepo.On("GetByEmail", "new@example.com").Return(nil, errors.New("not found"))
	mockRepo.On("Update", mock.AnythingOfType("*entity.User")).Return(nil)

	req := UpdateUserRequest{
		FullName: "New Name",
		Email:    "new@example.com",
	}

	result, err := usecase.Update(userID, req)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, userID, result.ID)
	assert.Equal(t, "New Name", result.FullName)
	assert.Equal(t, "new@example.com", result.Email)
	assert.Equal(t, "user", result.Role)
	assert.Empty(t, result.PasswordHash, "Password hash should be removed from response")

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Update_NotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock - user not found
	userID := uuid.New()
	mockRepo.On("GetByID", userID).Return(nil, errors.New("not found"))

	req := UpdateUserRequest{
		FullName: "New Name",
	}

	result, err := usecase.Update(userID, req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "user not found")

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Update_EmailConflict(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock
	userID := uuid.New()
	existingUser := &entity.User{
		ID:    userID,
		Email: "user@example.com",
	}
	otherUser := &entity.User{
		ID:    uuid.New(),
		Email: "other@example.com",
	}

	mockRepo.On("GetByID", userID).Return(existingUser, nil)
	mockRepo.On("GetByEmail", "other@example.com").Return(otherUser, nil)

	req := UpdateUserRequest{
		Email: "other@example.com",
	}

	result, err := usecase.Update(userID, req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "email already exists")

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Update_SameEmail(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock
	userID := uuid.New()
	existingUser := &entity.User{
		ID:    userID,
		Email: "user@example.com",
	}

	mockRepo.On("GetByID", userID).Return(existingUser, nil)
	mockRepo.On("Update", mock.AnythingOfType("*entity.User")).Return(nil)

	// Update with same email - should succeed
	req := UpdateUserRequest{
		FullName: "Updated Name",
		Email:    "user@example.com", // Same email
	}

	result, err := usecase.Update(userID, req)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, "Updated Name", result.FullName)
	assert.Equal(t, "user@example.com", result.Email)

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Update_WithPassword(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock
	userID := uuid.New()
	existingUser := &entity.User{
		ID:           userID,
		Email:        "user@example.com",
		PasswordHash: "oldhash",
	}

	mockRepo.On("GetByID", userID).Return(existingUser, nil)
	mockRepo.On("Update", mock.MatchedBy(func(u *entity.User) bool {
		return u.PasswordHash != "oldhash" && u.PasswordHash != ""
	})).Return(nil)

	req := UpdateUserRequest{
		Password: "NewPassword123!",
	}

	result, err := usecase.Update(userID, req)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, "user@example.com", result.Email)
	assert.Empty(t, result.PasswordHash, "Password hash should be removed from response")

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Update_Partial(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock
	userID := uuid.New()
	existingUser := &entity.User{
		ID:       userID,
		Email:    "user@example.com",
		FullName: "Original Name",
		Role:     "user",
		IsActive: true,
	}

	mockRepo.On("GetByID", userID).Return(existingUser, nil)
	mockRepo.On("Update", mock.MatchedBy(func(u *entity.User) bool {
		return u.FullName == "Updated Name" && u.Role == "user"
	})).Return(nil)

	// Update only name and role, keep email and active status
	req := UpdateUserRequest{
		FullName: "Updated Name",
		Role:     "user",
	}

	result, err := usecase.Update(userID, req)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, "Updated Name", result.FullName)
	assert.Equal(t, "user@example.com", result.Email)
	assert.Equal(t, "user", result.Role)
	assert.True(t, result.IsActive)

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Update_DeactivateUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock
	userID := uuid.New()
	isActive := false
	existingUser := &entity.User{
		ID:       userID,
		Email:    "user@example.com",
		IsActive: true,
	}

	mockRepo.On("GetByID", userID).Return(existingUser, nil)
	mockRepo.On("Update", mock.MatchedBy(func(u *entity.User) bool {
		return u.IsActive == false
	})).Return(nil)

	req := UpdateUserRequest{
		IsActive: &isActive,
	}

	result, err := usecase.Update(userID, req)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.False(t, result.IsActive)

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Delete_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock
	userID := uuid.New()
	user := &entity.User{
		ID:    userID,
		Email: "todelete@example.com",
	}

	mockRepo.On("GetByID", userID).Return(user, nil)
	mockRepo.On("Delete", userID).Return(nil)

	err := usecase.Delete(userID)

	// Assert
	assert.NoError(t, err)

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Delete_NotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock - user not found
	userID := uuid.New()
	mockRepo.On("GetByID", userID).Return(nil, errors.New("not found"))

	err := usecase.Delete(userID)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user not found")

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Delete_UserStillExists(t *testing.T) {
	mockRepo := new(MockUserRepository)
	cfg := &config.Config{}
	usecase := NewUserUsecase(mockRepo, cfg)

	// Setup mock
	userID := uuid.New()
	user := &entity.User{
		ID:    userID,
		Email: "todelete@example.com",
	}

	mockRepo.On("GetByID", userID).Return(user, nil)
	mockRepo.On("Delete", userID).Return(errors.New("database error"))

	err := usecase.Delete(userID)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database error")

	mockRepo.AssertExpectations(t)
}
