# Contributing to OrbitQL

Thank you for your interest in contributing to OrbitQL! This document provides guidelines and information for contributors.

## Getting Started

1. **Fork the repository** on GitHub
2. **Clone your fork** locally:
   ```bash
   git clone https://github.com/YOUR_USERNAME/orbitql.git
   cd orbitql
   ```
3. **Create a branch** for your changes:
   ```bash
   git checkout -b feature/your-feature-name
   ```

## Development Setup

### Prerequisites

- Go 1.23 or later
- Git
- PostgreSQL (for testing database adapters)

### Building from Source

```bash
# Install dependencies
go mod download

# Build the CLI
go build -o orbitql ./cmd/orbitql

# Run tests
go test ./...
```

### Project Structure

```
orbitql/
├── cmd/orbitql/          # CLI entry point
├── internal/
│   ├── parser/           # GraphQL lexer and parser
│   ├── ir/               # Intermediate representation
│   ├── modelgen/         # Relation resolution
│   ├── dialect/
│   │   └── postgres/     # PostgreSQL type mapping and SQL generation
│   ├── migrator/         # Migration generation and diffing
│   ├── codegen/          # Go code generation
│   └── adapters/         # Database adapters
├── examples/             # Example projects
└── README.md
```

## Development Guidelines

### Code Style

- Follow standard Go conventions (gofmt, golint)
- Write clear, descriptive comments for exported functions
- Keep functions focused and reasonably sized
- Use meaningful variable names

### Testing

- Write unit tests for new functionality
- Ensure all tests pass before submitting a PR
- Aim for good test coverage of critical paths

Example test:
```go
func TestParser(t *testing.T) {
    input := `type User { id: ID! }`
    parser := parser.NewParser(input)
    schema, err := parser.Parse()
    
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    // ... assertions
}
```

### Commit Messages

Use clear, descriptive commit messages:

- `feat: add support for enum types in parser`
- `fix: correct foreign key generation for self-referencing relations`
- `docs: update README with installation instructions`
- `test: add unit tests for IR builder`

## Areas for Contribution

### High Priority

- **MySQL/SQLite Support**: Implement additional database dialects
- **Migration Application**: Add `migrate apply` functionality
- **Watch Mode**: Implement file watching for `dev` command
- **Error Handling**: Improve error messages and validation

### Medium Priority

- **Additional Directives**: Support more GraphQL directives (@default, @index, etc.)
- **Input Type Validation**: Validate input types more thoroughly
- **Code Generation Templates**: Make generated code customizable
- **Plugin System**: Design and implement plugin architecture

### Documentation

- Improve inline code documentation
- Add more examples
- Create video tutorials
- Write blog posts about usage

## Pull Request Process

1. **Update documentation** if you're changing functionality
2. **Add tests** for new features
3. **Ensure tests pass**: `go test ./...`
4. **Update README** if needed
5. **Submit your PR** with a clear description of changes

### PR Description Template

```markdown
## Description
Brief description of what this PR does

## Changes
- Change 1
- Change 2

## Testing
How to test these changes

## Related Issues
Closes #123
```

## Code Review

All submissions require review. We aim to:
- Respond to PRs within 2-3 days
- Provide constructive feedback
- Work with you to get changes merged

## Questions?

- Open an issue for bugs or feature requests
- Start a discussion for design questions
- Join our community (coming soon)

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

---

Thank you for contributing to OrbitQL! 🚀
