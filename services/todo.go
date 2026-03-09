package services

import (
	"errors"
	"fmt"
	"go-rest/dal"
	"go-rest/types"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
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

func GetTodo(c fiber.Ctx) error {
	id := c.Params("id")
	d := types.TodoResponse{}
	res := dal.GetTodoById(&d, id)

	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			return c.Status(404).JSON(fiber.Map{"message": "Todo not found"})
		}
		return c.Status(500).JSON(fiber.Map{"message": "Failed to get todo"})
	}

	return c.JSON(d)
}

func UpdateTodo(c fiber.Ctx) error {
	id := c.Params("id")
	t := new(types.TodoUpdateDTO)

	if err := c.Bind().Body(t); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Bad Request"})
	}

	if err := validate.Struct(t); err != nil {
		valErr := err.(validator.ValidationErrors)[0]
		message := fmt.Sprintf("Field: '%s', failed on '%s' with your value: '%s'", valErr.Field(), valErr.Tag(), valErr.Value())
		return c.Status(400).JSON(fiber.Map{"message": message})
	}

	res := dal.UpdateTodo(id, t)

	if res.Error != nil || res.RowsAffected == 0 {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to update todo"})
	}

	return c.JSON(fiber.Map{"message": "Todo updated successfully"})
}

func DeleteTodo(c fiber.Ctx) error {
	id := c.Params("id")

	res := dal.DeleteTodo(id)

	if res.Error != nil || res.RowsAffected == 0 {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to delete todo"})
	}

	return c.JSON(fiber.Map{"message": "Todo deleted successfully"})
}
