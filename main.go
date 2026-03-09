package main

import (
	"go-rest/dal"
	"go-rest/database"

	"github.com/gofiber/fiber/v3"
)

func main() {
	database.Connect()
	database.DB.AutoMigrate(&dal.Todo{})

	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello World")
	})

	app.Listen("localhost:3000")
}
