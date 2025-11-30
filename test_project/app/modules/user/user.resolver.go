package user

import (
	"context"
	"github.com/google/uuid"
)

// UserResolver handles GraphQL queries and mutations for user
type UserResolver struct {
	service UserService
}

// NewUserResolver creates a new resolver
func NewUserResolver(service UserService) *UserResolver {
	return &UserResolver{
		service: service,
	}
}

// User resolves a single user by ID
func (r *UserResolver) User(ctx context.Context, id uuid.UUID) (*User, error) {
	return r.service.FindByID(ctx, id)
}

// Users resolves a list of users
func (r *UserResolver) Users(ctx context.Context) ([]*User, error) {
	return r.service.FindAll(ctx)
}

// CreateUser creates a new user
func (r *UserResolver) CreateUser(ctx context.Context, input *CreateUserInput) (*User, error) {
	return r.service.Create(ctx, input)
}

// UpdateUser updates an existing user
func (r *UserResolver) UpdateUser(ctx context.Context, id uuid.UUID, input *UpdateUserInput) (*User, error) {
	return r.service.Update(ctx, id, input)
}

// DeleteUser deletes a user
func (r *UserResolver) DeleteUser(ctx context.Context, id uuid.UUID) (bool, error) {
	err := r.service.Delete(ctx, id)
	return err == nil, err
}
