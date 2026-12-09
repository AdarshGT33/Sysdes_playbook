package database

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var ConnectionString string

func InitDB() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading env variables")
	}

	ConnectionString = os.Getenv("DATABASE_URL")

	if ConnectionString == "" {
		log.Fatal("connection string is empty")
	}
}
