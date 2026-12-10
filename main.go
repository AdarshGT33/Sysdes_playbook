package main

import (
	"log"

	"github.com/AdarshGT33/Sysdes_playbook/database"
	"github.com/AdarshGT33/Sysdes_playbook/handler"
	"github.com/gin-gonic/gin"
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
	r.GET("/check_balance", handler.CheckBalance)

	r.Run("localhost:3000")
}
