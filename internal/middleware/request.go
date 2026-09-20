package middleware

import (
	"errors"
	"runtime/debug"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/rs/zerolog"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

const RequestIDHeader = "X-Request-ID"

func RequestID() fiber.Handler {
	return requestid.New(requestid.Config{Header: RequestIDHeader})
}

func GetRequestID(c fiber.Ctx) string { return requestid.FromContext(c) }

func Logging(log zerolog.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		started := time.Now()
		err := c.Next()
		status := c.Response().StatusCode()
		var apiErr *response.APIError
		if errors.As(err, &apiErr) {
			status = apiErr.Status
		}
		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			status = fiberErr.Code
		}
		event := log.Info()
		if status >= 500 {
			event = log.Error()
		} else if status >= 400 {
			event = log.Warn()
		} else if err != nil {
			event = log.Error()
		}
		if err != nil {
			event = event.Err(err)
		}
		event.Str("request_id", GetRequestID(c)).Str("method", c.Method()).
			Str("path", c.Path()).Int("status", status).Dur("latency", time.Since(started)).Msg("http_request")
		return err
	}
}

func Recovery(log zerolog.Logger) fiber.Handler {
	return func(c fiber.Ctx) (err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Error().Str("request_id", GetRequestID(c)).Interface("panic", recovered).
					Bytes("stack", debug.Stack()).Msg("panic recovered")
				err = response.Internal(nil)
			}
		}()
		return c.Next()
	}
}
