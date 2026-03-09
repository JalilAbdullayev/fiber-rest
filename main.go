package main

import (
	"go-rest/dal"
	"go-rest/database"
	"go-rest/services"

	"github.com/gofiber/fiber/v3"
)

func main() {
	database.Connect()
	database.DB.AutoMigrate(&dal.Todo{})

	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "Hello World"})
	})

	app.Post("/todos", services.CreateTodo)
	app.Get("/todos", services.GetTodos)
	app.Get("/todos/:id", services.GetTodo)
	app.Put("/todos/:id", services.UpdateTodo)
	app.Delete("todos/:id", services.DeleteTodo)

	app.Listen("localhost:3000")
}
