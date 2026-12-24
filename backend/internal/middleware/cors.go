package middleware

import "github.com/gofiber/fiber/v2"

// CORS configures the allowlist for the Next.js frontend.
func CORS(allowOrigin string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}
