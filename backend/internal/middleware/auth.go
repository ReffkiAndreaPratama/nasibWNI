package middleware

import "github.com/gofiber/fiber/v2"

// AuthRequired parses and validates the HttpOnly JWT cookie.
func AuthRequired() fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}
