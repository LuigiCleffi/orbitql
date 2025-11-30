package ir

import (
	"fmt"
	"strings"

	"github.com/luigicleffi/orbitql/internal/parser"
)

// Builder builds IR from parsed GraphQL schema
type Builder struct {
	schema *parser.Schema
}

// NewBuilder creates a new IR builder
func NewBuilder(schema *parser.Schema) *Builder {
	return &Builder{
		schema: schema,
	}
}

// Build converts GraphQL schema to IR
func (b *Builder) Build() (*Schema, error) {
	irSchema := &Schema{
		Models: []Model{},
	}

	// Convert types to models
	for _, typeDef := range b.schema.Types {
		model := b.convertTypeToModel(typeDef)
		irSchema.Models = append(irSchema.Models, model)
	}

	return irSchema, nil
}

// convertTypeToModel converts a GraphQL type definition to an IR model
func (b *Builder) convertTypeToModel(typeDef parser.TypeDefinition) Model {
	model := Model{
		Name:       typeDef.Name,
		TableName:  b.toSnakeCase(typeDef.Name),
		Fields:     []Field{},
		Relations:  []Relation{},
		Indexes:    []Index{},
		Directives: b.convertDirectives(typeDef.Directives),
	}

	// Process fields
	for _, fieldDef := range typeDef.Fields {
		if b.isRelationField(fieldDef) {
			// This is a relation field - will be processed by relation resolver
			continue
		}

		field := b.convertField(fieldDef)
		model.Fields = append(model.Fields, field)

		// Add unique index if @unique directive is present
		if b.hasDirective(fieldDef.Directives, "unique") {
			model.Indexes = append(model.Indexes, Index{
				Name:   fmt.Sprintf("idx_%s_%s_unique", model.TableName, field.ColumnName),
				Fields: []string{field.ColumnName},
				Unique: true,
				Type:   IndexTypeBTree,
			})
		}
	}

	// Add ID field if not present
	if !b.hasIDField(model.Fields) {
		model.Fields = append([]Field{
			{
				Name:       "ID",
				Type:       FieldType{Kind: TypeKindID, Name: "ID", IsScalar: true},
				ColumnName: "id",
				Nullable:   false,
				PrimaryKey: true,
			},
		}, model.Fields...)
	}

	return model
}

// convertField converts a GraphQL field to an IR field
func (b *Builder) convertField(fieldDef parser.FieldDefinition) Field {
	field := Field{
		Name:       fieldDef.Name,
		ColumnName: b.toSnakeCase(fieldDef.Name),
		Nullable:   !fieldDef.Type.NonNull,
		Directives: b.convertDirectives(fieldDef.Directives),
	}

	// Determine if this is the primary key
	if strings.ToLower(fieldDef.Name) == "id" || b.hasDirective(fieldDef.Directives, "id") {
		field.PrimaryKey = true
		field.Nullable = false
	}

	// Check for unique directive
	if b.hasDirective(fieldDef.Directives, "unique") {
		field.Unique = true
	}

	// Get default value from directive
	if defaultDir := b.getDirective(fieldDef.Directives, "default"); defaultDir != nil {
		if val, ok := defaultDir.Arguments["value"]; ok {
			valStr := val
			field.DefaultValue = &valStr
		}
	}

	// Convert type
	field.Type = b.convertFieldType(fieldDef.Type)

	return field
}

// convertFieldType converts a GraphQL field type to IR field type
func (b *Builder) convertFieldType(fieldType parser.FieldType) FieldType {
	irType := FieldType{
		Name:     fieldType.Name,
		IsList:   fieldType.IsList,
		IsScalar: b.isScalarType(fieldType.Name),
	}

	// Map GraphQL scalar types to IR types
	switch fieldType.Name {
	case "ID":
		irType.Kind = TypeKindID
	case "String":
		irType.Kind = TypeKindString
	case "Int":
		irType.Kind = TypeKindInt
	case "Float":
		irType.Kind = TypeKindFloat
	case "Boolean":
		irType.Kind = TypeKindBoolean
	case "DateTime":
		irType.Kind = TypeKindDateTime
	case "JSON":
		irType.Kind = TypeKindJSON
	default:
		// Check if it's an enum
		if b.isEnumType(fieldType.Name) {
			irType.Kind = TypeKindEnum
		} else {
			// It's a custom object type
			irType.Kind = TypeKindObject
			irType.IsRelation = true
		}
	}

	return irType
}

// convertDirectives converts GraphQL directives to IR directives
func (b *Builder) convertDirectives(directives []parser.Directive) []Directive {
	irDirectives := []Directive{}

	for _, dir := range directives {
		irDir := Directive{
			Name:      dir.Name,
			Arguments: make(map[string]interface{}),
		}

		for key, val := range dir.Arguments {
			irDir.Arguments[key] = val
		}

		irDirectives = append(irDirectives, irDir)
	}

	return irDirectives
}

// isRelationField checks if a field represents a relation
func (b *Builder) isRelationField(fieldDef parser.FieldDefinition) bool {
	// Check if the field type is a custom object (not a scalar)
	return !b.isScalarType(fieldDef.Type.Name) && !b.isEnumType(fieldDef.Type.Name)
}

// isScalarType checks if a type is a scalar
func (b *Builder) isScalarType(typeName string) bool {
	scalars := map[string]bool{
		"ID":       true,
		"String":   true,
		"Int":      true,
		"Float":    true,
		"Boolean":  true,
		"DateTime": true,
		"JSON":     true,
	}
	return scalars[typeName]
}

// isEnumType checks if a type is an enum
func (b *Builder) isEnumType(typeName string) bool {
	for _, enum := range b.schema.Enums {
		if enum.Name == typeName {
			return true
		}
	}
	return false
}

// hasIDField checks if a model has an ID field
func (b *Builder) hasIDField(fields []Field) bool {
	for _, field := range fields {
		if field.PrimaryKey || strings.ToLower(field.Name) == "id" {
			return true
		}
	}
	return false
}

// hasDirective checks if a directive exists in the list
func (b *Builder) hasDirective(directives []parser.Directive, name string) bool {
	return b.getDirective(directives, name) != nil
}

// getDirective gets a directive by name
func (b *Builder) getDirective(directives []parser.Directive, name string) *parser.Directive {
	for _, dir := range directives {
		if dir.Name == name {
			return &dir
		}
	}
	return nil
}

// toSnakeCase converts a string to snake_case
func (b *Builder) toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteByte('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}
