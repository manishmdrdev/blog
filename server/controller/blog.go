package controller

import (
	"github.com/gofiber/fiber/v3"
)

// Blog list
func BlogList(c fiber.Ctx) error {
	context := fiber.Map{
		"statusText": "ok",
		"msg":        "Blog List",
	}
	c.Status(200)
	return c.JSON(context)
}

// add a blog into database
func BlogCreate(c fiber.Ctx) error {
	context := fiber.Map{
		"statusText": "ok",
		"msg":        "Add a blog",
	}
	c.Status(200)
	return c.JSON(context)
}

// update a blog
func BlotUpdate(c fiber.Ctx) error {
	context := fiber.Map{
		"statusText": "ok",
		"msg":        "update blog",
	}
	c.Status(200)
	return c.JSON(context)
}

// delete a blog
func BlogDelete(c fiber.Ctx) error {
	context := fiber.Map{
		"statusText": "ok",
		"msg":        "Delete Blog for the given ID",
	}
	c.Status(200)
	return c.JSON(context)
}
