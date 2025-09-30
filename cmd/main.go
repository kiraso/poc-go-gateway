package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/kiraso/poc-go-gateway/internal/metrics"
	"github.com/kiraso/poc-go-gateway/internal/middleware"
	"github.com/kiraso/poc-go-gateway/internal/router"
)

func main() {
	app := fiber.New()

	// Middleware
	app.Use(middleware.RateLimit)
	app.Use(middleware.CacheMiddleware)

	// Routes
	router.SetupRoutes(app)

	// Metrics endpoint
	go metrics.StartPrometheusServer(":9000")

	log.Println("🚀 API Gateway running on :8080")
	app.Listen(":8080")
}
