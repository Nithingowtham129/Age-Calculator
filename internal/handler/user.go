package handler

import (
	"database/sql"
	"strconv"
	"strings"
	"time"

	appdb "github.com/Nithingowtham129/Age-Calculator/db/sqlc"
	"github.com/Nithingowtham129/Age-Calculator/internal/logger"
	"github.com/Nithingowtham129/Age-Calculator/internal/service"
	"github.com/Nithingowtham129/Age-Calculator/internal/utils"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type UserHandler struct {
	q *appdb.Queries
	service *service.UserService
}

func NewUserHandler(db *sql.DB,q *appdb.Queries) *UserHandler {
	s := service.NewUserService(db, q)
	return &UserHandler{q: q, service: s}
}

func (h *UserHandler) RegisterUser(c *fiber.Ctx) error {
	type Request struct {
		Email	string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=5,max=30"`
		Name    string `json:"name" validate:"required,min=3,max=50,alpha"`
		Role    string `json:"role" validate:"required,min=4,max=5"`
		Dob     string `json:"dob" validate:"required"`
	}
	
	var req Request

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

	validate := validator.New()

	e := validate.Struct(req)
	if e != nil {
		logger.Log.Error("Validation Failed",
            zap.String("request_id", request_id),
            zap.Error(e),)
		return c.Status(400).JSON(fiber.Map{
			"validation error": utils.FormatValidationErrors(e),
			"request_id": request_id,
		})
	}

	isEmailExist, err := h.q.EmailExists(c.Context(), req.Email)
	if err != nil {
		logger.Log.Error("Failed to check existing email",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to check existing email",
			"request_id": request_id,
		})
	}
	if isEmailExist {
		logger.Log.Error("Email already exist",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error": "email already exists, pls login",
			"request_id": request_id,
		})
	}

	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		logger.Log.Error("Invalid Dob",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{"error": "invalid dob","request_id": request_id})
	}
	today := time.Now()

	if dob.Unix() > today.Unix() {
		logger.Log.Error("Dob cannot be in the future",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error": "dob cannot be in future",
			"request_id": request_id,
		})
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		logger.Log.Error("Failed to hash password",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to hash password",
			"request_id": request_id,
		})
	}

	params := appdb.CreateUserParams{
	Email:    req.Email,
	Password: hash,
	Name:     req.Name,
	Role:     utils.StringToNullString(req.Role),
	Dob:      dob,
	}

	err = h.q.CreateUser(c.Context(), params)
	if err != nil {
		logger.Log.Error("Failed to store in the database",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to store user in database",
			"request_id": request_id,
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "user registered successfully",
		"request_id": request_id,
	})

}

func (h *UserHandler) LoginUser(c *fiber.Ctx) error {

	type Request struct {
		Email    string `json:"email" validate:"required,min=5,max=30,email"`
		Password string `json:"password" validate:"required,min=3,max=30"`
	}

	var req Request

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

	validate := validator.New()

	e := validate.Struct(req)

	if e != nil {
		logger.Log.Error("Validation Failed",
            zap.String("request_id", request_id),
            zap.Error(e),)
		return c.Status(400).JSON(fiber.Map{
			"error": utils.FormatValidationErrors(e),
			"request_id": request_id,
		})
	}

	isEmailExist, err := h.q.EmailExists(c.Context(), req.Email)
	if err != nil {
		logger.Log.Error("Failed to check existing email in the database",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to check existing email",
			"request_id": request_id,
		})
	}
	if !isEmailExist {
		logger.Log.Error("email does not exists, register pls",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error": "email does not exists, pls Register",
			"request_id": request_id,
		})
	}

	user,err := h.q.GetUserByEmail(c.Context(), req.Email)
	if err != nil {
		logger.Log.Error("Failed to get user by email",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
			"request_id": request_id,
		})
	}

	password_matches := utils.CheckPasswordHash(req.Password, user.Password)
	if !password_matches {
		logger.Log.Error("Invalid password",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(401).JSON(fiber.Map{
			"error": "invalid password",
			"request_id": request_id,
		})
	}

	token, err := utils.GenerateJWT(user.ID, utils.NullStringToString(user.Role))

	if err != nil {
		logger.Log.Error("Failed to generate JWT Token",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to generate token",
			"request_id": request_id,
		})
	}
	
	return c.Status(200).JSON(fiber.Map{
		"user_id": user.ID,
		"token": token,
		"message": "login successful",
		"request_id": request_id,
	})

}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {

	type Request struct {
		Name string `json:"name"`
		Dob  string `json:"dob"`
	}

	var req Request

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

	if req.Name == "" && req.Dob == "" {
		logger.Log.Error("name and dob cannot be empty",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid request: name or dob must be provided",
			"request_id": request_id,
		})
	}

	parsedDob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		logger.Log.Error("Failed to parse the dob",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid date format, expected YYYY-MM-DD",
			"request_id": request_id,
		})
	}
	todaydate := time.Now()

	if parsedDob.Unix() > todaydate.Unix() {
		logger.Log.Error("Dob cannot be in the future",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error": "dob cannot be in future",
			"request_id": request_id,
		})
	}

	user_id := c.Locals("user_id").(float64)
	userID := uint64(user_id)

	params := appdb.UpdateUserParams{
		Name: req.Name,
		Dob: parsedDob,
		ID: userID,
	}

	r := h.q.UpdateUser(c.Context(), params)
	if r != nil {
		logger.Log.Error("Failed to update user",
            zap.String("request_id", request_id),
            zap.Error(r),)
		return c.Status(500).JSON(fiber.Map{
			"error": r.Error(),
			"request_id": request_id,
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"message" : "data updated successfully",
		"request_id": request_id,
	})
}

func (h *UserHandler) UpdateUserById(c *fiber.Ctx) error {

	type Request struct {
		Id int64 `json:"id" validate:"required"`
		Name string `json:"Name" validate:"min=3,max=50,alpha"`
		Dob string `json:"dob"`
	}
	var req Request 

	request_id := c.Locals("request_id").(string)

	err := c.BodyParser(&req)
	if err != nil {
		logger.Log.Error("Body parsing failed",
            zap.String("request_id", request_id),
            zap.Error(err),)
		c.Status(400).JSON(fiber.Map{
			"error" : err.Error(),
			"request_id": request_id,
		})
	}

	validate := validator.New()

	e := validate.Struct(req)
	if e != nil {
		logger.Log.Error("Validation Failed",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid input format",
			"request_id": request_id,
		})
	}

	if req.Name == "" && req.Dob == "" {
		logger.Log.Error("name or dob must be provided",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid request: name or dob must be provided",
			"request_id": request_id,
		})
	}

	user_idf := c.Locals("user_id").(float64)
	user_id  := uint64(user_idf)
 
	r,err := h.q.GetUserRole(c.Context(),user_id)
	if err != nil {
		logger.Log.Error("Failed to get user role",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
			"request_id": request_id,
		})
	}
	role := utils.NullStringToString(r)

	if strings.ToLower(role) != "admin" {
		logger.Log.Error("admin access only",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(403).JSON(fiber.Map{
			"error": "Admin Access only",
			"request_id": request_id,
		})
	}

	parsedDob,err := time.Parse("2006-01-02",req.Dob)
	if err != nil {
		logger.Log.Error("parsing dob failed",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid dob format: ->  try yyyy-mm-dd",
			"request_id": request_id,
		})
	}

	today := time.Now()
	if parsedDob.Unix() > today.Unix() {
		logger.Log.Error("dob is invalid",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid dob cannot be in the future",
			"request_id": request_id,
		})
	}

	params := appdb.UpdateUserParams{
		Name: req.Name,
		Dob: parsedDob,
		ID: uint64(req.Id),
	}

	er := h.q.UpdateUser(c.Context(), params)
	if er != nil {
		logger.Log.Error("Failed to update user",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(500).JSON(fiber.Map{
			"error": er.Error(),
			"request_id": request_id,
		})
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
 
	r,err := h.q.GetUserRole(c.Context(),user_id)
	if err != nil {
		logger.Log.Error("Failed to get user role",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
			"request_id": request_id,
		})
	}
	role := utils.NullStringToString(r)

	if strings.ToLower(role) != "admin" {
		logger.Log.Error("Admin access only",
            zap.String("request_id", request_id),)
		return c.Status(403).JSON(fiber.Map{
			"error": "Admin Access only",
			"request_id": request_id,
		})
	}

	result, err := h.q.GetAllUsers(c.Context())
	if err != nil {
		logger.Log.Error("Failed to get all user",
            zap.String("request_id", request_id),
            zap.Error(err),)
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
			"request_id": request_id,
		})
	}

	type UserResponse struct {
		Id        uint64 `json:"id"`
		Email     string `json:"email"`
		Name      string `json:"name"`
		Role      string `json:"role"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
		Dob       string `json:"dob"`
	}

	var users []UserResponse

	for _,row := range result {
		users = append(users, UserResponse{
			Id : row.ID,
			Email: row.Email,
			Name: row.Name,
			Role: row.Role.String,
			CreatedAt: row.CreatedAt.Time.Format("01-02-2006 15:04:05"),
			UpdatedAt: row.UpdatedAt.Time.Format("01-02-2006 15:04:05"),
			Dob: row.Dob.Format("01-02-2006"),
		})
	}

	return c.Status(200).JSON(fiber.Map{"users:": users,"request_id" : request_id})
}

func (h *UserHandler) ProfileUpdate(c *fiber.Ctx) error {

	type AddressRequest struct {
		Line1      string `json:"line1" validate:"required,min=5"`
		Line2      string `json:"line2"`
		City       string `json:"city" validate:"required"`
		State      string `json:"state" validate:"required"`
		PostalCode string `json:"postal_code" validate:"required"`
		Country    string `json:"country" validate:"required"`
	}

	type UpdateProfileRequest struct {
    Name    string `json:"name" validate:"required"`
    Dob     string `json:"dob" validate:"required"`
    Address AddressRequest `json:"address"`
	}

	var req UpdateProfileRequest

	idparam := c.Params("id")
	request_id := c.Locals("request_id").(string)

	userID, er := strconv.ParseInt(idparam, 10, 64)
	if er != nil {
		logger.Log.Info("error occured while type casting",
		zap.String("request_id",request_id))
        return c.Status(400).JSON(fiber.Map{"error": "error occured while type casting",
			"request_id" : request_id})
	}

	user_idf := c.Locals("user_id").(float64)
	user_id := int64(user_idf)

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

	validate := validator.New()
	
	if e := validate.Struct(&req); e != nil {
		logger.Log.Info("Validation Failed",
		zap.String("request_id", request_id))
		return c.Status(400).JSON(fiber.Map{
			"error" : utils.FormatValidationErrors(e),
		})
	}

	parsedDob,err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		logger.Log.Info("Dob Parsing failed",
		zap.String("request_id", request_id))
		return c.Status(400).JSON(fiber.Map{
			"error" : err.Error(),
			"request_id": request_id})
	}

	serviceReq := service.UpdateProfileRequest{
        Name: req.Name,
        Dob:  parsedDob,
        Address: service.AddressRequest{
            Line1:      req.Address.Line1,
            Line2:      req.Address.Line2,
            City:       req.Address.City,
            State:      req.Address.State,
            PostalCode: req.Address.PostalCode,
            Country:    req.Address.Country,
        },
    }

	if err := h.service.UpdateProfile(c.Context(), userID, serviceReq); err != nil {
		logger.Log.Info("Error updating profile",
		zap.String("request_id", request_id),)
        return c.Status(500).JSON(fiber.Map{"error": err.Error(),
		"request_id": request_id})
    }

    return c.JSON(fiber.Map{"message": "Profile Address updated successfully..",
		"request_id": request_id})
}