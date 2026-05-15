package handlers

import (
	"time"

	"golang-auth-assignment/database"
	"golang-auth-assignment/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret = []byte("mysecretkey")

// SIGNUP
func Signup(c *fiber.Ctx) error {
	var user models.User

	if err := c.BodyParser(&user); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid input",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), 14)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Password hashing failed",
		})
	}

	user.Password = string(hashedPassword)

	if user.Role == "" {
		user.Role = "user"
	}

	user.ID = database.IDCounter
	database.IDCounter++

	database.Users[user.Email] = user

	return c.JSON(fiber.Map{
		"message": "User created successfully",
	})
}

// LOGIN
func Login(c *fiber.Ctx) error {
	type LoginInput struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var input LoginInput

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid input",
		})
	}

	user, exists := database.Users[input.Email]
	if !exists {
		return c.Status(401).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if err != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "Invalid password",
		})
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID,
		"email": user.Email,
		"role":  user.Role,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Could not generate token",
		})
	}

	return c.JSON(fiber.Map{
		"token": tokenString,
	})
}

// PROFILE
func Profile(c *fiber.Ctx) error {
	user := c.Locals("user")
	return c.JSON(user)
}

// GET USERS (ADMIN ONLY)
func GetUsers(c *fiber.Ctx) error {
	claims := c.Locals("user").(jwt.MapClaims)

	role := claims["role"]

	if role != "admin" {
		return c.Status(403).JSON(fiber.Map{
			"error": "Access denied",
		})
	}

	var users []models.User

	for _, u := range database.Users {
		users = append(users, u)
	}

	return c.JSON(users)
}