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
		return c.JSON(fiber.Map{"message": "Hello World"})
	})

	type TodoCreate struct {
		Title string
	}

	app.Post("/todos", func(c fiber.Ctx) error {
		t := new(TodoCreate)
		if err := c.Bind().Body(t); err != nil {
			return err
		}

		newTodo := dal.Todo{
			Title: t.Title,
		}

		res := database.DB.Create(&newTodo)
		if res.Error != nil {
			return res.Error
		}

		return c.JSON(fiber.Map{"message": "Todo created succesfully"})
	})

	app.Listen("localhost:3000")
}
