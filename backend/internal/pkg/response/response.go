package response

import "github.com/gofiber/fiber/v2"

// Envelope defines the standard JSON response structure.
type Envelope struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

// OK sends a 200 JSON response.
func OK(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(Envelope{
		Success: true,
		Data:    data,
	})
}

// Err sends an error JSON response with the given HTTP status code.
func Err(c *fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(Envelope{
		Success: false,
		Message: msg,
	})
}
