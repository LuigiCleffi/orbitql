package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// UserService defines the business logic for user
type UserService interface {
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)
	FindAll(ctx context.Context) ([]*User, error)
	Create(ctx context.Context, input *CreateUserInput) (*User, error)
	Update(ctx context.Context, id uuid.UUID, input *UpdateUserInput) (*User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type userServiceImpl struct {
	// TODO: Add repository dependency
}

// NewUserService creates a new user service
func NewUserService() UserService {
	return &userServiceImpl{}
}

func (s *userServiceImpl) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
	// TODO: Implement FindByID
	return nil, fmt.Errorf("not implemented")
}

func (s *userServiceImpl) FindAll(ctx context.Context) ([]*User, error) {
	// TODO: Implement FindAll
	return nil, fmt.Errorf("not implemented")
}

func (s *userServiceImpl) Create(ctx context.Context, input *CreateUserInput) (*User, error) {
	// TODO: Implement Create
	return nil, fmt.Errorf("not implemented")
}

func (s *userServiceImpl) Update(ctx context.Context, id uuid.UUID, input *UpdateUserInput) (*User, error) {
	// TODO: Implement Update
	return nil, fmt.Errorf("not implemented")
}

func (s *userServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {
	// TODO: Implement Delete
	return fmt.Errorf("not implemented")
}

// CreateUserInput defines the input for creating a user
type CreateUserInput struct {
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	CreatedAt *time.Time `json:"createdAt"`
}

// UpdateUserInput defines the input for updating a user
type UpdateUserInput struct {
	Name      *string    `json:"name"`
	Email     *string    `json:"email"`
	CreatedAt *time.Time `json:"createdAt"`
}
