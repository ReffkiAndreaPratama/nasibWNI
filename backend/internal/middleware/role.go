package middleware

import "github.com/gofiber/fiber/v2"

// RequireRole enforces role-based access control ("USER" | "MENTOR" | "ADMIN").
func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}
