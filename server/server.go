package main

import "github.com/gofiber/fiber/v3"

func main() {
	app := fiber.New()

	// create the route
	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Welcome to Blog Application"})
	})
	app.Listen(":8000")
}
