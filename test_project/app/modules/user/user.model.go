package user

import (
	"time"
	"github.com/google/uuid"
)

// User represents a user entity
type User struct {
	id uuid.UUID `db:"id" json:"id"`
	name string `db:"name" json:"name"`
	email string `db:"email" json:"email"`
	createdAt *time.Time `db:"created_at" json:"createdAt"`
}

// TableName returns the table name for User
func (User) TableName() string {
	return "user"
}
