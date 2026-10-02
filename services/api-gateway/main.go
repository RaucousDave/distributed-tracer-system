package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()
	RegisterRoutes(app)
	log.Fatal(app.Listen(":3001"))
}

