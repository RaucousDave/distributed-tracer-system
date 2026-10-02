package main

import (
	handler "github.com/RaucousDave/tracing/service/api-gateway/handlers"

	"github.com/gofiber/fiber/v3"
)

func RegisterRoutes(app *fiber.App) {

	api := app.Group("/api/v1")
	api.Post("/transfer", handler.HandleTransfer)
	api.Get("/health", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "ok",
		})
	})
}
