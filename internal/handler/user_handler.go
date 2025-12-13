package handler

import (
	stdErrors "errors"
	"strconv"
	"github.com/Nithingowtham129/Age-Calculator/internal/errors"
	"github.com/Nithingowtham129/Age-Calculator/internal/interfaces"
	"github.com/Nithingowtham129/Age-Calculator/internal/logger"
	"github.com/Nithingowtham129/Age-Calculator/internal/models"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type UserHandler struct {
	service interfaces.UserServiceInterface
}

func NewUserHandler(service interfaces.UserServiceInterface) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) RegisterUser(c *fiber.Ctx) error {

	logger.Log.Info("Entered UserHandler.RegisterUSer")
	
	var req models.RegisterUserRequest

	request_id := c.Locals("request_id").(string)

	err := c.BodyParser(&req)
	if err != nil {

		logger.Log.Error("Body parsing failed",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
			"request_id" : request_id,
		})
	}

	err = h.service.RegisterUser(c.Context(), &req)
	if err != nil {
		logger.Log.Info("UserHandle: error occured")
		var appErr *errors.AppError

		if stdErrors.As(err, &appErr) {
			switch appErr.Code {
			case "BAD_REQUEST":
				return c.Status(400).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "ALREADY_EXISTS":
				return c.Status(409).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "UNAUTHORIZED":
				return c.Status(401).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "INTERNAL_ERROR":
				return c.Status(500).JSON(fiber.Map{
					"error": "Internal server error",
					"request_id": request_id,
				})
			}
		}
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "user registered successfully",
		"request_id": request_id,
	})

}

func (h *UserHandler) LoginUser(c *fiber.Ctx) error {

	var req models.LoginRequest

	request_id := c.Locals("request_id").(string)

	err := c.BodyParser(&req)
	if err != nil {
		logger.Log.Error("Body parsing failed",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid request body",
			"request_id": request_id,
		})
	}

	token, err := h.service.LoginUser(c.Context(), &req)
	if err != nil {
		logger.Log.Info("UserHandle.LoginUser: error occured")
		var appErr *errors.AppError

		if stdErrors.As(err, &appErr) {
			switch appErr.Code {
			case "BAD_REQUEST":
				return c.Status(400).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "ALREADY_EXISTS":
				return c.Status(409).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "UNAUTHORIZED":
				return c.Status(401).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "INTERNAL_ERROR":
				return c.Status(500).JSON(fiber.Map{
					"error": "Internal server error",
					"request_id": request_id,
				})
			}
		}

	}
	
	return c.Status(200).JSON(fiber.Map{
		"token": token,
		"message": "login successful",
		"request_id": request_id,
	})

}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {

	var req models.UpdateUserRequest

	user_id := c.Locals("user_id").(float64)
	request_id := c.Locals("request_id").(string)

	err := c.BodyParser(&req)
	if err != nil {
		logger.Log.Error("Body Parsing failed",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error" : err.Error(),
			"request_id": request_id,
		})
	}

	req.Id = uint64(user_id)

	err = h.service.UpdateUser(c.Context(), &req)
	if err != nil {
		logger.Log.Info("UserHandle.LoginUser: error occured")
		var appErr *errors.AppError

		if stdErrors.As(err, &appErr) {
			switch appErr.Code {
			case "BAD_REQUEST":
				return c.Status(400).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "ALREADY_EXISTS":
				return c.Status(409).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "UNAUTHORIZED":
				return c.Status(401).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "INTERNAL_ERROR":
				return c.Status(500).JSON(fiber.Map{
					"error": "Internal server error",
					"request_id": request_id,
				})
			}
		}

	}

	return c.Status(200).JSON(fiber.Map{
		"message" : "data updated successfully",
		"request_id": request_id,
	})
}

func (h *UserHandler) UpdateUserById(c *fiber.Ctx) error {

	var req models.UpdateUserByIdRequest

	user_idf := c.Locals("user_id").(float64)
	user_id  := uint64(user_idf)

	request_id := c.Locals("request_id").(string)

	err := c.BodyParser(&req)
	if err != nil {
		logger.Log.Error("Body parsing failed",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error" : err.Error(),
			"request_id": request_id,
		})
	}

	err = h.service.UpdateUserById(c.Context(), &req, user_id)
	if err != nil {
		logger.Log.Info("UserHandle.UpdateUserById: error occured")
		var appErr *errors.AppError

		if stdErrors.As(err, &appErr) {
			switch appErr.Code {
			case "BAD_REQUEST":
				return c.Status(400).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "ALREADY_EXISTS":
				return c.Status(409).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "UNAUTHORIZED":
				return c.Status(401).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "INTERNAL_ERROR":
				return c.Status(500).JSON(fiber.Map{
					"error": "Internal server error",
					"request_id": request_id,
				})
			}
		}

	}

	return c.Status(201).JSON(fiber.Map{
		"message": "User details updated successfully",
		"request_id": request_id,
	})

}

func (h *UserHandler) GetAllUsers(c *fiber.Ctx) error {

	user_idf := c.Locals("user_id").(float64)
	user_id  := uint64(user_idf)

	request_id := c.Locals("request_id").(string)
	limit := c.Query("limit","200")
	page := c.Query( "page", "0")

	users, err := h.service.GetAllUsers(c.Context(), limit, page, user_id)
	if err != nil {
		logger.Log.Info("UserHandle.GetAllUsers: error occured")
		var appErr *errors.AppError

		if stdErrors.As(err, &appErr) {
			switch appErr.Code {
			case "BAD_REQUEST":
				return c.Status(400).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "ALREADY_EXISTS":
				return c.Status(409).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "UNAUTHORIZED":
				return c.Status(401).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "INTERNAL_ERROR":
				return c.Status(500).JSON(fiber.Map{
					"error": "Internal server error",
					"request_id": request_id,
				})
			}
		}

	}

	return c.Status(200).JSON(fiber.Map{"users:": users,"request_id" : request_id})
}

func (h *UserHandler) ProfileUpdate(c *fiber.Ctx) error {

	var req models.UpdateProfileRequest

	idparam := c.Params("id")
	request_id := c.Locals("request_id").(string)
	user_idf := c.Locals("user_id").(float64)
	user_id := int64(user_idf)

	userID, er := strconv.ParseInt(idparam, 10, 64)
	if er != nil {
		logger.Log.Info("error occured while type casting",
		zap.String("request_id",request_id))
        return c.Status(400).JSON(fiber.Map{"error": "error occured while type casting",
			"request_id" : request_id})
	}

	if user_id != userID {
		logger.Log.Info("User id dosen't match",
		zap.String("request_id",request_id))
		return c.Status(400).JSON(fiber.Map{
			"error" : "User id dosen't match",
			"request_id": request_id})
	}

	if err := c.BodyParser(&req); err != nil {
		logger.Log.Info("Body Parsing failed",
		zap.String("request_id",request_id),
		)
        return c.Status(400).JSON(fiber.Map{"error": "Invalid body"})
    }

	err := h.service.UpdateProfile(c.Context(), userID, &req)
	if err != nil {
		logger.Log.Info("UserHandle.ProfileUpdate: error occured")
		var appErr *errors.AppError

		if stdErrors.As(err, &appErr) {
			switch appErr.Code {
			case "BAD_REQUEST":
				return c.Status(400).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "ALREADY_EXISTS":
				return c.Status(409).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "UNAUTHORIZED":
				return c.Status(401).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "INTERNAL_ERROR":
				return c.Status(500).JSON(fiber.Map{
					"error": "Internal server error",
					"request_id": request_id,
				})
			}
		}

	}

    return c.JSON(fiber.Map{"message": "Profile Address updated successfully..",
		"request_id": request_id})
}


func (h *UserHandler) DeleteById(c *fiber.Ctx) error {
	logger.Log.Info("Entered UserHandler.DeleteById")

	id := c.Params("id")
	request_id := c.Locals("request_id")

	if id == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "id is empty in the url params",
			"request_id": request_id,
		})
	}

	err := h.service.DeleteById(c.Context(), id)
	if err != nil {
		logger.Log.Info("UserHandle.ProfileUpdate: error occured")
		var appErr *errors.AppError

		if stdErrors.As(err, &appErr) {
			switch appErr.Code {
			case "BAD_REQUEST":
				return c.Status(400).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "ALREADY_EXISTS":
				return c.Status(409).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "UNAUTHORIZED":
				return c.Status(401).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "INTERNAL_ERROR":
				return c.Status(500).JSON(fiber.Map{
					"error": "Internal server error",
					"request_id": request_id,
				})
			}
		}
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "User Deleted Successfully",
		"request_id": request_id,
	})
}

func (h *UserHandler) GetHealthz(c *fiber.Ctx) error {
	logger.Log.Info("Entered UserHandler.GetHealthz")

	request_id := c.Locals("request_id")

	err := h.service.GetHealthz(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Internal Server Error",
			"request_id": request_id,
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "OK",
		"request_id": request_id,
	})

}

func (h *UserHandler) GetUserById(c *fiber.Ctx) error {
	logger.Log.Info("Entered UserHandler.GetUserById")

	id := c.Params("id")
	request_id := c.Locals("request_id")
	
	user, err := h.service.GetUserById(c.Context(), id)
	if err != nil {
		logger.Log.Info("UserHandle.GetUserById: error occured")
		var appErr *errors.AppError

		if stdErrors.As(err, &appErr) {
			switch appErr.Code {
			case "NOT_FOUND":
				return c.Status(404).JSON(fiber.Map{
					"error": appErr.Message,
					"request_id": request_id,
				})

			case "INTERNAL_ERROR":
				return c.Status(500).JSON(fiber.Map{
					"error": "Internal server error",
					"request_id": request_id,
				})
			}
		}
	}

	return c.Status(200).JSON(fiber.Map{
		"request_id": request_id,
		"user" : user,
	})

}