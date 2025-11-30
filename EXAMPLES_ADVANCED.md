# OrbitQL Advanced Examples

This document showcases advanced OrbitQL features and patterns.

## Example 1: E-Commerce Platform

### Schema Definition

```graphql
# User management
type User {
  id: ID!
  username: String! @unique
  email: String! @unique
  firstName: String!
  lastName: String!
  role: UserRole!
  createdAt: DateTime!
  updatedAt: DateTime!
  
  # Relations
  orders: [Order!]!
  reviews: [Review!]!
  addresses: [Address!]!
}

enum UserRole {
  CUSTOMER
  ADMIN
  SELLER
}

# Product catalog
type Product {
  id: ID!
  name: String!
  description: String
  price: Float!
  stock: Int!
  sku: String! @unique
  isActive: Boolean!
  createdAt: DateTime!
  
  # Relations
  category: Category!
  reviews: [Review!]!
  orderItems: [OrderItem!]!
  tags: [Tag!]!
}

type Category {
  id: ID!
  name: String! @unique
  slug: String! @unique
  description: String
  
  # Relations
  products: [Product!]!
  parent: Category
  children: [Category!]!
}

# Orders
type Order {
  id: ID!
  orderNumber: String! @unique
  status: OrderStatus!
  totalAmount: Float!
  createdAt: DateTime!
  shippedAt: DateTime
  deliveredAt: DateTime
  
  # Relations
  customer: User!
  items: [OrderItem!]!
  shippingAddress: Address!
}

enum OrderStatus {
  PENDING
  PROCESSING
  SHIPPED
  DELIVERED
  CANCELLED
}

type OrderItem {
  id: ID!
  quantity: Int!
  unitPrice: Float!
  
  # Relations
  order: Order!
  product: Product!
}

# Reviews
type Review {
  id: ID!
  rating: Int!
  title: String!
  comment: String
  createdAt: DateTime!
  
  # Relations
  author: User!
  product: Product!
}

# Address
type Address {
  id: ID!
  street: String!
  city: String!
  state: String!
  zipCode: String!
  country: String!
  isDefault: Boolean!
  
  # Relations
  user: User!
}

# Tagging system (many-to-many)
type Tag {
  id: ID!
  name: String! @unique
  slug: String! @unique
  
  # Relations
  products: [Product!]!
}
```

### What OrbitQL Generates

#### 1. **Inferred Relationships**

- **User ↔ Order** (ONE-TO-MANY)
  - Foreign key `customer_id` in `orders` table
  
- **Order ↔ OrderItem** (ONE-TO-MANY)
  - Foreign key `order_id` in `order_items` table
  
- **Product ↔ OrderItem** (ONE-TO-MANY)
  - Foreign key `product_id` in `order_items` table
  
- **User ↔ Review** (ONE-TO-MANY)
  - Foreign key `author_id` in `reviews` table
  
- **Product ↔ Review** (ONE-TO-MANY)
  - Foreign key `product_id` in `reviews` table
  
- **Product ↔ Tag** (MANY-TO-MANY)
  - Join table `product_tag` with `product_id` and `tag_id`
  
- **Category ↔ Category** (SELF-REFERENCING)
  - Foreign key `parent_id` in `categories` table

#### 2. **Generated Database Schema**

```sql
-- Users table
CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  username TEXT NOT NULL,
  email TEXT NOT NULL,
  first_name TEXT NOT NULL,
  last_name TEXT NOT NULL,
  role TEXT NOT NULL,
  created_at TIMESTAMP WITH TIME ZONE NOT NULL,
  updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
  UNIQUE(username),
  UNIQUE(email)
);

-- Products table
CREATE TABLE products (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name TEXT NOT NULL,
  description TEXT,
  price DOUBLE PRECISION NOT NULL,
  stock INTEGER NOT NULL,
  sku TEXT NOT NULL,
  is_active BOOLEAN NOT NULL,
  category_id uuid NOT NULL,
  created_at TIMESTAMP WITH TIME ZONE NOT NULL,
  UNIQUE(sku),
  FOREIGN KEY (category_id) REFERENCES categories(id)
);

-- Orders table
CREATE TABLE orders (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  order_number TEXT NOT NULL,
  status TEXT NOT NULL,
  total_amount DOUBLE PRECISION NOT NULL,
  customer_id uuid NOT NULL,
  shipping_address_id uuid NOT NULL,
  created_at TIMESTAMP WITH TIME ZONE NOT NULL,
  shipped_at TIMESTAMP WITH TIME ZONE,
  delivered_at TIMESTAMP WITH TIME ZONE,
  UNIQUE(order_number),
  FOREIGN KEY (customer_id) REFERENCES users(id),
  FOREIGN KEY (shipping_address_id) REFERENCES addresses(id)
);

-- Order items (junction table)
CREATE TABLE order_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  quantity INTEGER NOT NULL,
  unit_price DOUBLE PRECISION NOT NULL,
  order_id uuid NOT NULL,
  product_id uuid NOT NULL,
  FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE,
  FOREIGN KEY (product_id) REFERENCES products(id)
);

-- Product-Tag junction table (many-to-many)
CREATE TABLE product_tag (
  product_id uuid NOT NULL,
  tag_id uuid NOT NULL,
  PRIMARY KEY (product_id, tag_id),
  FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE,
  FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
);
```

#### 3. **Generated Go Modules**

```
app/modules/
├── user/
│   ├── user.model.go
│   ├── user.service.go
│   └── user.resolver.go
├── product/
│   ├── product.model.go
│   ├── product.service.go
│   └── product.resolver.go
├── order/
│   ├── order.model.go
│   ├── order.service.go
│   └── order.resolver.go
├── orderitem/
│   ├── orderitem.model.go
│   ├── orderitem.service.go
│   └── orderitem.resolver.go
├── review/
│   ├── review.model.go
│   ├── review.service.go
│   └── review.resolver.go
├── category/
│   ├── category.model.go
│   ├── category.service.go
│   └── category.resolver.go
├── address/
│   ├── address.model.go
│   ├── address.service.go
│   └── address.resolver.go
└── tag/
    ├── tag.model.go
    ├── tag.service.go
    └── tag.resolver.go
```

## Example 2: Social Network

### Schema with Complex Relations

```graphql
type User {
  id: ID!
  handle: String! @unique
  displayName: String!
  bio: String
  avatarUrl: String
  joinedAt: DateTime!
  
  # Relations
  posts: [Post!]!
  comments: [Comment!]!
  likes: [Like!]!
  followers: [Follow!]!
  following: [Follow!]!
}

type Post {
  id: ID!
  content: String!
  imageUrl: String
  createdAt: DateTime!
  editedAt: DateTime
  
  # Relations
  author: User!
  comments: [Comment!]!
  likes: [Like!]!
  tags: [Hashtag!]!
}

type Comment {
  id: ID!
  content: String!
  createdAt: DateTime!
  
  # Relations
  author: User!
  post: Post!
  parent: Comment
  replies: [Comment!]!
}

type Like {
  id: ID!
  createdAt: DateTime!
  
  # Relations
  user: User!
  post: Post!
}

type Follow {
  id: ID!
  createdAt: DateTime!
  
  # Relations
  follower: User!
  following: User!
}

type Hashtag {
  id: ID!
  tag: String! @unique
  
  # Relations
  posts: [Post!]!
}
```

### Key Features Demonstrated

1. **Self-referencing Relations**:
   - `Comment.parent` → `Comment.replies`
   - Allows threaded comments

2. **Multiple Relations to Same Model**:
   - `Follow.follower` → User
   - `Follow.following` → User
   - OrbitQL generates `follower_id` and `following_id`

3. **Activity Tracking**:
   - Like system linking users and posts
   - Timestamp tracking on all relations

## Example 3: Project Management

```graphql
type Organization {
  id: ID!
  name: String! @unique
  slug: String! @unique
  createdAt: DateTime!
  
  # Relations
  projects: [Project!]!
  members: [Member!]!
}

type Member {
  id: ID!
  email: String!
  role: MemberRole!
  joinedAt: DateTime!
  
  # Relations
  organization: Organization!
  user: User!
  assignedTasks: [Task!]!
}

enum MemberRole {
  OWNER
  ADMIN
  MEMBER
  GUEST
}

type Project {
  id: ID!
  name: String!
  description: String
  status: ProjectStatus!
  dueDate: DateTime
  createdAt: DateTime!
  
  # Relations
  organization: Organization!
  boards: [Board!]!
  members: [Member!]!
}

enum ProjectStatus {
  PLANNING
  ACTIVE
  ON_HOLD
  COMPLETED
  ARCHIVED
}

type Board {
  id: ID!
  name: String!
  position: Int!
  
  # Relations
  project: Project!
  columns: [Column!]!
}

type Column {
  id: ID!
  name: String!
  position: Int!
  
  # Relations
  board: Board!
  tasks: [Task!]!
}

type Task {
  id: ID!
  title: String!
  description: String
  priority: Priority!
  dueDate: DateTime
  createdAt: DateTime!
  completedAt: DateTime
  
  # Relations
  column: Column!
  assignee: Member
  attachments: [Attachment!]!
  comments: [TaskComment!]!
  labels: [Label!]!
}

enum Priority {
  LOW
  MEDIUM
  HIGH
  CRITICAL
}

type Label {
  id: ID!
  name: String!
  color: String!
  
  # Relations
  tasks: [Task!]!
}

type Attachment {
  id: ID!
  filename: String!
  url: String!
  uploadedAt: DateTime!
  
  # Relations
  task: Task!
}

type TaskComment {
  id: ID!
  content: String!
  createdAt: DateTime!
  
  # Relations
  task: Task!
  author: Member!
}
```

### Generated Structure Highlights

- **Hierarchical Organization**: Organization → Project → Board → Column → Task
- **Many-to-Many**: Task ↔ Label (join table)
- **Optional Relations**: Task.assignee (nullable foreign key)
- **Nested Resources**: All properly indexed and constrained

## Tips and Best Practices

### 1. **Use Descriptive Names**
```graphql
# Good
type UserProfile { ... }
type OrderHistory { ... }

# Avoid
type UP { ... }
type OH { ... }
```

### 2. **Leverage Directives**
```graphql
type User {
  email: String! @unique    # Creates unique index
  createdAt: DateTime! @default(value: "now()")
}
```

### 3. **Design Normalized Schemas**
```graphql
# Good - Normalized
type Order {
  shippingAddress: Address!
}

type Address {
  street: String!
  city: String!
}

# Avoid - Denormalized
type Order {
  shippingStreet: String!
  shippingCity: String!
}
```

### 4. **Use Enums for Fixed Sets**
```graphql
enum OrderStatus {
  PENDING
  SHIPPED
  DELIVERED
}

type Order {
  status: OrderStatus!  # Better than String!
}
```

## Running These Examples

```bash
# 1. Save schema to file
cat > schema/ecommerce.graphql

# 2. Generate code
orbitql generate

# 3. Generate migrations
orbitql migrate gen ecommerce_schema

# 4. Review generated code
ls -R app/modules/

# 5. Check migration
cat migrations/*.sql
```

## Next Steps

After generation:

1. **Implement Business Logic**: Fill in TODO sections in service files
2. **Add Validation**: Implement input validation in services
3. **Write Tests**: Create unit tests for services
4. **Set Up GraphQL Server**: Integrate with gqlgen or graphql-go
5. **Apply Migrations**: Run SQL files against your database

---

**OrbitQL handles the boilerplate, you focus on the business logic!** 🚀
