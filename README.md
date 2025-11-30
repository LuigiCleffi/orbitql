# 🚀 **OrbitQL**

### *A GraphQL-first application framework for Go — with automatic database modeling, migrations, and code generation.*

OrbitQL is an open-source framework designed to **turn GraphQL schemas into database models, SQL migrations, Go types, and resolver scaffolding** — all from a single command line interface.

Think of it as:
**Prisma + NestJS Architecture + Golang efficiency**
in one unified ecosystem.

OrbitQL's mission is to make building backend applications in Go **fast, structured, type-safe, and extensible**, without ORM bloat or heavy abstractions.

---

## ✨ **Key Features**

* **GraphQL-first development**
  Use `.graphql` schema files to define your entities, relationships, and structure.

* **Automatic database modeling**
  OrbitQL reads your schema → generates full relational models (initially PostgreSQL).

* **Automatic SQL migration generation**
  Schema changes are diffed → SQL migrations are generated.

* **Lightweight GraphQL schema parser**
  Custom-built, minimal, fast parsing without complex dependencies.

* **Intermediate Representation (IR)**
  A structured internal layer used to map schema → database → Go types.

* **Go module scaffolding (NestJS-style)**
  Services, resolvers, and data access layers generated automatically.

* **Custom DB adapters**
  No GORM or ORM overhead.

* **CLI-based workflow**
  A single tool for generation, migrations, scaffolding, and development.

---

## 📦 **Project Structure**

```
orbitql/
│
├── cmd/orbitql/          # CLI Main
│
├── internal/
│   ├── parser/           # Lightweight GraphQL parser
│   ├── ir/               # Intermediate representation (Types, Models, Relations)
│   ├── modelgen/         # Relation resolver + model builder
│   ├── dialect/
│   │   └── postgres/     # Type mapper + SQL generator
│   ├── migrator/         # Migration diff engine + generator
│   ├── codegen/          # Go type generation + resolver scaffolding
│   └── adapters/         # DB adapter interfaces + Postgres adapter
│
├── examples/
└── README.md
```

---

## 🧠 **How OrbitQL Works**

```
GraphQL Schema
       ↓
  Lightweight Parser
       ↓
       AST
       ↓
  Relation Resolver
       ↓
     IR Model
       ↓
 ┌──────────────┬───────────────┬────────────────┐
 │ SQL Migrations │ Go Types       │ Resolvers      │
 │ (DB Modeling)  │ (Models)        │ (Scaffolding)  │
 └──────────────┴───────────────┴────────────────┘
```

OrbitQL treats **GraphQL schema → Database** as a one-way source of truth.

---

## 🚀 **Quick Start**

### Installation

```bash
go install github.com/luigicleffi/orbitql/cmd/orbitql@latest
```

### Initialize a new project

```bash
orbitql init
```

### Define your schema

Create `schema.graphql`:

```graphql
type User {
  id: ID!
  name: String!
  email: String! @unique
  posts: [Post!]!
}

type Post {
  id: ID!
  title: String!
  content: String
  author: User!
}
```

### Generate everything

```bash
orbitql generate
```

This produces:
* Database models
* SQL migrations
* Go types and structs
* Resolver scaffolding
* Service layer code

### Apply migrations

```bash
orbitql migrate apply
```

---

## 📘 **CLI Commands**

| Command | Description |
|---------|-------------|
| `orbitql init` | Initialize a new OrbitQL project |
| `orbitql generate` | Generate models, types, and resolvers from schema |
| `orbitql migrate gen` | Generate SQL migrations from schema changes |
| `orbitql migrate apply` | Apply pending migrations to database |
| `orbitql dev` | Watch mode for development (coming soon) |

---

## 🛠️ **Development Status**

OrbitQL is currently in **active development**. Core components being implemented:

- [x] Project structure
- [ ] GraphQL parser (lexer + parser)
- [ ] Intermediate Representation (IR)
- [ ] Relation resolver
- [ ] PostgreSQL dialect
- [ ] Migration generator
- [ ] Code generation
- [ ] CLI tooling
- [ ] Database adapters

---

## 🤝 **Contributing**

OrbitQL welcomes:
* Feature suggestions
* Bug reports
* Pull requests
* Plugin authors
* Early adopters and testers

---

## 📜 **License**

MIT License - see [LICENSE](LICENSE) for details

---

## 🧩 **Long-Term Vision**

OrbitQL aims to become the **standard for GraphQL-first Go development**, eventually offering:

* MySQL, SQLite, SQLServer support
* Field-level data transformers
* Plugin architecture
* Authentication module generator
* Optional REST scaffolding
* GraphQL stitching
* Schema visualizer
* API playground baked in

---

**Built with ❤️ for the Go and GraphQL communities**
