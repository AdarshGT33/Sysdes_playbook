package seeds

import (
	"fmt"
	"math/rand"

	"github.com/AdarshGT33/Sysdes_playbook/models"
	"gorm.io/gorm"
)

func SeedUsers(db *gorm.DB, count int) error {
	users := make([]models.User, count)

	for i := 0; i < count; i++ {
		users[i] = models.User{
			Username:      fmt.Sprintf("testuser_%d", i+1),
			AccountNumber: uint(100000 + i),
			Balance:       int(rand.Intn(10000)),
			Limit:         3000,
		}
	}
	return db.CreateInBatches(users, 100).Error
}
