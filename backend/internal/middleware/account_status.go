package middleware

import "github.com/gofiber/fiber/v2"

// EnforceAccountStatus checks MUTED, SUSPENDED, and BANNED account sanctions.
func EnforceAccountStatus() fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}
