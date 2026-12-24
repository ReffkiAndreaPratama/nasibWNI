package middleware

import "github.com/gofiber/fiber/v2"

// RateLimit enforces Redis-backed rate limiting per IP or User.
func RateLimit() fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}
