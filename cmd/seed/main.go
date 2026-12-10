package main

import (
	"log"

	"github.com/AdarshGT33/Sysdes_playbook/database"
	"github.com/AdarshGT33/Sysdes_playbook/seeds"
)

func main() {
	database.InitDB()

	db, er := database.ConnectDB()

	if er != nil {
		log.Fatalf("Db not loaded for seed: %v", er)
	}

	if err := seeds.SeedUsers(db, 100); err != nil {
		log.Fatal("Seeding failed", err)
	}

	log.Println("Successfully seeded users")
}
