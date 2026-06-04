package handlers

import (
	"net/http"
	"wecomerz-be/internal/delivery/http/dto"
	"wecomerz-be/internal/usecase"
	"wecomerz-be/pkg/logger"

	"github.com/labstack/echo/v4"
)

type RolesHandler struct {
	rolesUC *usecase.RolesUsecase
}

func NewRolesHandler(
	rolesUC *usecase.RolesUsecase,
) *RolesHandler {
	return &RolesHandler{
		rolesUC: rolesUC,
	}
}

// GetRoles handles the GET /roles endpoint
// @Summary Get all roles
// @Description Get all roles with pagination, search, and ordering
// @Tags roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Number of items per page" default(10)
// @Param search query string false "Search keyword for name or description"
// @Param order_by query string false "Field to order by (id, name, created_at, etc)" default(created_at)
// @Param order_dir query string false "Order direction (asc/desc)" default(desc)
// @Success 200 {object} dto.GetRolesResponse
// @Router /roles [get]
func (h *RolesHandler) GetRoles(c echo.Context) error {
	var req dto.GetRolesRequest

	// Bind query parameters
	if err := c.Bind(&req); err != nil {
		logger.Error(
			"failed to bind get roles request",
			"ip", c.RealIP(),
			"err", err,
		)
		return c.JSON(
			http.StatusBadRequest,
			map[string]string{"error": "Invalid request parameters"},
		)
	}

	// Get roles from usecase
	result, err := h.rolesUC.GetAllRoles(req)
	if err != nil {
		logger.Error(
			"failed to get roles",
			"ip", c.RealIP(),
			"err", err,
		)
		return c.JSON(
			http.StatusInternalServerError,
			map[string]string{"error": err.Error()},
		)
	}

	return c.JSON(http.StatusOK, result)
}
