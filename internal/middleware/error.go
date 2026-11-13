package middleware

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/xD1111111/Gradewave/internal/validator"
)

type ErrorResponse struct {
	Code    string              `json:"code"`
	Message string              `json:"message"`
	Errors  map[string][]string `json:"errors,omitempty"`
}

type AppError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *AppError) Error() string { return e.Message }

func NewCustomErrorHandler(log *slog.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		if err == nil {
			return nil
		}
		status := http.StatusInternalServerError
		resp := ErrorResponse{Code: "internal_error", Message: "internal server error"}
		if validation, ok := errors.AsType[*validator.ValidationError](err); ok {
			status = http.StatusBadRequest
			resp = ErrorResponse{Code: "validation_error", Message: "validation failed", Errors: validation.Fields}
		} else if appErr, ok := errors.AsType[*AppError](err); ok {
			status = appErr.StatusCode
			resp = ErrorResponse{Code: appErr.Code, Message: appErr.Message}
		} else if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
			status = fiberErr.Code
			message := fiberErr.Message
			if message == "" {
				message = http.StatusText(status)
			}
			resp = ErrorResponse{Code: "http_error", Message: message}
		} else if _, ok := errors.AsType[*fiber.BindError](err); ok {
			status = http.StatusBadRequest
			resp = ErrorResponse{Code: "invalid_request", Message: "invalid request"}
		} else {
			log.Error("request failed", "method", c.Method(), "path", c.Path(), "error", err)
		}
		if err := c.Status(status).JSON(resp); err != nil {
			log.Error("failed to send error response", "error", err)
			return err
		}
		return nil
	}
}
