package main

import (
	"log"

	"github.com/RaucousDave/tracing/collector/database"
	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()

	db := database.DbConnect()
	defer db.Close()
	RegisterRoutes(app)
	log.Fatal(app.Listen(":4317"))
}
