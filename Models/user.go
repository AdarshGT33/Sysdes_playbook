package Models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primarykey"`
	Username       string    `gorm:"not_null" json:"username"`
	Account_Number uint      `gorm:"not_null;unique" json:"account number"`
	Balance        int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
