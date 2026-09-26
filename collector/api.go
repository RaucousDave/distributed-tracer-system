package main

import (
	"github.com/RaucousDave/tracing/collector/handler"
	"github.com/gofiber/fiber/v3"
)

func RegisterRoutes(app *fiber.App) {

	api := app.Group("/api/v1")
	api.Post("/collect", handler.InsertSpanHandler)
	api.Get("/health", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "ok",
		})
	})
}
