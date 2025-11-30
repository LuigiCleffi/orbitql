package post

import (
	"time"
	"github.com/google/uuid"
)

// Post represents a post entity
type Post struct {
	id uuid.UUID `db:"id" json:"id"`
	title string `db:"title" json:"title"`
	content *string `db:"content" json:"content"`
	published bool `db:"published" json:"published"`
	createdAt *time.Time `db:"created_at" json:"createdAt"`
	updatedAt *time.Time `db:"updated_at" json:"updatedAt"`
	authorId *uuid.UUID `db:"author_id" json:"authorId"`
}

// TableName returns the table name for Post
func (Post) TableName() string {
	return "post"
}
