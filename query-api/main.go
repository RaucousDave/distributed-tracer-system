package main

import (
	"github.com/RaucousDave/tracing/query-api/database"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

func main() {
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		// Allow specific origins, separated by commas
		AllowOrigins: []string{"http://localhost:3000", "https://distributed-tracer-system.vercel.app"},

		// Restrict HTTP methods
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},

		// Expressly state which headers are accepted
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},

		// Allow cookies/credentials to be passed across domains
		AllowCredentials: true,
	}))

	db := database.DbConnect()
	defer db.Close()
	RegisterRoutes(app)
	app.Listen(":8080")
}
