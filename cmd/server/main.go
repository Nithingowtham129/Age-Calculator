package main

import (
	"database/sql"
	"log"
	"fmt"
	"os"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/Nithingowtham129/Age-Calculator/internal/routes"
	_ "github.com/go-sql-driver/mysql"
)

func main() {

	fmt.Println("Hello World")

	// Database connection

	err := godotenv.Load("secret.env") 
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dsn := os.Getenv("DB_DSN") // DB_DSN conatains the password for MySQL connection and other details stored in secret.env file locally in my machine.
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Initialize routes
	r := gin.Default()
	routes.SetupRoutes(r, db)
	log.Println("Server running on http://localhost:8080")
	r.Run(":8080")

}