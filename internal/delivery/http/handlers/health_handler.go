package handlers

import (
	"net/http"
	"wecomerz-be/internal/usecase"

	"github.com/labstack/echo/v4"
)

type HealthHandler struct {
	healthUC *usecase.HealthUsecase
}

func NewHealthHandler(
	healthUC *usecase.HealthUsecase,
) *HealthHandler {
	return &HealthHandler{
		healthUC: healthUC,
	}
}

func (h *HealthHandler) Check(c echo.Context) error {
	result := h.healthUC.Check()
	return c.JSON(
		http.StatusOK,
		result,
	)
}
