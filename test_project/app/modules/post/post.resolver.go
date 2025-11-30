package post

import (
	"context"
	"github.com/google/uuid"
)

// PostResolver handles GraphQL queries and mutations for post
type PostResolver struct {
	service PostService
}

// NewPostResolver creates a new resolver
func NewPostResolver(service PostService) *PostResolver {
	return &PostResolver{
		service: service,
	}
}

// Post resolves a single post by ID
func (r *PostResolver) Post(ctx context.Context, id uuid.UUID) (*Post, error) {
	return r.service.FindByID(ctx, id)
}

// Posts resolves a list of posts
func (r *PostResolver) Posts(ctx context.Context) ([]*Post, error) {
	return r.service.FindAll(ctx)
}

// CreatePost creates a new post
func (r *PostResolver) CreatePost(ctx context.Context, input *CreatePostInput) (*Post, error) {
	return r.service.Create(ctx, input)
}

// UpdatePost updates an existing post
func (r *PostResolver) UpdatePost(ctx context.Context, id uuid.UUID, input *UpdatePostInput) (*Post, error) {
	return r.service.Update(ctx, id, input)
}

// DeletePost deletes a post
func (r *PostResolver) DeletePost(ctx context.Context, id uuid.UUID) (bool, error) {
	err := r.service.Delete(ctx, id)
	return err == nil, err
}
