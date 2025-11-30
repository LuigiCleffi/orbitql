package post

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// PostService defines the business logic for post
type PostService interface {
	FindByID(ctx context.Context, id uuid.UUID) (*Post, error)
	FindAll(ctx context.Context) ([]*Post, error)
	Create(ctx context.Context, input *CreatePostInput) (*Post, error)
	Update(ctx context.Context, id uuid.UUID, input *UpdatePostInput) (*Post, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type postServiceImpl struct {
	// TODO: Add repository dependency
}

// NewPostService creates a new post service
func NewPostService() PostService {
	return &postServiceImpl{}
}

func (s *postServiceImpl) FindByID(ctx context.Context, id uuid.UUID) (*Post, error) {
	// TODO: Implement FindByID
	return nil, fmt.Errorf("not implemented")
}

func (s *postServiceImpl) FindAll(ctx context.Context) ([]*Post, error) {
	// TODO: Implement FindAll
	return nil, fmt.Errorf("not implemented")
}

func (s *postServiceImpl) Create(ctx context.Context, input *CreatePostInput) (*Post, error) {
	// TODO: Implement Create
	return nil, fmt.Errorf("not implemented")
}

func (s *postServiceImpl) Update(ctx context.Context, id uuid.UUID, input *UpdatePostInput) (*Post, error) {
	// TODO: Implement Update
	return nil, fmt.Errorf("not implemented")
}

func (s *postServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {
	// TODO: Implement Delete
	return fmt.Errorf("not implemented")
}

// CreatePostInput defines the input for creating a post
type CreatePostInput struct {
	Title     string     `json:"title"`
	Content   *string    `json:"content"`
	Published bool       `json:"published"`
	CreatedAt *time.Time `json:"createdAt"`
	UpdatedAt *time.Time `json:"updatedAt"`
	AuthorId  *uuid.UUID `json:"authorId"`
}

// UpdatePostInput defines the input for updating a post
type UpdatePostInput struct {
	Title     *string    `json:"title"`
	Content   *string    `json:"content"`
	Published *bool      `json:"published"`
	CreatedAt *time.Time `json:"createdAt"`
	UpdatedAt *time.Time `json:"updatedAt"`
	AuthorId  *uuid.UUID `json:"authorId"`
}
