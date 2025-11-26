package routes

import (
	"database/sql"
	"github.com/gofiber/fiber/v2"
	"github.com/Nithingowtham129/Age-Calculator/internal/handler"
	appdb "github.com/Nithingowtham129/Age-Calculator/db/sqlc"
	"github.com/Nithingowtham129/Age-Calculator/internal/middleware"
)

func Setup(app *fiber.App, db *sql.DB) {

	q := appdb.New(db)

	userHandler := handler.NewUserHandler(db,q)

	// public routes
	app.Post("/RegisterUser", middleware.RequestidMiddleware,userHandler.RegisterUser)
	app.Post("/LoginUser", middleware.RequestidMiddleware,userHandler.LoginUser)

	// prottected routes
	app.Post("/UpdateUser", middleware.RequestidMiddleware,middleware.AuthMiddleware, userHandler.UpdateUser)
	app.Put("/users/:id/profile",middleware.RequestidMiddleware,middleware.AuthMiddleware,userHandler.ProfileUpdate)

	//Admin only routes
	app.Post("/UpdateUserById", middleware.RequestidMiddleware,middleware.AdminMiddleware, userHandler.UpdateUserById)
	app.Get("/GetAllUsers", middleware.RequestidMiddleware,middleware.AdminMiddleware, userHandler.GetAllUsers)

}