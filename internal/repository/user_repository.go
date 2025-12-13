package repository

import (
	"context"
	"database/sql"
	"time"

	appdb "github.com/Nithingowtham129/Age-Calculator/db/sqlc"
	"github.com/Nithingowtham129/Age-Calculator/internal/errors"
	"github.com/Nithingowtham129/Age-Calculator/internal/interfaces"
	"github.com/Nithingowtham129/Age-Calculator/internal/logger"
	"github.com/Nithingowtham129/Age-Calculator/internal/models"
	"github.com/Nithingowtham129/Age-Calculator/internal/utils"
	"go.uber.org/zap"
	// "github.com/Nithingowtham129/Age-Calculator/internal/models"
)

type userRepository struct {
	db *sql.DB
	q  *appdb.Queries
}

func NewUserRepository(db *sql.DB, q *appdb.Queries) interfaces.UserRepositoryInterface {
	return &userRepository{db: db, q: q}
}

func (r *userRepository) RegisterUser(ctx context.Context, req appdb.CreateUserParams) error {
	logger.Log.Info("Entered UserRepository.RegisterUser")

	err := r.q.CreateUser(ctx, req)
	if err != nil {
		logger.Log.Error("Error Creating the user")
		return err
	}

	return nil
}

func (r *userRepository) GetUserRole(ctx context.Context, id uint64) (string, error) {
	logger.Log.Info("Entered UserRepository.GetUserRole")

	role, err := r.q.GetUserRole(ctx, id)
	if err != nil {
		logger.Log.Error("Failed to get user Role")
		return  "", err
	}
	
	return utils.NullStringToString(role), nil
}

func (r *userRepository) GetUserByEmail(ctx context.Context, req string) (*models.GetUserByEmailResponse,error) {
	logger.Log.Info("Entered UserRepository.GetUserByEmail")

	user, err := r.q.GetUserByEmail(ctx, req)
	if err != nil {
		logger.Log.Error("Failed to get User by email")
		return nil, err
	}

	response := &models.GetUserByEmailResponse{
		Id:        int(user.ID),
		Name:      user.Name,
		Email:     user.Email,
		Password: user.Password,
		Role: user.Role.String,
	}

	return response,nil

}

func (r *userRepository) GetAllUsers(ctx context.Context, limit  int32, page int32) ([]*models.GetAllUsersResponse ,error) {
	logger.Log.Info("Entered UserRepository.GetAllUsers")

	params := appdb.GetAllUsersParams{
		Limit : limit,
		Offset  : page,
	}

	users, err := r.q.GetAllUsers(ctx, params)
	if err != nil {
		logger.Log.Error("Failed to get User by email")
		return nil, err
	}

    var response []*models.GetAllUsersResponse

    for _, u := range users {
        res := &models.GetAllUsersResponse{
            Id:        u.ID,
            Email:     u.Email,
            Name:      u.Name,
            Role:      u.Role.String,
            CreatedAt: u.CreatedAt.Time.Format("02-01-2006 15:04:05"),
            UpdatedAt: u.UpdatedAt.Time.Format("02-01-2006 15:04:05"),
            Dob:       u.Dob.Format("02-01-2006"),
        }

        response = append(response, res)
    }


	return response, err

}

func (r *userRepository) UpdateProfile(ctx context.Context, userID int64, parsedDob time.Time, req *models.UpdateProfileRequest) error {
	logger.Log.Info("Entered UserRepository.UpdateProfile")

	tx,err := r.db.BeginTx(ctx,nil)
	if err != nil {
		return err
	}
	
	qtx := r.q.WithTx(tx)

	err = qtx.UpdateUser(ctx, appdb.UpdateUserParams{
		ID: uint64(userID),
		Name: req.Name,
		Dob: parsedDob})
	if err != nil {
		tx.Rollback()
		return err
	}

	err = qtx.UpdateAddressById(ctx, appdb.UpdateAddressByIdParams{
		UserID : uint64(userID),
		Line1 : req.Address.Line1,
		Line2 : utils.StringToNullString(req.Address.Line2),
		City : req.Address.City,
		State : req.Address.State,
		PostalCode: req.Address.PostalCode,
		Country: req.Address.Country,
	})

	if err != nil {
		tx.Rollback()
		return err
	}

	if err = tx.Commit(); err != nil {
		tx.Rollback()
		return err
	}

	return nil
}

func (r *userRepository) UpdateUser(ctx context.Context, req appdb.UpdateUserParams) error {
	logger.Log.Info("Entered UserRepository.UpdateUser")

	err := r.q.UpdateUser(ctx, req)
	if err != nil {
		logger.Log.Error("Failed to update user")
		return err
	}

	return nil
}

func (r *userRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	logger.Log.Info("Entered UserRepository.EmailExists")

	isEmailExist, err := r.q.EmailExists(ctx, email)
	if err != nil {
		logger.Log.Error("Error fetching from db")
		return isEmailExist, err
	}

	return  isEmailExist, err
}

func (r *userRepository) DeleteById(ctx context.Context, id int64) error {
    logger.Log.Info("Entered UserRepository.DeleteById")

    count, err := r.q.UserExists(ctx, uint64(id))
    if err != nil {
        logger.Log.Error("Error checking if user exists", zap.Error(err))
        return err
    }

    if count == 0 {
        logger.Log.Warn("User not found with id", zap.Int64("id", id))
        return errors.BadRequest("User not found")
    }

    err = r.q.DeleteById(ctx, uint64(id))
    if err != nil {
        logger.Log.Error("Error deleting the user", zap.Error(err))
        return err
    }

    return nil
}

func (r *userRepository) GetUserById(ctx context.Context, id uint64) (*models.GetUserByIdResponse, error) {
	logger.Log.Info("Entered UserRepository.GetUserById")

	count, err := r.q.UserExists(ctx, id)
	if err != nil {
		logger.Log.Error("Error checking if user exists", zap.Error(err))
		return nil, errors.Internal("Database error")
	}

	if count == 0 {
		return nil, errors.NotFound("User not found")
	}

	user, err := r.q.GetUserById(ctx, id)
	if err != nil {
		logger.Log.Error("Error fetching user", zap.Error(err))
		return nil, errors.Internal("Failed to fetch user")
	}

	response := &models.GetUserByIdResponse{
		Id:    int(user.ID),
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role.String,
		Dob:   user.Dob.Format("2006-01-02"),
		Age:   0,
	}

	return response, nil
}


func (r *userRepository) GetHealthz(ctx context.Context) error {
	logger.Log.Info("Entered UserRepository.GetHealthz")

	err := r.db.Ping()
	if err != nil {
		return err
	}

	return nil
}