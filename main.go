package main

import (
	"filter-pagination-statistic/database"
	"filter-pagination-statistic/handlers"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.Connect()

	app := fiber.New()
	users := app.Group("/users")
	users.Get("/", handlers.GetUsers)
	users.Get("/pagination", handlers.GetUsersPaginated)
	users.Get("/filter", handlers.GetUsersByName)
	users.Get("/sort", handlers.GetUsersSorted)
	users.Get("/:id", handlers.GetUserID)
	users.Patch("/:id", handlers.UpdateUser)
	users.Post("/", handlers.CreateUser)
	users.Delete("/:id", handlers.DeleteUser)
	users.Put("/:id", handlers.ReplaceUser)

	app.Listen(":7000")
}
