package repository

import (
	"wekomerz-backend/internal/domain/entity"

	"github.com/google/uuid"
)

type PaginationParams struct {
	Page   int
	Limit  int
	Search string
	Order  string
	Dir    string
}

type PaginatedResult struct {
	Users []*entity.User
	Total int64
	Page  int
	Limit int
	Order string
	Dir   string
}

type UserRepository interface {
	Create(user *entity.User) error
	GetByID(id uuid.UUID) (*entity.User, error)
	GetByEmail(email string) (*entity.User, error)
	GetAll() ([]*entity.User, error)
	GetPaginated(params PaginationParams) (*PaginatedResult, error)
	Update(user *entity.User) error
	Delete(id uuid.UUID) error
	GetByEmailForAuth(email string) (*entity.User, error)
}
