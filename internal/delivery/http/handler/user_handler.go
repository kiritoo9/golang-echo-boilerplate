package handler

import (
	"strconv"
	"wekomerz-backend/internal/config"
	"wekomerz-backend/internal/domain/entity"
	"wekomerz-backend/internal/usecase"
	"wekomerz-backend/pkg/response"
	"wekomerz-backend/pkg/utils"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	userUsecase *usecase.UserUsecase
	config      *config.Config
	validator   *validator.Validate
}

func NewUserHandler(userUsecase *usecase.UserUsecase, cfg *config.Config) *UserHandler {
	return &UserHandler{
		userUsecase: userUsecase,
		config:      cfg,
		validator:   validator.New(),
	}
}

// GetAll retrieves all users
// @Summary Get all users with pagination
// @Description Retrieve list of all users with pagination, search, and ordering
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param search query string false "Search by email or full name"
// @Param order query string false "Order by field" default(created_at)
// @Param dir query string false "Sort direction (ASC or DESC)" default(DESC)
// @Success 200 {object} response.Response{data=[]entity.User}
// @Failure 401 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/users [get]
func (h *UserHandler) GetAll(c echo.Context) error {
	// Parse query parameters with defaults
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	req := usecase.GetUsersRequest{
		Page:   page,
		Limit:  limit,
		Search: c.QueryParam("search"),
		Order:  c.QueryParam("order"),
		Dir:    c.QueryParam("dir"),
	}

	// Get paginated users
	result, err := h.userUsecase.GetPaginated(req)
	if err != nil {
		return response.InternalServerError(c, "Failed to fetch users")
	}

	return response.PaginatedSuccessWithOrder(c, "Users retrieved successfully", result.Users, result.Page, result.Limit, result.Total, result.Order, result.Dir)
}

// GetByID retrieves a user by ID
// @Summary Get user by ID
// @Description Retrieve a specific user by their ID
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} response.Response{data=entity.User}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	user, err := h.userUsecase.GetByID(id)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	// This ensures entity package is imported for Swagger documentation
	_ = user
	return response.Success(c, "User retrieved successfully", user)
}

// Create creates a new user
// @Summary Create user
// @Description Create a new user account
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body usecase.CreateUserRequest true "User data"
// @Success 201 {object} response.Response{data=entity.User}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /api/v1/users [post]
func (h *UserHandler) Create(c echo.Context) error {
	var req usecase.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if err := h.validator.Struct(req); err != nil {
		return response.BadRequest(c, utils.GetValidationErrors(err))
	}

	user, err := h.userUsecase.Create(req)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, "User created successfully", user)
}

// Update updates an existing user
// @Summary Update user
// @Description Update user information
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Param request body usecase.UpdateUserRequest true "Updated user data"
// @Success 200 {object} response.Response{data=entity.User}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/users/{id} [put]
func (h *UserHandler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	var req usecase.UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if err := h.validator.Struct(req); err != nil {
		return response.BadRequest(c, utils.GetValidationErrors(err))
	}

	user, err := h.userUsecase.Update(id, req)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, "User updated successfully", user)
}

// Delete deletes a user
// @Summary Delete user
// @Description Soft delete a user account
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/users/{id} [delete]
func (h *UserHandler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	if err := h.userUsecase.Delete(id); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, "User deleted successfully", nil)
}

// User is an alias for entity.User to make Swagger documentation work
// swagger:model User
type User = entity.User
