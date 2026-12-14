package response

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
)

type APIError struct {
	Status  int
	Code    string
	Message string
	Details any
	Cause   error
}

func (e *APIError) Error() string {
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return e.Message
}

func (e *APIError) Unwrap() error { return e.Cause }

func NewError(status int, code, message string, cause error) *APIError {
	return &APIError{Status: status, Code: code, Message: message, Cause: cause}
}

func Validation(details any) *APIError {
	return &APIError{Status: fiber.StatusUnprocessableEntity, Code: "VALIDATION_FAILED", Message: "invalid request", Details: details}
}

func Unauthorized(message string) *APIError {
	return NewError(fiber.StatusUnauthorized, "UNAUTHENTICATED", message, nil)
}

func Forbidden(message string) *APIError {
	return NewError(fiber.StatusForbidden, "FORBIDDEN", message, nil)
}

func NotFound(code, message string) *APIError {
	return NewError(fiber.StatusNotFound, code, message, nil)
}

func Conflict(code, message string, cause error) *APIError {
	return NewError(fiber.StatusConflict, code, message, cause)
}

func Unprocessable(code, message string) *APIError {
	return NewError(fiber.StatusUnprocessableEntity, code, message, nil)
}

func Internal(cause error) *APIError {
	return NewError(fiber.StatusInternalServerError, "INTERNAL_ERROR", "internal server error", cause)
}

func Upstream(code, message string, cause error) *APIError {
	return NewError(fiber.StatusBadGateway, code, message, cause)
}

type clockKey struct{}

// WithClock supplies the server clock for this app without changing global state.
func WithClock(now func() time.Time) fiber.Handler {
	return func(c fiber.Ctx) error {
		c.Locals(clockKey{}, now)
		return c.Next()
	}
}

func ServerTime(c fiber.Ctx) time.Time {
	now, ok := c.Locals(clockKey{}).(func() time.Time)
	if !ok {
		now = time.Now
	}
	return now().UTC()
}

func JSON(c fiber.Ctx, status int, data any) error {
	return c.Status(status).JSON(fiber.Map{"data": data, "meta": fiber.Map{"serverTime": ServerTime(c)}})
}

func ErrorHandler(c fiber.Ctx, err error) error {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		body := fiber.Map{
			"code":      apiErr.Code,
			"message":   apiErr.Message,
			"requestId": c.GetRespHeader("X-Request-ID"),
		}
		if apiErr.Details != nil {
			body["details"] = apiErr.Details
		}
		return c.Status(apiErr.Status).JSON(fiber.Map{"error": body})
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		if fiberErr.Code == fiber.StatusNotFound {
			return ErrorHandler(c, NotFound("NOT_FOUND", "resource not found"))
		}
		return c.Status(fiberErr.Code).JSON(fiber.Map{"error": fiber.Map{
			"code":      "HTTP_ERROR",
			"message":   fiberErr.Message,
			"requestId": c.GetRespHeader("X-Request-ID"),
		}})
	}

	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{
		"code":      "INTERNAL_ERROR",
		"message":   "internal server error",
		"requestId": c.GetRespHeader("X-Request-ID"),
	}})
}
