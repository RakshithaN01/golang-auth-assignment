package main

import (
	"golang-auth-assignment/handlers"

	"github.com/gofiber/fiber/v2"
	"golang-auth-assignment/middleware"
)

func main() {
	app := fiber.New()

	app.Post("/signup", handlers.Signup)
	app.Post("/login", handlers.Login)
	app.Get("/profile", middleware.Protected(), handlers.Profile)
	app.Get("/users", middleware.Protected(), handlers.GetUsers)
	app.Listen(":3000")
}