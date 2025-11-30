package parser

import (
	"fmt"
	"strings"
	"unicode"
)

// TokenType represents the type of token
type TokenType int

const (
	// Special tokens
	TokenEOF TokenType = iota
	TokenIllegal

	// Identifiers and literals
	TokenIdent  // user, Post, String
	TokenString // "hello world"
	TokenInt    // 123
	TokenFloat  // 123.45

	// Keywords
	TokenTypeKeyword  // type
	TokenInterface    // interface
	TokenEnum         // enum
	TokenInput        // input
	TokenScalar       // scalar
	TokenSchema       // schema
	TokenQuery        // query
	TokenMutation     // mutation
	TokenSubscription // subscription
	TokenExtend       // extend
	TokenImplements   // implements
	TokenDirective    // directive
	TokenOn           // on

	// Symbols
	TokenBang     // !
	TokenColon    // :
	TokenEquals   // =
	TokenAt       // @
	TokenPipe     // |
	TokenAmp      // &
	TokenLBrace   // {
	TokenRBrace   // }
	TokenLBracket // [
	TokenRBracket // ]
	TokenLParen   // (
	TokenRParen   // )
	TokenComma    // ,
	TokenEllipsis // ...
)

var tokenTypeNames = map[TokenType]string{
	TokenEOF:          "EOF",
	TokenIllegal:      "ILLEGAL",
	TokenIdent:        "IDENT",
	TokenString:       "STRING",
	TokenInt:          "INT",
	TokenFloat:        "FLOAT",
	TokenTypeKeyword:  "TYPE",
	TokenInterface:    "INTERFACE",
	TokenEnum:         "ENUM",
	TokenInput:        "INPUT",
	TokenScalar:       "SCALAR",
	TokenSchema:       "SCHEMA",
	TokenQuery:        "QUERY",
	TokenMutation:     "MUTATION",
	TokenSubscription: "SUBSCRIPTION",
	TokenExtend:       "EXTEND",
	TokenImplements:   "IMPLEMENTS",
	TokenDirective:    "DIRECTIVE",
	TokenOn:           "ON",
	TokenBang:         "!",
	TokenColon:        ":",
	TokenEquals:       "=",
	TokenAt:           "@",
	TokenPipe:         "|",
	TokenAmp:          "&",
	TokenLBrace:       "{",
	TokenRBrace:       "}",
	TokenLBracket:     "[",
	TokenRBracket:     "]",
	TokenLParen:       "(",
	TokenRParen:       ")",
	TokenComma:        ",",
	TokenEllipsis:     "...",
}

func (t TokenType) String() string {
	if name, ok := tokenTypeNames[t]; ok {
		return name
	}
	return "UNKNOWN"
}

var keywords = map[string]TokenType{
	"type":         TokenTypeKeyword,
	"interface":    TokenInterface,
	"enum":         TokenEnum,
	"input":        TokenInput,
	"scalar":       TokenScalar,
	"schema":       TokenSchema,
	"query":        TokenQuery,
	"mutation":     TokenMutation,
	"subscription": TokenSubscription,
	"extend":       TokenExtend,
	"implements":   TokenImplements,
	"directive":    TokenDirective,
	"on":           TokenOn,
}

// Token represents a lexical token
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

func (t Token) String() string {
	return fmt.Sprintf("%s(%q) at %d:%d", t.Type, t.Literal, t.Line, t.Column)
}

// Lexer tokenizes GraphQL schema input
type Lexer struct {
	input   string
	pos     int  // current position in input
	readPos int  // current reading position (after current char)
	ch      byte // current char under examination
	line    int
	column  int
}

// NewLexer creates a new Lexer instance
func NewLexer(input string) *Lexer {
	l := &Lexer{
		input:  input,
		line:   1,
		column: 0,
	}
	l.readChar()
	return l
}

// readChar advances the position and updates the current character
func (l *Lexer) readChar() {
	if l.readPos >= len(l.input) {
		l.ch = 0 // EOF
	} else {
		l.ch = l.input[l.readPos]
	}

	l.pos = l.readPos
	l.readPos++
	l.column++

	if l.ch == '\n' {
		l.line++
		l.column = 0
	}
}

// peekChar looks ahead at the next character without advancing
func (l *Lexer) peekChar() byte {
	if l.readPos >= len(l.input) {
		return 0
	}
	return l.input[l.readPos]
}

// NextToken returns the next token from the input
func (l *Lexer) NextToken() Token {
	var tok Token

	l.skipWhitespaceAndComments()

	tok.Line = l.line
	tok.Column = l.column

	switch l.ch {
	case 0:
		tok.Type = TokenEOF
		tok.Literal = ""
	case '!':
		tok.Type = TokenBang
		tok.Literal = string(l.ch)
	case ':':
		tok.Type = TokenColon
		tok.Literal = string(l.ch)
	case '=':
		tok.Type = TokenEquals
		tok.Literal = string(l.ch)
	case '@':
		tok.Type = TokenAt
		tok.Literal = string(l.ch)
	case '|':
		tok.Type = TokenPipe
		tok.Literal = string(l.ch)
	case '&':
		tok.Type = TokenAmp
		tok.Literal = string(l.ch)
	case '{':
		tok.Type = TokenLBrace
		tok.Literal = string(l.ch)
	case '}':
		tok.Type = TokenRBrace
		tok.Literal = string(l.ch)
	case '[':
		tok.Type = TokenLBracket
		tok.Literal = string(l.ch)
	case ']':
		tok.Type = TokenRBracket
		tok.Literal = string(l.ch)
	case '(':
		tok.Type = TokenLParen
		tok.Literal = string(l.ch)
	case ')':
		tok.Type = TokenRParen
		tok.Literal = string(l.ch)
	case ',':
		tok.Type = TokenComma
		tok.Literal = string(l.ch)
	case '.':
		if l.peekChar() == '.' {
			ch := l.ch
			l.readChar()
			if l.peekChar() == '.' {
				l.readChar()
				tok.Type = TokenEllipsis
				tok.Literal = string(ch) + ".."
			} else {
				tok.Type = TokenIllegal
				tok.Literal = string(ch) + string(l.ch)
			}
		} else {
			tok.Type = TokenIllegal
			tok.Literal = string(l.ch)
		}
	case '"':
		tok.Type = TokenString
		tok.Literal = l.readString()
		return tok
	default:
		if isLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = lookupIdent(tok.Literal)
			return tok
		} else if isDigit(l.ch) {
			tok.Literal, tok.Type = l.readNumber()
			return tok
		} else {
			tok.Type = TokenIllegal
			tok.Literal = string(l.ch)
		}
	}

	l.readChar()
	return tok
}

// skipWhitespaceAndComments skips whitespace and comments
func (l *Lexer) skipWhitespaceAndComments() {
	for {
		// Skip whitespace
		for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
			l.readChar()
		}

		// Skip comments
		if l.ch == '#' {
			// Single-line comment
			for l.ch != '\n' && l.ch != 0 {
				l.readChar()
			}
			continue
		}

		break
	}
}

// readIdentifier reads an identifier or keyword
func (l *Lexer) readIdentifier() string {
	position := l.pos
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return l.input[position:l.pos]
}

// readNumber reads a numeric literal (int or float)
func (l *Lexer) readNumber() (string, TokenType) {
	position := l.pos
	tokenType := TokenInt

	for isDigit(l.ch) {
		l.readChar()
	}

	// Check for float
	if l.ch == '.' && isDigit(l.peekChar()) {
		tokenType = TokenFloat
		l.readChar() // consume '.'
		for isDigit(l.ch) {
			l.readChar()
		}
	}

	// Check for exponent
	if l.ch == 'e' || l.ch == 'E' {
		tokenType = TokenFloat
		l.readChar()
		if l.ch == '+' || l.ch == '-' {
			l.readChar()
		}
		for isDigit(l.ch) {
			l.readChar()
		}
	}

	return l.input[position:l.pos], tokenType
}

// readString reads a string literal
func (l *Lexer) readString() string {
	var result strings.Builder

	l.readChar() // skip opening "

	for l.ch != '"' && l.ch != 0 {
		if l.ch == '\\' {
			l.readChar()
			switch l.ch {
			case 'n':
				result.WriteByte('\n')
			case 't':
				result.WriteByte('\t')
			case 'r':
				result.WriteByte('\r')
			case '"':
				result.WriteByte('"')
			case '\\':
				result.WriteByte('\\')
			default:
				result.WriteByte(l.ch)
			}
		} else {
			result.WriteByte(l.ch)
		}
		l.readChar()
	}

	l.readChar() // skip closing "

	return result.String()
}

// lookupIdent checks if an identifier is a keyword
func lookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return TokenIdent
}

// isLetter checks if a character is a letter or underscore
func isLetter(ch byte) bool {
	return unicode.IsLetter(rune(ch)) || ch == '_'
}

// isDigit checks if a character is a digit
func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

// Tokenize returns all tokens from the input
func Tokenize(input string) ([]Token, error) {
	lexer := NewLexer(input)
	var tokens []Token

	for {
		tok := lexer.NextToken()
		tokens = append(tokens, tok)

		if tok.Type == TokenEOF {
			break
		}

		if tok.Type == TokenIllegal {
			return nil, fmt.Errorf("illegal token: %s at line %d, column %d", tok.Literal, tok.Line, tok.Column)
		}
	}

	return tokens, nil
}
