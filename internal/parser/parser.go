package parser

import "fmt"

// Schema represents a complete GraphQL schema
type Schema struct {
	Types      []TypeDefinition
	Interfaces []InterfaceDefinition
	Enums      []EnumDefinition
	Inputs     []InputDefinition
	Scalars    []ScalarDefinition
}

// TypeDefinition represents a GraphQL type definition
type TypeDefinition struct {
	Name        string
	Description string
	Fields      []FieldDefinition
	Directives  []Directive
	Implements  []string
}

// InterfaceDefinition represents a GraphQL interface definition
type InterfaceDefinition struct {
	Name        string
	Description string
	Fields      []FieldDefinition
	Directives  []Directive
}

// EnumDefinition represents a GraphQL enum definition
type EnumDefinition struct {
	Name        string
	Description string
	Values      []EnumValue
	Directives  []Directive
}

// EnumValue represents a single enum value
type EnumValue struct {
	Name        string
	Description string
	Directives  []Directive
}

// InputDefinition represents a GraphQL input type
type InputDefinition struct {
	Name        string
	Description string
	Fields      []InputFieldDefinition
	Directives  []Directive
}

// ScalarDefinition represents a GraphQL scalar type
type ScalarDefinition struct {
	Name        string
	Description string
	Directives  []Directive
}

// FieldDefinition represents a field in a type or interface
type FieldDefinition struct {
	Name        string
	Description string
	Type        FieldType
	Arguments   []Argument
	Directives  []Directive
}

// InputFieldDefinition represents a field in an input type
type InputFieldDefinition struct {
	Name         string
	Description  string
	Type         FieldType
	DefaultValue string
	Directives   []Directive
}

// Argument represents a field argument
type Argument struct {
	Name         string
	Type         FieldType
	DefaultValue string
	Directives   []Directive
}

// FieldType represents the type of a field
type FieldType struct {
	Name        string // The base type name (e.g., "String", "User")
	NonNull     bool   // Whether the type is non-nullable (!)
	IsList      bool   // Whether the type is a list ([])
	ListNonNull bool   // Whether list items are non-nullable
}

func (ft FieldType) String() string {
	result := ft.Name
	if ft.IsList {
		if ft.ListNonNull {
			result = result + "!"
		}
		result = "[" + result + "]"
	}
	if ft.NonNull {
		result = result + "!"
	}
	return result
}

// Directive represents a GraphQL directive
type Directive struct {
	Name      string
	Arguments map[string]string
}

// Parser parses GraphQL schema
type Parser struct {
	lexer   *Lexer
	current Token
	peek    Token
	errors  []string
}

// NewParser creates a new Parser instance
func NewParser(input string) *Parser {
	p := &Parser{
		lexer:  NewLexer(input),
		errors: []string{},
	}
	// Read two tokens to initialize current and peek
	p.nextToken()
	p.nextToken()
	return p
}

// Parse parses the GraphQL schema
func (p *Parser) Parse() (*Schema, error) {
	schema := &Schema{
		Types:      []TypeDefinition{},
		Interfaces: []InterfaceDefinition{},
		Enums:      []EnumDefinition{},
		Inputs:     []InputDefinition{},
		Scalars:    []ScalarDefinition{},
	}

	for p.current.Type != TokenEOF {
		switch p.current.Type {
		case TokenTypeKeyword:
			typeDef := p.parseTypeDefinition()
			if typeDef != nil {
				schema.Types = append(schema.Types, *typeDef)
			}
		case TokenInterface:
			interfaceDef := p.parseInterfaceDefinition()
			if interfaceDef != nil {
				schema.Interfaces = append(schema.Interfaces, *interfaceDef)
			}
		case TokenEnum:
			enumDef := p.parseEnumDefinition()
			if enumDef != nil {
				schema.Enums = append(schema.Enums, *enumDef)
			}
		case TokenInput:
			inputDef := p.parseInputDefinition()
			if inputDef != nil {
				schema.Inputs = append(schema.Inputs, *inputDef)
			}
		case TokenScalar:
			scalarDef := p.parseScalarDefinition()
			if scalarDef != nil {
				schema.Scalars = append(schema.Scalars, *scalarDef)
			}
		default:
			p.addError(fmt.Sprintf("unexpected token: %s", p.current.Type))
			p.nextToken()
		}
	}

	if len(p.errors) > 0 {
		return nil, fmt.Errorf("parsing errors: %v", p.errors)
	}

	return schema, nil
}

// parseTypeDefinition parses a type definition
func (p *Parser) parseTypeDefinition() *TypeDefinition {
	if !p.expectToken(TokenTypeKeyword) {
		return nil
	}
	p.nextToken()

	if p.current.Type != TokenIdent {
		p.addError(fmt.Sprintf("expected type name, got %s", p.current.Type))
		return nil
	}

	typeDef := &TypeDefinition{
		Name:       p.current.Literal,
		Fields:     []FieldDefinition{},
		Directives: []Directive{},
		Implements: []string{},
	}

	p.nextToken()

	// Parse implements clause
	if p.current.Type == TokenImplements {
		p.nextToken()
		typeDef.Implements = p.parseImplementsList()
	}

	// Parse directives
	typeDef.Directives = p.parseDirectives()

	// Parse fields
	if !p.expectToken(TokenLBrace) {
		return nil
	}
	p.nextToken()

	for p.current.Type != TokenRBrace && p.current.Type != TokenEOF {
		field := p.parseFieldDefinition()
		if field != nil {
			typeDef.Fields = append(typeDef.Fields, *field)
		}
	}

	if !p.expectToken(TokenRBrace) {
		return nil
	}
	p.nextToken()

	return typeDef
}

// parseInterfaceDefinition parses an interface definition
func (p *Parser) parseInterfaceDefinition() *InterfaceDefinition {
	if !p.expectToken(TokenInterface) {
		return nil
	}
	p.nextToken()

	if p.current.Type != TokenIdent {
		p.addError(fmt.Sprintf("expected interface name, got %s", p.current.Type))
		return nil
	}

	interfaceDef := &InterfaceDefinition{
		Name:       p.current.Literal,
		Fields:     []FieldDefinition{},
		Directives: []Directive{},
	}

	p.nextToken()

	// Parse directives
	interfaceDef.Directives = p.parseDirectives()

	// Parse fields
	if !p.expectToken(TokenLBrace) {
		return nil
	}
	p.nextToken()

	for p.current.Type != TokenRBrace && p.current.Type != TokenEOF {
		field := p.parseFieldDefinition()
		if field != nil {
			interfaceDef.Fields = append(interfaceDef.Fields, *field)
		}
	}

	if !p.expectToken(TokenRBrace) {
		return nil
	}
	p.nextToken()

	return interfaceDef
}

// parseEnumDefinition parses an enum definition
func (p *Parser) parseEnumDefinition() *EnumDefinition {
	if !p.expectToken(TokenEnum) {
		return nil
	}
	p.nextToken()

	if p.current.Type != TokenIdent {
		p.addError(fmt.Sprintf("expected enum name, got %s", p.current.Type))
		return nil
	}

	enumDef := &EnumDefinition{
		Name:       p.current.Literal,
		Values:     []EnumValue{},
		Directives: []Directive{},
	}

	p.nextToken()

	// Parse directives
	enumDef.Directives = p.parseDirectives()

	// Parse values
	if !p.expectToken(TokenLBrace) {
		return nil
	}
	p.nextToken()

	for p.current.Type != TokenRBrace && p.current.Type != TokenEOF {
		if p.current.Type == TokenIdent {
			value := EnumValue{
				Name:       p.current.Literal,
				Directives: []Directive{},
			}
			p.nextToken()
			value.Directives = p.parseDirectives()
			enumDef.Values = append(enumDef.Values, value)
		} else {
			p.addError(fmt.Sprintf("expected enum value, got %s", p.current.Type))
			p.nextToken()
		}
	}

	if !p.expectToken(TokenRBrace) {
		return nil
	}
	p.nextToken()

	return enumDef
}

// parseInputDefinition parses an input definition
func (p *Parser) parseInputDefinition() *InputDefinition {
	if !p.expectToken(TokenInput) {
		return nil
	}
	p.nextToken()

	if p.current.Type != TokenIdent {
		p.addError(fmt.Sprintf("expected input name, got %s", p.current.Type))
		return nil
	}

	inputDef := &InputDefinition{
		Name:       p.current.Literal,
		Fields:     []InputFieldDefinition{},
		Directives: []Directive{},
	}

	p.nextToken()

	// Parse directives
	inputDef.Directives = p.parseDirectives()

	// Parse fields
	if !p.expectToken(TokenLBrace) {
		return nil
	}
	p.nextToken()

	for p.current.Type != TokenRBrace && p.current.Type != TokenEOF {
		field := p.parseInputFieldDefinition()
		if field != nil {
			inputDef.Fields = append(inputDef.Fields, *field)
		}
	}

	if !p.expectToken(TokenRBrace) {
		return nil
	}
	p.nextToken()

	return inputDef
}

// parseScalarDefinition parses a scalar definition
func (p *Parser) parseScalarDefinition() *ScalarDefinition {
	if !p.expectToken(TokenScalar) {
		return nil
	}
	p.nextToken()

	if p.current.Type != TokenIdent {
		p.addError(fmt.Sprintf("expected scalar name, got %s", p.current.Type))
		return nil
	}

	scalarDef := &ScalarDefinition{
		Name:       p.current.Literal,
		Directives: []Directive{},
	}

	p.nextToken()

	// Parse directives
	scalarDef.Directives = p.parseDirectives()

	return scalarDef
}

// parseFieldDefinition parses a field definition
func (p *Parser) parseFieldDefinition() *FieldDefinition {
	if p.current.Type != TokenIdent {
		p.addError(fmt.Sprintf("expected field name, got %s", p.current.Type))
		return nil
	}

	field := &FieldDefinition{
		Name:       p.current.Literal,
		Arguments:  []Argument{},
		Directives: []Directive{},
	}

	p.nextToken()

	// Parse arguments
	if p.current.Type == TokenLParen {
		p.nextToken()
		for p.current.Type != TokenRParen && p.current.Type != TokenEOF {
			arg := p.parseArgument()
			if arg != nil {
				field.Arguments = append(field.Arguments, *arg)
			}
			if p.current.Type == TokenComma {
				p.nextToken()
			}
		}
		if !p.expectToken(TokenRParen) {
			return nil
		}
		p.nextToken()
	}

	// Expect colon
	if !p.expectToken(TokenColon) {
		return nil
	}
	p.nextToken()

	// Parse type
	fieldType := p.parseFieldType()
	if fieldType == nil {
		return nil
	}
	field.Type = *fieldType

	// Parse directives
	field.Directives = p.parseDirectives()

	return field
}

// parseInputFieldDefinition parses an input field definition
func (p *Parser) parseInputFieldDefinition() *InputFieldDefinition {
	if p.current.Type != TokenIdent {
		p.addError(fmt.Sprintf("expected field name, got %s", p.current.Type))
		return nil
	}

	field := &InputFieldDefinition{
		Name:       p.current.Literal,
		Directives: []Directive{},
	}

	p.nextToken()

	// Expect colon
	if !p.expectToken(TokenColon) {
		return nil
	}
	p.nextToken()

	// Parse type
	fieldType := p.parseFieldType()
	if fieldType == nil {
		return nil
	}
	field.Type = *fieldType

	// Parse default value
	if p.current.Type == TokenEquals {
		p.nextToken()
		field.DefaultValue = p.current.Literal
		p.nextToken()
	}

	// Parse directives
	field.Directives = p.parseDirectives()

	return field
}

// parseArgument parses a field argument
func (p *Parser) parseArgument() *Argument {
	if p.current.Type != TokenIdent {
		p.addError(fmt.Sprintf("expected argument name, got %s", p.current.Type))
		return nil
	}

	arg := &Argument{
		Name:       p.current.Literal,
		Directives: []Directive{},
	}

	p.nextToken()

	// Expect colon
	if !p.expectToken(TokenColon) {
		return nil
	}
	p.nextToken()

	// Parse type
	fieldType := p.parseFieldType()
	if fieldType == nil {
		return nil
	}
	arg.Type = *fieldType

	// Parse default value
	if p.current.Type == TokenEquals {
		p.nextToken()
		arg.DefaultValue = p.current.Literal
		p.nextToken()
	}

	return arg
}

// parseFieldType parses a field type with modifiers
func (p *Parser) parseFieldType() *FieldType {
	fieldType := &FieldType{}

	// Check for list
	if p.current.Type == TokenLBracket {
		fieldType.IsList = true
		p.nextToken()

		if p.current.Type != TokenIdent {
			p.addError(fmt.Sprintf("expected type name, got %s", p.current.Type))
			return nil
		}

		fieldType.Name = p.current.Literal
		p.nextToken()

		// Check for non-null list items
		if p.current.Type == TokenBang {
			fieldType.ListNonNull = true
			p.nextToken()
		}

		if !p.expectToken(TokenRBracket) {
			return nil
		}
		p.nextToken()
	} else if p.current.Type == TokenIdent {
		fieldType.Name = p.current.Literal
		p.nextToken()
	} else {
		p.addError(fmt.Sprintf("expected type name, got %s", p.current.Type))
		return nil
	}

	// Check for non-null
	if p.current.Type == TokenBang {
		fieldType.NonNull = true
		p.nextToken()
	}

	return fieldType
}

// parseDirectives parses directive list
func (p *Parser) parseDirectives() []Directive {
	directives := []Directive{}

	for p.current.Type == TokenAt {
		p.nextToken()

		if p.current.Type != TokenIdent {
			p.addError(fmt.Sprintf("expected directive name, got %s", p.current.Type))
			break
		}

		directive := Directive{
			Name:      p.current.Literal,
			Arguments: make(map[string]string),
		}

		p.nextToken()

		// Parse directive arguments
		if p.current.Type == TokenLParen {
			p.nextToken()
			for p.current.Type != TokenRParen && p.current.Type != TokenEOF {
				if p.current.Type == TokenIdent {
					argName := p.current.Literal
					p.nextToken()

					if p.expectToken(TokenColon) {
						p.nextToken()
						argValue := p.current.Literal
						directive.Arguments[argName] = argValue
						p.nextToken()
					}
				}

				if p.current.Type == TokenComma {
					p.nextToken()
				}
			}

			if p.expectToken(TokenRParen) {
				p.nextToken()
			}
		}

		directives = append(directives, directive)
	}

	return directives
}

// parseImplementsList parses the implements clause
func (p *Parser) parseImplementsList() []string {
	implements := []string{}

	for p.current.Type == TokenIdent {
		implements = append(implements, p.current.Literal)
		p.nextToken()

		if p.current.Type == TokenAmp {
			p.nextToken()
		} else {
			break
		}
	}

	return implements
}

// nextToken advances to the next token
func (p *Parser) nextToken() {
	p.current = p.peek
	p.peek = p.lexer.NextToken()
}

// expectToken checks if current token matches expected type
func (p *Parser) expectToken(t TokenType) bool {
	if p.current.Type != t {
		p.addError(fmt.Sprintf("expected %s, got %s", t, p.current.Type))
		return false
	}
	return true
}

// addError adds an error to the parser
func (p *Parser) addError(msg string) {
	p.errors = append(p.errors, fmt.Sprintf("line %d:%d: %s", p.current.Line, p.current.Column, msg))
}

// Errors returns all parsing errors
func (p *Parser) Errors() []string {
	return p.errors
}
