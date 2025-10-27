package routes

import (
	"database/sql"
	"github.com/gin-gonic/gin"
	"github.com/Nithingowtham129/Age-Calculator/internal/handler"
)

func SetupRoutes(r *gin.Engine, db *sql.DB) {
	userHandler := handler.NewUserHandler(db)

	users := r.Group("/users")
	{
		users.POST("/", userHandler.CreateUser)
		users.GET("/", userHandler.GetAllUsers)
		users.GET("/:id", userHandler.GetUserByID)
		users.PUT("/:id", userHandler.UpdateUser)
	}
}