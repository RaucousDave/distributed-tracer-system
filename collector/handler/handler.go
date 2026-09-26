package handler

import (
	"log"

	"github.com/RaucousDave/tracing/collector/database"
	"github.com/RaucousDave/tracing/collector/types"
	"github.com/gofiber/fiber/v3"
)

func InsertSpanHandler(c fiber.Ctx) error {
	var span types.CreateSpanDto

	if err := c.Bind().Body(&span); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
			"code":  "INVALID_REQUEST",
		})
	}

	if err := database.InsertSpan(span); err != nil {
		log.Println("Error inserting into db: ", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to insert span",
			"code":  "INSERTION_FAILED",
		})

	}

	return c.Status(fiber.StatusCreated).JSON(span)
}
