package database

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ConnectPostgres initializes a connection to the PostgreSQL database using GORM.
// It loads configuration from environment variables and configures connection pooling.
func ConnectPostgres() *gorm.DB {
	// Try to load environment variables from local config file for local workspace execution.
	// We ignore the error because when running inside Docker or production, these variables 
	// are injected directly into the OS environment, and a physical .env file is not present.
	_ = godotenv.Load("configs/.env.local")

	// Construct the Data Source Name (DSN) connection string from environment variables
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_SSLMODE"),
	)

	log.Println("Connecting to PostgreSQL database...")

	// Open a GORM database connection using the official Postgres driver
	db, err := gorm.Open(
		postgres.Open(dsn),
		&gorm.Config{},
	)
	if err != nil {
		log.Fatal("Failed to configure and open GORM connection: ", err)
	}

	log.Println("Database connection successfully established!")
	return db
}
