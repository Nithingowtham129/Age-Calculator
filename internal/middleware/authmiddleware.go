package middleware

import (
	"log"
	"errors"
	"strings"
	"go.uber.org/zap"
	"github.com/gofiber/fiber/v2"
	"github.com/Nithingowtham129/Age-Calculator/internal/utils"
	"github.com/Nithingowtham129/Age-Calculator/internal/logger"
	"github.com/google/uuid"
)

func AuthMiddleware(c *fiber.Ctx) error {

	log.Println("Middleware Activated")

	request_id := c.Locals("request_id")

	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Token Missing..",
			"request_id": request_id,
		})
	}
	
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return errors.New("invalid authorization format")
	}

	token := parts[1]

	log.Println("Token fetched successfully: ",token)

	claims, err := utils.ValidateToken(token)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": err.Error(), 
			"request_id": request_id,
		})
	}

	user_id := claims["user_id"]
	role := claims["role"]

	c.Locals("user_id", user_id)
	c.Locals("role", role)

	log.Println("Token Validation Successfull")
	
	return c.Next()
}

func AdminMiddleware(c *fiber.Ctx) error {

	log.Println("Middleware Activated")

	request_id := c.Locals("request_id").(string) 

	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Token Missing..",
			"request_id": request_id,
		})
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return errors.New("invalid authorization format")
	}

	token := parts[1]

	log.Println("Token fetched successfully: ",token)

	claims, err := utils.ValidateToken(token)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": err.Error(),
			"request_id": request_id,
		})
	}

	user_id := claims["user_id"]
	role := claims["role"]

	if strings.ToLower(role.(string)) != "admin" {
		return c.Status(403).JSON(fiber.Map{
			"error": "Admin Access only",
			"request_id": request_id,
		})
	}

	c.Locals("user_id", user_id)
	c.Locals("role", role)

	log.Println("Token Validation Successfull")

	return c.Next()

}

func RequestidMiddleware(c *fiber.Ctx) error {

	request_id := uuid.New().String()
	c.Locals("request_id", request_id)
	c.Set("X-Request-ID", request_id)

	logger.Log.Info("Request started",
	zap.String("request_id", request_id),
	zap.String("method", c.Method()),)

	err := c.Next()

	logger.Log.Info("Request finished",
    zap.String("request_id", request_id),
    zap.String("method", c.Method()),
    zap.Int("status", c.Response().StatusCode()),)

	return err

}