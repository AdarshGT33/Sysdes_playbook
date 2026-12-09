package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"main.go/database"
)

func main() {
	database.InitDB()

	db, err := database.ConnectDB()

	if err != nil {
		log.Fatalf("databse initiation failed: %v", err)
	}

	_ = db

	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	r.Run("localhost:3000")
}
