package database

import (
	"errors"
	"wekomerz-backend/internal/domain/entity"
	"wekomerz-backend/internal/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepositoryImpl struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repository.UserRepository {
	return &UserRepositoryImpl{db: db}
}

func (r *UserRepositoryImpl) Create(user *entity.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepositoryImpl) GetByID(id uuid.UUID) (*entity.User, error) {
	var user entity.User
	err := r.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepositoryImpl) GetByEmail(email string) (*entity.User, error) {
	var user entity.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepositoryImpl) GetAll() ([]*entity.User, error) {
	var users []*entity.User
	err := r.db.Find(&users).Error
	return users, err
}

func (r *UserRepositoryImpl) GetPaginated(params repository.PaginationParams) (*repository.PaginatedResult, error) {
	var users []*entity.User
	var total int64

	// Build query
	query := r.db.Model(&entity.User{})

	// Apply search filter if provided
	if params.Search != "" {
		searchTerm := "%" + params.Search + "%"
		query = query.Where("email LIKE ? OR full_name LIKE ?", searchTerm, searchTerm)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// Set default values
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.Limit <= 0 {
		params.Limit = 10
	}
	if params.Order == "" {
		params.Order = "created_at"
	}
	if params.Dir == "" {
		params.Dir = "DESC"
	}

	// Calculate offset
	offset := (params.Page - 1) * params.Limit

	// Apply ordering and pagination
	orderClause := params.Order + " " + params.Dir
	err := query.Order(orderClause).Offset(offset).Limit(params.Limit).Find(&users).Error

	return &repository.PaginatedResult{
		Users: users,
		Total: total,
		Page:  params.Page,
		Limit: params.Limit,
		Order: params.Order,
		Dir:   params.Dir,
	}, err
}

func (r *UserRepositoryImpl) Update(user *entity.User) error {
	return r.db.Save(user).Error
}

func (r *UserRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Where("id = ?", id).Delete(&entity.User{}).Error
}

func (r *UserRepositoryImpl) GetByEmailForAuth(email string) (*entity.User, error) {
	var user entity.User
	err := r.db.Where("email = ? AND is_active = ?", email, true).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}
