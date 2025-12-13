package service

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	appdb "github.com/Nithingowtham129/Age-Calculator/db/sqlc"
	"github.com/Nithingowtham129/Age-Calculator/internal/errors"
	"github.com/Nithingowtham129/Age-Calculator/internal/interfaces"
	"github.com/Nithingowtham129/Age-Calculator/internal/logger"
	"github.com/Nithingowtham129/Age-Calculator/internal/models"
	"github.com/Nithingowtham129/Age-Calculator/internal/utils"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type userService struct {
	repo interfaces.UserRepositoryInterface
}

func NewUserService(repo interfaces.UserRepositoryInterface) interfaces.UserServiceInterface {
	return &userService{repo: repo}
}

func (s *userService) RegisterUser(c context.Context, req *models.RegisterUserRequest) error {
	logger.Log.Info("Entered UserService.RegisterUser")

	roles := []string{"admin", "user"}
	role := strings.ToLower(req.Role)

	if !slices.Contains(roles, role) {
		logger.Log.Warn("Role can either be admin or user")
		return errors.BadRequest("Role can either be admin or user")
	}

	validate := validator.New()
	err := validate.Struct(req)
	if err != nil {
		logger.Log.Warn("Validation failed")
		return errors.BadRequest("Validation Failed...")
	}

	isEmailExist, err := s.repo.EmailExists(c, req.Email)
	if err != nil {
		logger.Log.Error("Failed to fetch check emailexist")
		return errors.Internal("Failed to fetch check emailexist")
	}
	if isEmailExist {
		logger.Log.Warn("Email already exist")
		return errors.AlreadyExists("Email already exist")
	}

	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		logger.Log.Error("Error parsing the dob")
		return errors.BadRequest("Dob parsing failed, expected ->  YYYY-MM-DD format")
	}

	today := time.Now()

	if dob.Unix() > today.Unix() {
		logger.Log.Warn("Dob cannot be in the future")
		return errors.BadRequest("Dob cannot be in the future")
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		logger.Log.Error("Failed to hash password")
		return errors.Internal("Failed to hash password")
	}

	params := appdb.CreateUserParams{
	Email:    req.Email,
	Password: hash,
	Name:     req.Name,
	Role:     utils.StringToNullString(req.Role),
	Dob:      dob,
	}

	err = s.repo.RegisterUser(c, params)
	if err != nil { 
		logger.Log.Error("UserService: Failed to store in the database")
		return errors.Internal("Failed to create user in the db")
	}

	return nil
}

func (s *userService) LoginUser(c context.Context, req *models.LoginRequest) (string, error) {
	logger.Log.Info("Entered UserService.LoginUser")

	validate := validator.New()
	err := validate.Struct(req)
	if err != nil {
		logger.Log.Warn("Validation Failed")
		return "", errors.BadRequest("Validation Failed...")
	}

	isEmailExist, err := s.repo.EmailExists(c, req.Email)
	if err != nil {
		logger.Log.Error("Failed to check existing email in the database")
		return "", errors.Internal("Failed to check existing email in the database")
	}
	if !isEmailExist {
		logger.Log.Error("email does not exists, register pls")
		return "", errors.BadRequest("Invalid email")
	}

	user, err := s.repo.GetUserByEmail(c, req.Email)
	if err != nil {
		logger.Log.Error("Failed to get user by email")
		return "", errors.Internal("Failed to get user by email")
	}

	password_matches := utils.CheckPasswordHash(req.Password, user.Password)
	if !password_matches {
		logger.Log.Warn("Invalid password")
		return "", errors.BadRequest("Password is incorrect")
	}

	token, err := utils.GenerateJWT(uint64(user.Id), user.Role)
	if err != nil {
		logger.Log.Error("Failed to generate JWT Token")
		return "", errors.Internal("Failed to generate JWT Token")
	}

	return token, nil
}

func (s *userService) UpdateUser(c context.Context, req *models.UpdateUserRequest) error {
	logger.Log.Info("Entered UserService.UpdateUser")

	validate := validator.New()
	err := validate.Struct(req)
	if err != nil {
		logger.Log.Warn("Validation Failed")
		return errors.BadRequest("Validation Failed...")
	}

	parsedDob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		logger.Log.Error("Failed to parse the dob")
		return errors.BadRequest("Dob parsing failed, expected  'YYYY-MM-DD' ")
	}

	todaydate := time.Now()

	if parsedDob.Unix() > todaydate.Unix() {
		logger.Log.Warn("Dob cannot be in the future")
		return errors.BadRequest("Dob cannot be in the future")
	}

	params := appdb.UpdateUserParams{
		Name: req.Name,
		Dob: parsedDob,
		ID: req.Id,
	}
	
	r := s.repo.UpdateUser(c, params)
	if r != nil {
		logger.Log.Error("Failed to update user")
		return errors.Internal("Failed to update user")
	}

	return nil

}

func (s *userService) UpdateUserById(c context.Context, req *models.UpdateUserByIdRequest, user_id uint64) error {
	logger.Log.Info("Entered Userservice.UpdateUserById")

	validate := validator.New()
	err := validate.Struct(req)
	if err != nil {
		logger.Log.Error("Validation Failed")
		return errors.BadRequest("Validation Failed")
	}

	role, err := s.repo.GetUserRole(c, user_id)
	if err != nil {
		logger.Log.Error("Failed to get user role")
		return errors.Internal("Failed to get user role")
	}

	if strings.ToLower(role) != "admin" {
		logger.Log.Error("admin access only")
		return errors.Unauthorized("Admin Access only")
	}

	parsedDob,err := time.Parse("2006-01-02",req.Dob)
	if err != nil {
		logger.Log.Error("parsing dob failed")
		return errors.BadRequest("Parsing Dob failed, expected --> 'YYYY-MM-DD' ")
	}

	today := time.Now()
	if parsedDob.Unix() > today.Unix() {
		logger.Log.Error("dob is invalid")
		return errors.BadRequest("Dob cannot be in the future")
	}

	params := appdb.UpdateUserParams{
		Name: req.Name,
		Dob: parsedDob,
		ID: uint64(req.Id),
	}

	err = s.repo.UpdateUser(c, params)
	if err != nil {
		logger.Log.Error("Failed to update user")
		return err
	}

	return nil

}

func (s *userService) GetAllUsers(c context.Context, l string, p string, id uint64) ([]*models.GetAllUsersResponse, error) {
	logger.Log.Info("Entered UserService.GetAllUsers")

	role, err := s.repo.GetUserRole(c, id)
	if err != nil {
		logger.Log.Error("Failed to get user role")
		return nil, errors.Internal("Failed to get user role")
	}

	if strings.ToLower(role) != "admin" {
		logger.Log.Error("Admin access only")
		return nil, errors.Unauthorized("Admin access only")
	}

	logger.Log.Info("Debugging", zap.Any("limit", l))
	logger.Log.Info("Debugging", zap.Any("page", p))

	limit, err := strconv.Atoi(l)
	if err != nil {
		logger.Log.Error("Error converting string to int")
		return nil, errors.Internal("Error converting string to int")
	}

	page, err := strconv.Atoi(p)
		if err != nil {
		logger.Log.Error("Error converting string to int")
		return nil, errors.Internal("Error converting string to int")
	}

	if limit > 500 {
		limit = 500
	}

	result, err := s.repo.GetAllUsers(c, int32(limit), int32(page))
	if err != nil {
		logger.Log.Error("Failed to get all user")
		return nil, errors.Internal("Failed to get all user")
	}

	return result, nil
	
}

func (s *userService) UpdateProfile(c context.Context, userID int64, req *models.UpdateProfileRequest) error {
	logger.Log.Info("Entered UserService.UpdateProfile")

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		logger.Log.Info("Validation Failed")
		logger.Log.Error(err.Error())
		return errors.BadRequest("Validation Failed")
	}

	parsedDob,err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		logger.Log.Info("Dob Parsing failed")
		return errors.BadRequest("Dob Parsing failed, expected 'YYYY-MM-DD' ")
	}

	if err := s.repo.UpdateProfile(c, userID, parsedDob, req); err != nil {
		logger.Log.Info("Error updating profile")
		return errors.Internal("Failed to update profile")
    }

	return nil 
}

func (s *userService) DeleteById(c context.Context, id string) error {
	logger.Log.Info("Entered UserService.DeleteById")

	user_id, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		logger.Log.Error("Error converting string to int")
		return errors.Internal("Error converting string to int")
	}

	return s.repo.DeleteById(c, user_id)
}

func (s *userService) GetUserById(c context.Context, id string) (*models.GetUserByIdResponse, error) {
	logger.Log.Info("Entered UserService.GetUserById")

	user_id, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		logger.Log.Error("Error converting string to int")
		return nil, errors.Internal("Error converting string to int")
	}

	user, err := s.repo.GetUserById(c, uint64(user_id))
	if err != nil {
		logger.Log.Error("Error fetching the user with id")
		return nil, err
	}

	user.Age = int64(CalculateAge(user.Dob))

	return user, nil
}

func (s *userService) GetHealthz(c context.Context) error {
	logger.Log.Info("Entered UserService.GetHealthz")

	err := s.repo.GetHealthz(c)
	if err != nil {
		return err
	}

	return nil
}


func CalculateAge(dobstr string) int {
	logger.Log.Info("entered age function")

	dob, err := time.Parse("206-01-02", dobstr)
	if err != nil {
		return 0
	}
	
	now := time.Now()
	age := now.Year() - dob.Year()


	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}

	if age < 0 {
		return 0
	}
	
	logger.Log.Info("finished executing function", zap.Int("age", age))

	return age
}