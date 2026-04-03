package usecase

import (
	"errors"
	"wekomerz-backend/internal/config"
	"wekomerz-backend/internal/domain/entity"
	"wekomerz-backend/internal/domain/repository"
	"wekomerz-backend/pkg/utils"

	"github.com/google/uuid"
)

type UserUsecase struct {
	userRepo repository.UserRepository
	config   *config.Config
}

func NewUserUsecase(userRepo repository.UserRepository, cfg *config.Config) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
		config:   cfg,
	}
}

type CreateUserRequest struct {
	FullName string `json:"full_name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Role     string `json:"role" validate:"required"`
}

type UpdateUserRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email" validate:"omitempty,email"`
	Password string `json:"password" validate:"omitempty,min=6"`
	Role     string `json:"role"`
	IsActive *bool  `json:"is_active"`
}

type GetUsersRequest struct {
	Page   int    `json:"page" query:"page" default:"1"`
	Limit  int    `json:"limit" query:"limit" default:"10"`
	Search string `json:"search" query:"search"`
	Order  string `json:"order" query:"order" default:"created_at"`
	Dir    string `json:"dir" query:"dir" default:"DESC"`
}

func (u *UserUsecase) Create(req CreateUserRequest) (*entity.User, error) {
	// Check if email already exists
	existingUser, err := u.userRepo.GetByEmail(req.Email)
	if err == nil && existingUser != nil {
		return nil, errors.New("email already exists")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &entity.User{
		ID:           uuid.New(),
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FullName:     req.FullName,
		Role:         req.Role,
		IsActive:     true,
	}

	if err := u.userRepo.Create(user); err != nil {
		return nil, err
	}

	// Remove password hash from response
	user.PasswordHash = ""
	return user, nil
}

func (u *UserUsecase) GetByID(id uuid.UUID) (*entity.User, error) {
	user, err := u.userRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Remove password hash from response
	user.PasswordHash = ""
	return user, nil
}

func (u *UserUsecase) GetAll() ([]*entity.User, error) {
	users, err := u.userRepo.GetAll()
	if err != nil {
		return nil, err
	}

	// Remove password hash from all users
	for _, user := range users {
		user.PasswordHash = ""
	}

	return users, nil
}

func (u *UserUsecase) GetPaginated(req GetUsersRequest) (*repository.PaginatedResult, error) {
	params := repository.PaginationParams{
		Page:   req.Page,
		Limit:  req.Limit,
		Search: req.Search,
		Order:  req.Order,
		Dir:    req.Dir,
	}

	result, err := u.userRepo.GetPaginated(params)
	if err != nil {
		return nil, err
	}

	// Remove password hash from all users
	for _, user := range result.Users {
		user.PasswordHash = ""
	}

	return result, nil
}

func (u *UserUsecase) Update(id uuid.UUID, req UpdateUserRequest) (*entity.User, error) {
	user, err := u.userRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Check if email is being updated and already exists
	if req.Email != "" && req.Email != user.Email {
		existingUser, err := u.userRepo.GetByEmail(req.Email)
		if err == nil && existingUser != nil {
			return nil, errors.New("email already exists")
		}
		user.Email = req.Email
	}

	// Update fields
	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.Role != "" {
		user.Role = req.Role
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}
	if req.Password != "" {
		hashedPassword, err := utils.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = hashedPassword
	}

	if err := u.userRepo.Update(user); err != nil {
		return nil, err
	}

	// Remove password hash from response
	user.PasswordHash = ""
	return user, nil
}

func (u *UserUsecase) Delete(id uuid.UUID) error {
	// Check if user exists
	_, err := u.userRepo.GetByID(id)
	if err != nil {
		return errors.New("user not found")
	}

	return u.userRepo.Delete(id)
}
