package routes

import (
	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App) {
	setupHomeRoutes(app)
	setupAPIRoutes(app)
}

func setupHomeRoutes(app *fiber.App) {
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	app.Post("/submit", func(c *fiber.Ctx) error {
		// handle POST data
		return c.SendString("Submitted!")
	})
}

func setupAPIRoutes(app *fiber.App) {
	api := app.Group("/api")
	api.Get("/api", func(c *fiber.Ctx) error {
		return c.SendString("API!")
	})
}
