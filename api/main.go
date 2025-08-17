package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"github.com/paularinzee/url-shortner/routes"
)

func setupRoutes(app *fiber.App) {
	app.Get("/:url", routes.ResolveURL)
	app.Post("/api/v1", routes.ShortenURL)
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system env")
	}

	app := fiber.New()

	// Attach Fiber's request logger middleware
	app.Use(logger.New())

	// Setup routes
	setupRoutes(app)

	// Start server
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "3000" // default fallback
	}

	log.Fatal(app.Listen(":" + port))
}
