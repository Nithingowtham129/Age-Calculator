package routes

import (
	"database/sql"

	appdb "github.com/Nithingowtham129/Age-Calculator/db/sqlc"
	"github.com/Nithingowtham129/Age-Calculator/internal/handler"
	"github.com/Nithingowtham129/Age-Calculator/internal/middleware"
	"github.com/Nithingowtham129/Age-Calculator/internal/repository"
	"github.com/Nithingowtham129/Age-Calculator/internal/service"
	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App, db *sql.DB) {
	
	q := appdb.New(db)

	repo := repository.NewUserRepository(db, q)
	userService := service.NewUserService(repo)
	userHandler := handler.NewUserHandler(userService)

	// public routes
	app.Post("/RegisterUser", middleware.RequestidMiddleware,userHandler.RegisterUser)
	app.Post("/LoginUser", middleware.RequestidMiddleware,userHandler.LoginUser)
	app.Get("/Healthz", middleware.RequestidMiddleware, userHandler.GetHealthz)

	// prottected routes
	app.Post("/UpdateUser", middleware.RequestidMiddleware,middleware.AuthMiddleware, userHandler.UpdateUser)
	app.Put("/users/:id/profile",middleware.RequestidMiddleware,middleware.AuthMiddleware,userHandler.ProfileUpdate)

	//Admin only routes
	app.Post("/UpdateUserById", middleware.RequestidMiddleware,middleware.AdminMiddleware, userHandler.UpdateUserById)
	app.Get("/GetAllUsers", middleware.RequestidMiddleware,middleware.AdminMiddleware, userHandler.GetAllUsers)
	app.Delete("/DeleteById/:id", middleware.RequestidMiddleware, middleware.AdminMiddleware, userHandler.DeleteById)
	app.Get("/GetUserById/:id", middleware.RequestidMiddleware, middleware.AdminMiddleware, userHandler.GetUserById)

}