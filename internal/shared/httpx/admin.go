package httpx

import "github.com/gofiber/fiber/v2"

func NewAdminApp(serviceName string) *fiber.App {
	app := fiber.New()

	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service": serviceName,
			"status":  "ok",
		})
	})

	return app
}
