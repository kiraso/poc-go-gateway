package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kiraso/poc-go-gateway/internal/loadbalancer"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/api/service1", func(c *fiber.Ctx) error {
		backend := loadbalancer.GetNextBackend()
		// proxy request (dummy example)
		return c.SendString("Forwarded to: " + backend)
	})
}
