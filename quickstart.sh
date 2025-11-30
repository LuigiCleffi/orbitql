#!/bin/bash

# OrbitQL Quick Start Script
# This script demonstrates the complete workflow

set -e

echo "🚀 OrbitQL Quick Start Demo"
echo "============================"
echo ""

# Check if OrbitQL is built
if [ ! -f "./orbitql" ]; then
    echo "📦 Building OrbitQL..."
    go build -o orbitql ./cmd/orbitql
    echo "✅ Build complete!"
    echo ""
fi

# Create a demo directory
DEMO_DIR="demo_project"
if [ -d "$DEMO_DIR" ]; then
    echo "🧹 Cleaning up previous demo..."
    rm -rf "$DEMO_DIR"
fi

mkdir -p "$DEMO_DIR"
cd "$DEMO_DIR"

echo "📁 Created demo project directory"
echo ""

# Initialize project
echo "🎬 Step 1: Initialize project"
echo "$ orbitql init"
../orbitql init
echo ""

# Create a more complex schema
echo "📝 Step 2: Creating GraphQL schema..."
cat > schema/schema.graphql << 'EOF'
type User {
  id: ID!
  name: String!
  email: String! @unique
  age: Int
  createdAt: DateTime
  posts: [Post!]!
  comments: [Comment!]!
}

type Post {
  id: ID!
  title: String!
  content: String
  published: Boolean!
  author: User!
  comments: [Comment!]!
  tags: [Tag!]!
  createdAt: DateTime
  updatedAt: DateTime
}

type Comment {
  id: ID!
  content: String!
  author: User!
  post: Post!
  createdAt: DateTime
}

type Tag {
  id: ID!
  name: String! @unique
  posts: [Post!]!
}

enum PostStatus {
  DRAFT
  PUBLISHED
  ARCHIVED
}
EOF

cat schema/schema.graphql
echo ""

# Generate code
echo "⚙️  Step 3: Generate models, services, and resolvers"
echo "$ orbitql generate"
../orbitql generate
echo ""

# Generate migrations
echo "📊 Step 4: Generate database migrations"
echo "$ orbitql migrate gen initial_schema"
../orbitql migrate gen initial_schema
echo ""

# Show generated structure
echo "📂 Generated project structure:"
echo ""
tree -L 3 -I 'go.*' || find . -type f -name "*.go" -o -name "*.sql" | head -20

echo ""
echo "🎉 Demo complete!"
echo ""
echo "Generated files:"
echo "  • app/modules/user/    - User model, service, and resolver"
echo "  • app/modules/post/    - Post model, service, and resolver"
echo "  • app/modules/comment/ - Comment model, service, and resolver"
echo "  • app/modules/tag/     - Tag model, service, and resolver"
echo "  • migrations/          - SQL migration files"
echo ""
echo "📖 Check the migration file:"
echo "  cat migrations/*.sql"
echo ""
echo "🔥 Next steps:"
echo "  1. Review generated Go code in app/modules/"
echo "  2. Set up PostgreSQL database"
echo "  3. Run migrations: psql < migrations/*.sql"
echo "  4. Implement business logic in service files"
echo "  5. Build your GraphQL server"
