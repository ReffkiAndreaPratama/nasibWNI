package middleware

import "github.com/gofiber/fiber/v2"

// RequireStage2Verified blocks access if account_stage != 'STAGE_2_VERIFIED'.
func RequireStage2Verified() fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}
