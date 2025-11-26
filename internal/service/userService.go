package service

import (
	"context"
	"database/sql"
	"log"
	"time"

	appdb "github.com/Nithingowtham129/Age-Calculator/db/sqlc"
	"github.com/Nithingowtham129/Age-Calculator/internal/utils"
)

type UserService struct {
	db *sql.DB
    q *appdb.Queries
}

func NewUserService(db *sql.DB,q *appdb.Queries) *UserService {
    return &UserService{db:db, q: q}
}

type AddressRequest struct {
    Line1      string
    Line2      string
    City       string
    State      string
    PostalCode string
    Country    string
}

type UpdateProfileRequest struct {
    Name    string
    Dob     time.Time
    Address AddressRequest
}

func (s *UserService) UpdateProfile(c context.Context, userID int64, req UpdateProfileRequest) error {

	log.Println("Entered Service")

	tx,err := s.db.BeginTx(c,nil)
	if err != nil {
		return err
	}
	
	qtx := s.q.WithTx(tx)

	er := qtx.UpdateUser(c, appdb.UpdateUserParams{
		ID: uint64(userID),
		Name: req.Name,
		Dob: req.Dob})
	if er != nil {
		tx.Rollback()
		return er
	}

	e := qtx.UpdateAddressById(c, appdb.UpdateAddressByIdParams{
		UserID : uint64(userID),
		Line1 : req.Address.Line1,
		Line2 : utils.StringToNullString(req.Address.Line2),
		City : req.Address.City,
		State : req.Address.State,
		PostalCode: req.Address.PostalCode,
		Country: req.Address.Country,
	})

	if e != nil {
		tx.Rollback()
		return e
	}

	return tx.Commit()
}