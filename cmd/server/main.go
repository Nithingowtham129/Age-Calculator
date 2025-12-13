package main

import (
	"database/sql"
	"log"
	"os"
	"github.com/Nithingowtham129/Age-Calculator/internal/logger"
	"github.com/Nithingowtham129/Age-Calculator/internal/routes"
	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {

	log.Println("Starting server...")

	logger.Init()

    err := godotenv.Load("secret.env") 
	if err!= nil {
		log.Println("error loading env file")
		log.Fatal("error loading env file, closing application: ", err)
	}
	dsn := os.Getenv("DB_DSN")
	log.Println("environment variables loaded successfully")

	db,err := sql.Open("mysql",dsn)
	if err != nil {
		log.Fatal("error opening connection with database: ",err)
	}
	defer db.Close()

	app := fiber.New()
	log.Println("fiber application created successfully")

	log.Println("setting the routes...")
	routes.Setup(app, db)

	app.Listen(":8080")
	log.Println("server is listening on port 8080: ")

}