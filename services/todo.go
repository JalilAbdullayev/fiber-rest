package services

import (
	"fmt"
	"go-rest/dal"
	"go-rest/types"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

var validate = validator.New()

func CreateTodo(c fiber.Ctx) error {
	t := new(types.TodoCreateDTO)

	if err := c.Bind().Body(t); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Bad Request"})
	}

	if err := validate.Struct(t); err != nil {
		valErr := err.(validator.ValidationErrors)[0]
		message := fmt.Sprintf("Field: '%s', failed on '%s' with your value: '%s'", valErr.Field(), valErr.Tag(), valErr.Value())
		return c.Status(400).JSON(fiber.Map{"message": message})
	}

	newTodo := dal.Todo{
		Title: t.Title,
	}

	if res := dal.CreateTodo(&newTodo); res.Error != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to create todo"})
	}

	return c.JSON(fiber.Map{"message": "Todo created succesfully"})
}

func GetTodos(c fiber.Ctx) error {
	todos := []types.TodoResponse{}

	if res := dal.GetTodos(&todos); res.Error != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to get todos"})
	}

	return c.JSON(todos)
}
