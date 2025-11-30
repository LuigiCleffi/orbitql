# OrbitQL Examples

This directory contains example projects demonstrating OrbitQL's capabilities.

## Blog Example

A simple blog application with users and posts.

### Schema

Located in `blog/schema.graphql`:

```graphql
type User {
  id: ID!
  name: String!
  email: String! @unique
  createdAt: DateTime
  posts: [Post!]!
}

type Post {
  id: ID!
  title: String!
  content: String
  published: Boolean!
  author: User!
  createdAt: DateTime
  updatedAt: DateTime
}
```

### Running the Example

From the OrbitQL root directory:

```bash
# Build OrbitQL
go build -o orbitql ./cmd/orbitql

# Navigate to the blog example
cd examples/blog

# Initialize the project
../../orbitql init

# Copy the example schema
cp schema.graphql schema/schema.graphql

# Generate code
../../orbitql generate

# Generate migrations
../../orbitql migrate gen initial_schema
```

This will:
1. Parse the GraphQL schema
2. Infer relationships (User has many Posts, Post belongs to User)
3. Generate:
   - Database models (`app/modules/user/user.model.go`, etc.)
   - Service layer (`app/modules/user/user.service.go`, etc.)
   - GraphQL resolvers (`app/modules/user/user.resolver.go`, etc.)
   - SQL migrations (`migrations/TIMESTAMP_initial_schema.sql`)

### Generated Structure

```
blog/
├── schema/
│   └── schema.graphql
├── app/
│   └── modules/
│       ├── user/
│       │   ├── user.model.go
│       │   ├── user.service.go
│       │   └── user.resolver.go
│       └── post/
│           ├── post.model.go
│           ├── post.service.go
│           └── post.resolver.go
├── migrations/
│   └── 20250129120000_initial_schema.sql
└── .orbitql/
    └── schema_state.json
```

### Database Schema

The generated SQL creates:

**users table:**
- id (uuid, primary key)
- name (text, not null)
- email (text, not null, unique)
- created_at (timestamp with time zone)

**posts table:**
- id (uuid, primary key)
- title (text, not null)
- content (text)
- published (boolean, not null)
- author_id (uuid, foreign key → users.id)
- created_at (timestamp with time zone)
- updated_at (timestamp with time zone)

### Relationship Inference

OrbitQL automatically infers:

1. **User → Posts (ONE-TO-MANY)**
   - User type has `posts: [Post!]!` (array)
   - OrbitQL generates no foreign key in users table
   
2. **Post → Author (MANY-TO-ONE)**
   - Post type has `author: User!` (single reference)
   - OrbitQL generates `author_id` foreign key in posts table
   - Creates index on `author_id`

This Prisma-like behavior allows you to define relations from either side and OrbitQL figures out the database structure.
