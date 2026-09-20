package middleware

import (
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

func RequireTrustedOrigin(allowedOrigins []string) fiber.Handler {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[strings.ToLower(strings.TrimSuffix(origin, "/"))] = struct{}{}
	}

	return func(c fiber.Ctx) error {
		if c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead || c.Method() == fiber.MethodOptions {
			return c.Next()
		}

		origin := strings.TrimSpace(c.Get(fiber.HeaderOrigin))
		if origin == "" {
			if strings.EqualFold(strings.TrimSpace(c.Get("Sec-Fetch-Site")), "cross-site") {
				return response.Forbidden("cross-site request rejected")
			}
			return c.Next()
		}

		parsed, err := url.Parse(origin)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return response.Forbidden("request origin is not allowed")
		}
		if strings.EqualFold(parsed.Host, c.Host()) {
			return c.Next()
		}
		if _, ok := allowed[strings.ToLower(strings.TrimSuffix(origin, "/"))]; ok {
			return c.Next()
		}
		return response.Forbidden("request origin is not allowed")
	}
}
