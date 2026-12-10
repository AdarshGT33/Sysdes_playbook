package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID            uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primarykey"`
	Username      string    `gorm:"not null" json:"username"`
	AccountNumber uint      `gorm:"column:accountnumber;not null;unique" json:"AccountNumber"`
	Balance       int
	Limit         uint
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
