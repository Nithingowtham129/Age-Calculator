package handler

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"
	"github.com/gin-gonic/gin"
	dbpkg "github.com/Nithingowtham129/Age-Calculator/db/sqlc"
)

type UserResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
}

type UserResponseWithAge struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  int    `json:"age"`
}
type UserHandler struct {
	q *dbpkg.Queries
}

func NewUserHandler(db*sql.DB) *UserHandler {
	return &UserHandler{
		q: dbpkg.New(db),
	}
}

// Create User function store user details in the database and returns the created user with auto generated id.
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req struct {
		Name  string `json:"name"`
		DOB   string `json:"dob"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	result, err := h.q.CreateUser(c, dbpkg.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})

	id, err := result.LastInsertId()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, UserResponse{
		ID:   id,
		Name: req.Name,
		DOB:  req.DOB,
	})
}

// GetAllUsers function fetches all users from the database and returns them as a list.
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	users, err := h.q.GetAllUsers(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var userResponses []UserResponse
	for _, user := range users {
		userResponses = append(userResponses, UserResponse{
			ID:   int64(user.ID),
			Name: user.Name,
			DOB:  user.Dob.Format("2006-01-02"),
		})
	}
	c.JSON(http.StatusOK, userResponses)
}

// GetUserByID function fetches a user by ID from the database and returns the user details.

func (h *UserHandler) GetUserByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := h.q.GetUserByID(c, id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, UserResponseWithAge{
		ID:   int64(user.ID),
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
		Age:  calculateAge(user.Dob),
	})

}

// Update User function updates user details in the database by with user ID.
func (h *UserHandler) UpdateUser(c *gin.Context) {

	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req struct {
		Name string `json:"name"`
		DOB  string `json:"dob"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	result, err := h.q.UpdateUser(c, dbpkg.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, UserResponse{
		ID:   int64(id),
		Name: req.Name,
		DOB:  req.DOB,
	})

}

// Helper function to calculate age from date of birth
func calculateAge(dob time.Time) int {
	currentDate := time.Now()
	age := currentDate.Year() - dob.Year()
	if age < 0 {
		return 0
	}
	birthmonth := dob.Month()
	currentmonth := currentDate.Month()
	if currentmonth < birthmonth || (currentmonth == birthmonth && currentDate.Day() < dob.Day()) {
		age--
	}
	return age
}