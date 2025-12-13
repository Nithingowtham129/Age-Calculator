package interfaces

import (
	"context"
	"time"

	appdb "github.com/Nithingowtham129/Age-Calculator/db/sqlc"
	"github.com/Nithingowtham129/Age-Calculator/internal/models"
)

type UserServiceInterface interface {

	RegisterUser(ctx context.Context, User *models.RegisterUserRequest) (error)
	LoginUser(ctx context.Context, req *models.LoginRequest) (string, error)
	UpdateUser(ctx context.Context, req *models.UpdateUserRequest) (error)
	UpdateUserById(ctx context.Context, req *models.UpdateUserByIdRequest, id uint64) (error)
	GetAllUsers(ctx context.Context, limit string, page string, id uint64) ([]*models.GetAllUsersResponse, error)
	UpdateProfile(ctx context.Context, userID int64,req *models.UpdateProfileRequest) (error)
	DeleteById(ctx context.Context, id string) (error)
	GetHealthz(ctx context.Context) (error)
	GetUserById(ctx context.Context, id string) (*models.GetUserByIdResponse, error)

}

type UserRepositoryInterface interface {

	RegisterUser(ctx context.Context, User appdb.CreateUserParams) (error)
	EmailExists(ctx context.Context, email string) (bool, error)
	GetUserByEmail(ctx context.Context, email string) (*models.GetUserByEmailResponse, error)
	UpdateUser(ctx context.Context, User appdb.UpdateUserParams) (error)
	GetUserRole(ctx context.Context, id uint64) (string, error)
	GetAllUsers(ctx context.Context, limit int32, page int32) ([]*models.GetAllUsersResponse, error)
	UpdateProfile(ctx context.Context, userID int64, parsedDob time.Time, req *models.UpdateProfileRequest) (error)
	DeleteById(ctx context.Context, id int64) (error)
	GetHealthz(ctx context.Context) (error)
	GetUserById(ctx context.Context, id uint64) (*models.GetUserByIdResponse, error)

}