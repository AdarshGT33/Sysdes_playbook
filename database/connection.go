package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"main.go/Models"
)

var DB *gorm.DB

func ConnectDB() (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(ConnectionString), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	log.Println("Database connected successfullly!!!")

	err = db.AutoMigrate(&Models.User{})

	if err != nil {
		return nil, err
	}

	DB = db

	return DB, nil
}
