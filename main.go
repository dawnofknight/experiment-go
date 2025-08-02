package main

import (
	"experiment-go/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	// Create a new router instance
	routes.Setup(app)

	app.Listen(":3000")
}
