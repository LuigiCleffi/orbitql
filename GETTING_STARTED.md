# Getting Started with OrbitQL

This guide will walk you through creating your first GraphQL API with OrbitQL.

## Prerequisites

- Go 1.21 or later
- PostgreSQL (optional, for running migrations)
- Git

## Installation

### Option 1: Install from Source

```bash
git clone https://github.com/YOUR_USERNAME/orbitql.git
cd orbitql
go build -o orbitql ./cmd/orbitql
sudo mv orbitql /usr/local/bin/  # Optional: make it globally available
```

### Option 2: Install with go install (once published)

```bash
go install github.com/luigicleffi/orbitql/cmd/orbitql@latest
```

## Your First Project

### Step 1: Initialize a New Project

```bash
mkdir my-blog-api
cd my-blog-api
orbitql init
```

This creates the following structure:

```
my-blog-api/
├── schema/
│   └── schema.graphql      # Your GraphQL schema
├── app/
│   └── modules/            # Generated code goes here
├── migrations/             # SQL migration files
├── .orbitql/              # OrbitQL state (schema snapshots)
└── orbitql.yaml           # Configuration file
```

### Step 2: Define Your Schema

Edit `schema/schema.graphql`:

```graphql
type User {
  id: ID!
  username: String! @unique
  email: String! @unique
  bio: String
  createdAt: DateTime!
  posts: [Post!]!
}

type Post {
  id: ID!
  title: String!
  content: String!
  published: Boolean!
  publishedAt: DateTime
  author: User!
  createdAt: DateTime!
  updatedAt: DateTime!
}
```

### Step 3: Generate Code

```bash
orbitql generate
```

Output:
```
⚙️  Generating models, types, and resolvers...
✅ Generation complete!
   Generated 2 models in app/modules/
```

This creates:
- `app/modules/user/user.model.go`
- `app/modules/user/user.service.go`
- `app/modules/user/user.resolver.go`
- `app/modules/post/post.model.go`
- `app/modules/post/post.service.go`
- `app/modules/post/post.resolver.go`

### Step 4: Generate Migrations

```bash
orbitql migrate gen initial_schema
```

Output:
```
📝 Generating migrations...
✅ Migration generated!
   20231201120000_initial_schema.sql
```

Check the migration:
```bash
cat migrations/*.sql
```

You'll see:
```sql
CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  username text NOT NULL,
  email text NOT NULL,
  bio text,
  created_at timestamp with time zone NOT NULL,
  UNIQUE(username),
  UNIQUE(email)
);

CREATE TABLE posts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  title text NOT NULL,
  content text NOT NULL,
  published boolean NOT NULL,
  published_at timestamp with time zone,
  author_id uuid NOT NULL,
  created_at timestamp with time zone NOT NULL,
  updated_at timestamp with time zone NOT NULL,
  FOREIGN KEY (author_id) REFERENCES users(id)
);

CREATE INDEX idx_posts_author_id ON posts(author_id);
```

### Step 5: Set Up Database

Create a PostgreSQL database:

```bash
createdb my_blog_db
```

Run the migrations:

```bash
psql -d my_blog_db -f migrations/20231201120000_initial_schema.sql
```

### Step 6: Implement Business Logic

Open `app/modules/user/user.service.go` and implement the methods:

```go
package user

import (
    "context"
    "database/sql"
    "github.com/google/uuid"
)

type userServiceImpl struct {
    db *sql.DB
}

func NewUserService(db *sql.DB) UserService {
    return &userServiceImpl{db: db}
}

func (s *userServiceImpl) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
    query := `SELECT id, username, email, bio, created_at FROM users WHERE id = $1`
    
    var user User
    err := s.db.QueryRowContext(ctx, query, id).Scan(
        &user.ID,
        &user.Username,
        &user.Email,
        &user.Bio,
        &user.CreatedAt,
    )
    
    if err == sql.ErrNoRows {
        return nil, fmt.Errorf("user not found")
    }
    if err != nil {
        return nil, err
    }
    
    return &user, nil
}

func (s *userServiceImpl) Create(ctx context.Context, input *CreateUserInput) (*User, error) {
    query := `
        INSERT INTO users (username, email, bio, created_at)
        VALUES ($1, $2, $3, NOW())
        RETURNING id, username, email, bio, created_at
    `
    
    var user User
    err := s.db.QueryRowContext(ctx, query, 
        input.Username, 
        input.Email, 
        input.Bio,
    ).Scan(
        &user.ID,
        &user.Username,
        &user.Email,
        &user.Bio,
        &user.CreatedAt,
    )
    
    if err != nil {
        return nil, err
    }
    
    return &user, nil
}

// Implement other methods: FindAll, Update, Delete...
```

### Step 7: Create GraphQL Server

Create `main.go` in your project root:

```go
package main

import (
    "database/sql"
    "log"
    "net/http"
    
    _ "github.com/lib/pq"
    "github.com/YOUR_USERNAME/my-blog-api/app/modules/user"
    "github.com/YOUR_USERNAME/my-blog-api/app/modules/post"
)

func main() {
    // Connect to database
    db, err := sql.Open("postgres", 
        "host=localhost port=5432 user=postgres dbname=my_blog_db sslmode=disable")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    // Initialize services
    userService := user.NewUserService(db)
    postService := post.NewPostService(db)

    // Initialize resolvers
    userResolver := user.NewUserResolver(userService)
    postResolver := post.NewPostResolver(postService)

    // TODO: Set up GraphQL server with gqlgen or graphql-go
    // For now, just a placeholder HTTP server
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("OK"))
    })

    log.Println("Server running on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

### Step 8: Run Your Server

```bash
go mod init github.com/YOUR_USERNAME/my-blog-api
go mod tidy
go run main.go
```

## Making Schema Changes

### Example: Adding a Comment Model

Edit `schema/schema.graphql`:

```graphql
type User {
  id: ID!
  username: String! @unique
  email: String! @unique
  bio: String
  createdAt: DateTime!
  posts: [Post!]!
  comments: [Comment!]!  # NEW
}

type Post {
  id: ID!
  title: String!
  content: String!
  published: Boolean!
  publishedAt: DateTime
  author: User!
  comments: [Comment!]!  # NEW
  createdAt: DateTime!
  updatedAt: DateTime!
}

# NEW MODEL
type Comment {
  id: ID!
  content: String!
  author: User!
  post: Post!
  createdAt: DateTime!
}
```

Regenerate:

```bash
orbitql generate
orbitql migrate gen add_comments
```

OrbitQL will:
1. Generate `app/modules/comment/` with model, service, resolver
2. Create a migration that adds the `comments` table
3. Add foreign keys for `author_id` and `post_id`

Apply the migration:

```bash
psql -d my_blog_db -f migrations/*_add_comments.sql
```

## Configuration

Edit `orbitql.yaml` to customize:

```yaml
# Database connection
database:
  host: localhost
  port: 5432
  database: my_blog_db
  user: postgres
  password: secret
  sslmode: disable

# Code generation
generation:
  output_dir: app
  package_name: app
  
# Migrations
migrations:
  directory: migrations
  table_name: schema_migrations
```

## Common Patterns

### 1. Timestamps on All Models

```graphql
type User {
  id: ID!
  # ... fields ...
  createdAt: DateTime!
  updatedAt: DateTime!
}
```

### 2. Soft Deletes

```graphql
type User {
  id: ID!
  # ... fields ...
  deletedAt: DateTime  # Nullable
}
```

### 3. Audit Fields

```graphql
type Post {
  id: ID!
  # ... fields ...
  createdBy: User!
  updatedBy: User
}
```

### 4. Many-to-Many Relations

```graphql
type Post {
  id: ID!
  tags: [Tag!]!  # Many-to-many
}

type Tag {
  id: ID!
  name: String!
  posts: [Post!]!  # Many-to-many
}
```

OrbitQL automatically creates a join table `post_tag`.

## Next Steps

### Integrate with GraphQL Server

OrbitQL generates the foundation. Choose a GraphQL library:

**Option 1: gqlgen (recommended)**
```bash
go get github.com/99designs/gqlgen
```

**Option 2: graphql-go**
```bash
go get github.com/graphql-go/graphql
```

### Add Authentication

Implement auth in your services:

```go
func (s *userServiceImpl) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
    // Check authentication
    if !isAuthenticated(ctx) {
        return nil, errors.New("unauthorized")
    }
    // ... rest of implementation
}
```

### Add Validation

Use a validation library:

```go
import "github.com/go-playground/validator/v10"

func (s *userServiceImpl) Create(ctx context.Context, input *CreateUserInput) (*User, error) {
    validate := validator.New()
    if err := validate.Struct(input); err != nil {
        return nil, err
    }
    // ... rest of implementation
}
```

### Write Tests

```go
func TestUserService_FindByID(t *testing.T) {
    // Set up test database
    db := setupTestDB(t)
    defer teardownTestDB(t, db)
    
    service := user.NewUserService(db)
    
    // Create test user
    created, err := service.Create(context.Background(), &user.CreateUserInput{
        Username: "testuser",
        Email: "test@example.com",
    })
    require.NoError(t, err)
    
    // Test FindByID
    found, err := service.FindByID(context.Background(), created.ID)
    require.NoError(t, err)
    assert.Equal(t, "testuser", found.Username)
}
```

## Troubleshooting

### Build Errors

If you get import errors:
```bash
go mod tidy
```

### Schema Parsing Errors

Check your GraphQL syntax:
- All type names must be capitalized
- Field names should be camelCase
- Don't forget `!` for non-nullable fields

### Migration Conflicts

If migrations conflict, you can manually edit the SQL files in `migrations/`.

## Getting Help

- 📖 [Full Documentation](README.md)
- 🐛 [Report Issues](https://github.com/luigicleffi/orbitql/issues)
- 💬 [Discussions](https://github.com/luigicleffi/orbitql/discussions)
- 📧 Email: support@orbitql.dev (coming soon)

## Resources

- [GraphQL Specification](https://spec.graphql.org/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [Go Best Practices](https://golang.org/doc/effective_go)

---

**Happy building! 🚀**
