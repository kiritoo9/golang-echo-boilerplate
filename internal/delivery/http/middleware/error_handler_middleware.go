package middleware

import (
	"wekomerz-backend/pkg/errors"
	"wekomerz-backend/pkg/response"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

// ErrorHandlerMiddleware handles all errors and returns consistent error responses
func ErrorHandlerMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := next(c)

			// No error occurred
			if err == nil {
				return nil
			}

			// Handle AppError
			if appErr, ok := err.(*errors.AppError); ok {
				return response.ErrorWithCode(c, appErr.Message, appErr.Code, appErr.StatusCode, appErr.Details)
			}

			// Handle validation errors
			if validationErr, ok := err.(validator.ValidationErrors); ok {
				return response.BadRequest(c, errors.GetValidationErrors(validationErr))
			}

			// Handle Echo HTTPError
			if httpErr, ok := err.(*echo.HTTPError); ok {
				return c.JSON(httpErr.Code, map[string]interface{}{
					"success": false,
					"error": map[string]interface{}{
						"code":    "HTTP_ERROR",
						"message": httpErr.Message,
					},
				})
			}

			// Handle unknown errors
			return response.InternalError(c, "An unexpected error occurred")
		}
	}
}
