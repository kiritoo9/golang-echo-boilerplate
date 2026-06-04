package repository

import (
	"wecomerz-be/internal/models"

	"gorm.io/gorm"
)

type UsersRepository struct {
	DB *gorm.DB
}

func NewUsersRepository(db *gorm.DB) *UsersRepository {
	return &UsersRepository{
		DB: db,
	}
}

// GetUserByEmail retrieves a user by email
func (r *UsersRepository) GetUserByEmail(email string) (*models.Users, error) {
	var user models.Users
	err := r.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID retrieves a user by ID
func (r *UsersRepository) GetUserByID(id models.UUID) (*models.Users, error) {
	var user models.Users
	err := r.DB.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserWithRole retrieves a user with role information
func (r *UsersRepository) GetUserWithRole(email string) (*models.Users, *models.Roles, error) {
	var user models.Users
	err := r.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, nil, err
	}

	var role models.Roles
	if user.RoleID != nil {
		err = r.DB.Where("id = ?", *user.RoleID).First(&role).Error
		if err != nil {
			return &user, nil, err
		}
	}

	return &user, &role, nil
}

// CreateUser creates a new user
func (r *UsersRepository) CreateUser(user *models.Users) error {
	return r.DB.Create(user).Error
}
