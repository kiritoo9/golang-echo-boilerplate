package usecase

import (
	"wecomerz-be/internal/delivery/http/dto"
	"wecomerz-be/internal/repository"
)

type RolesUsecase struct {
	rolesRepo *repository.RolesRepository
}

func NewRolesUsecase(rolesRepo *repository.RolesRepository) *RolesUsecase {
	return &RolesUsecase{
		rolesRepo: rolesRepo,
	}
}

func (u *RolesUsecase) GetAllRoles(req dto.GetRolesRequest) (*dto.GetRolesResponse, error) {
	// Set default values
	page := req.Page
	if page < 1 {
		page = 1
	}

	limit := req.Limit
	if limit < 1 {
		limit = 10
	}

	// Get roles from repository
	roles, total, err := u.rolesRepo.GetAll(page, limit, req.Search, req.OrderBy, req.OrderDir)
	if err != nil {
		return nil, err
	}

	// Calculate total pages
	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}

	// Convert models to DTO
	roleResponses := make([]dto.RoleResponse, len(roles))
	for i, role := range roles {
		roleResponses[i] = dto.RoleResponse{
			ID:          role.ID.String(),
			Name:        role.Name,
			Description: role.Description,
			CreatedAt:   role.CreatedAt,
		}
	}

	return &dto.GetRolesResponse{
		Data: roleResponses,
		Pagination: dto.PaginationResponse{
			Page:       page,
			Limit:      limit,
			Total:      int(total),
			TotalPages: totalPages,
		},
	}, nil
}
