package database

import (
	"log"

	"github.com/AdarshGT33/Sysdes_playbook/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(ConnectionString), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	log.Println("Database connected successfullly!!!")

	err = db.AutoMigrate(&models.User{})

	if err != nil {
		return nil, err
	}

	DB = db

	return DB, nil
}
