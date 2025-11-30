package parser

import (
	"testing"
)

func TestLexer(t *testing.T) {
	input := `
type User {
  id: ID!
  name: String!
  email: String @unique
}
`

	lexer := NewLexer(input)

	tests := []struct {
		expectedType    TokenType
		expectedLiteral string
	}{
		{TokenTypeKeyword, "type"},
		{TokenIdent, "User"},
		{TokenLBrace, "{"},
		{TokenIdent, "id"},
		{TokenColon, ":"},
		{TokenIdent, "ID"},
		{TokenBang, "!"},
		{TokenIdent, "name"},
		{TokenColon, ":"},
		{TokenIdent, "String"},
		{TokenBang, "!"},
		{TokenIdent, "email"},
		{TokenColon, ":"},
		{TokenIdent, "String"},
		{TokenAt, "@"},
		{TokenIdent, "unique"},
		{TokenRBrace, "}"},
		{TokenEOF, ""},
	}

	for i, tt := range tests {
		tok := lexer.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestParser(t *testing.T) {
	input := `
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
`

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parser returned error: %v", err)
	}

	if len(schema.Types) != 2 {
		t.Fatalf("expected 2 types, got %d", len(schema.Types))
	}

	// Check User type
	userType := schema.Types[0]
	if userType.Name != "User" {
		t.Errorf("expected type name 'User', got '%s'", userType.Name)
	}

	if len(userType.Fields) != 4 {
		t.Errorf("expected 4 fields in User, got %d", len(userType.Fields))
	}

	// Check email field has @unique directive
	emailField := userType.Fields[2]
	if emailField.Name != "email" {
		t.Errorf("expected field name 'email', got '%s'", emailField.Name)
	}

	hasUniqueDirective := false
	for _, dir := range emailField.Directives {
		if dir.Name == "unique" {
			hasUniqueDirective = true
			break
		}
	}

	if !hasUniqueDirective {
		t.Error("expected @unique directive on email field")
	}
}
