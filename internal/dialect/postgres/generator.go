package postgres

import (
	"fmt"
	"strings"

	"github.com/luigicleffi/orbitql/internal/ir"
)

// TypeMapper maps GraphQL/IR types to PostgreSQL types
type TypeMapper struct{}

// NewTypeMapper creates a new PostgreSQL type mapper
func NewTypeMapper() *TypeMapper {
	return &TypeMapper{}
}

// MapType maps an IR field type to a PostgreSQL type
func (m *TypeMapper) MapType(fieldType ir.FieldType, field ir.Field) string {
	// Handle list types - use array notation
	if fieldType.IsList {
		baseType := m.mapScalarType(fieldType.Kind, field)
		return baseType + "[]"
	}

	return m.mapScalarType(fieldType.Kind, field)
}

// mapScalarType maps scalar types to PostgreSQL types
func (m *TypeMapper) mapScalarType(kind ir.TypeKind, field ir.Field) string {
	switch kind {
	case ir.TypeKindID:
		// Check if there's a directive specifying UUID or another type
		if m.hasDirectiveArg(field.Directives, "db", "type", "uuid") {
			return "uuid"
		}
		return "serial"
	case ir.TypeKindString:
		// Check for length constraints
		if length := m.getDirectiveArg(field.Directives, "db", "length"); length != "" {
			return fmt.Sprintf("varchar(%s)", length)
		}
		return "text"
	case ir.TypeKindInt:
		return "integer"
	case ir.TypeKindFloat:
		return "double precision"
	case ir.TypeKindBoolean:
		return "boolean"
	case ir.TypeKindDateTime:
		return "timestamp with time zone"
	case ir.TypeKindJSON:
		return "jsonb"
	case ir.TypeKindEnum:
		// Enum types will be created separately
		return string(kind)
	default:
		return "text"
	}
}

// GetDefaultValue returns the SQL representation of a default value
func (m *TypeMapper) GetDefaultValue(field ir.Field) string {
	if field.DefaultValue == nil {
		return ""
	}

	val := *field.DefaultValue

	// Handle special functions
	switch val {
	case "now()", "CURRENT_TIMESTAMP":
		return "CURRENT_TIMESTAMP"
	case "uuid()", "gen_random_uuid()":
		return "gen_random_uuid()"
	}

	// Handle type-specific defaults
	switch field.Type.Kind {
	case ir.TypeKindString:
		return fmt.Sprintf("'%s'", val)
	case ir.TypeKindBoolean:
		if val == "true" {
			return "true"
		}
		return "false"
	case ir.TypeKindInt, ir.TypeKindFloat:
		return val
	default:
		return fmt.Sprintf("'%s'", val)
	}
}

// hasDirectiveArg checks if a directive has a specific argument value
func (m *TypeMapper) hasDirectiveArg(directives []ir.Directive, name, arg, value string) bool {
	for _, dir := range directives {
		if dir.Name == name {
			if argVal, ok := dir.Arguments[arg]; ok {
				return fmt.Sprintf("%v", argVal) == value
			}
		}
	}
	return false
}

// getDirectiveArg gets a directive argument value
func (m *TypeMapper) getDirectiveArg(directives []ir.Directive, name, arg string) string {
	for _, dir := range directives {
		if dir.Name == name {
			if argVal, ok := dir.Arguments[arg]; ok {
				return fmt.Sprintf("%v", argVal)
			}
		}
	}
	return ""
}

// SQLGenerator generates SQL DDL statements
type SQLGenerator struct {
	mapper *TypeMapper
}

// NewSQLGenerator creates a new SQL generator
func NewSQLGenerator() *SQLGenerator {
	return &SQLGenerator{
		mapper: NewTypeMapper(),
	}
}

// GenerateCreateTable generates a CREATE TABLE statement
func (g *SQLGenerator) GenerateCreateTable(model ir.Model) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("CREATE TABLE %s (\n", model.TableName))

	// Generate columns
	columns := []string{}
	for _, field := range model.Fields {
		columns = append(columns, g.generateColumn(field))
	}

	sb.WriteString("  " + strings.Join(columns, ",\n  "))

	// Add primary key constraint
	pkFields := g.getPrimaryKeyFields(model)
	if len(pkFields) > 0 {
		sb.WriteString(",\n  ")
		sb.WriteString(fmt.Sprintf("PRIMARY KEY (%s)", strings.Join(pkFields, ", ")))
	}

	// Add unique constraints
	uniqueFields := g.getUniqueFields(model)
	for _, field := range uniqueFields {
		sb.WriteString(",\n  ")
		sb.WriteString(fmt.Sprintf("UNIQUE (%s)", field))
	}

	// Add foreign key constraints
	for _, relation := range model.Relations {
		if relation.Type == ir.RelationManyToOne && relation.ForeignKey != nil {
			sb.WriteString(",\n  ")
			sb.WriteString(g.generateForeignKey(relation))
		}
	}

	sb.WriteString("\n);")

	return sb.String()
}

// generateColumn generates a column definition
func (g *SQLGenerator) generateColumn(field ir.Field) string {
	var parts []string

	// Column name
	parts = append(parts, field.ColumnName)

	// Column type
	parts = append(parts, g.mapper.MapType(field.Type, field))

	// NOT NULL constraint
	if !field.Nullable {
		parts = append(parts, "NOT NULL")
	}

	// DEFAULT value
	if field.DefaultValue != nil {
		defaultVal := g.mapper.GetDefaultValue(field)
		if defaultVal != "" {
			parts = append(parts, fmt.Sprintf("DEFAULT %s", defaultVal))
		}
	}

	return strings.Join(parts, " ")
}

// generateForeignKey generates a foreign key constraint
func (g *SQLGenerator) generateForeignKey(relation ir.Relation) string {
	constraintName := fmt.Sprintf("fk_%s_%s",
		toSnakeCase(relation.FromModel),
		toSnakeCase(relation.ToModel))

	toTable := toSnakeCase(relation.ToModel)
	references := "id"
	if relation.References != nil {
		references = *relation.References
	}

	constraint := fmt.Sprintf("CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s(%s)",
		constraintName,
		*relation.ForeignKey,
		toTable,
		references)

	// Add cascade actions
	if relation.OnDelete != ir.CascadeNone {
		constraint += fmt.Sprintf(" ON DELETE %s", relation.OnDelete)
	}

	if relation.OnUpdate != ir.CascadeNone {
		constraint += fmt.Sprintf(" ON UPDATE %s", relation.OnUpdate)
	}

	return constraint
}

// GenerateCreateIndex generates CREATE INDEX statements
func (g *SQLGenerator) GenerateCreateIndex(tableName string, index ir.Index) string {
	indexType := ""
	if index.Type != ir.IndexTypeBTree {
		indexType = fmt.Sprintf(" USING %s", index.Type)
	}

	unique := ""
	if index.Unique {
		unique = "UNIQUE "
	}

	return fmt.Sprintf("CREATE %sINDEX %s ON %s%s (%s);",
		unique,
		index.Name,
		tableName,
		indexType,
		strings.Join(index.Fields, ", "))
}

// GenerateJoinTable generates a CREATE TABLE statement for a many-to-many join table
func (g *SQLGenerator) GenerateJoinTable(joinTable ir.JoinTable) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("CREATE TABLE %s (\n", joinTable.Name))
	sb.WriteString(fmt.Sprintf("  %s uuid NOT NULL,\n", joinTable.LeftColumn))
	sb.WriteString(fmt.Sprintf("  %s uuid NOT NULL,\n", joinTable.RightColumn))
	sb.WriteString(fmt.Sprintf("  PRIMARY KEY (%s, %s),\n", joinTable.LeftColumn, joinTable.RightColumn))

	leftTable := toSnakeCase(joinTable.LeftModel)
	rightTable := toSnakeCase(joinTable.RightModel)

	sb.WriteString(fmt.Sprintf("  FOREIGN KEY (%s) REFERENCES %s(id) ON DELETE CASCADE,\n",
		joinTable.LeftColumn, leftTable))
	sb.WriteString(fmt.Sprintf("  FOREIGN KEY (%s) REFERENCES %s(id) ON DELETE CASCADE\n",
		joinTable.RightColumn, rightTable))
	sb.WriteString(");")

	return sb.String()
}

// getPrimaryKeyFields returns the primary key field names
func (g *SQLGenerator) getPrimaryKeyFields(model ir.Model) []string {
	var pkFields []string
	for _, field := range model.Fields {
		if field.PrimaryKey {
			pkFields = append(pkFields, field.ColumnName)
		}
	}
	return pkFields
}

// getUniqueFields returns unique field names (excluding those in indexes)
func (g *SQLGenerator) getUniqueFields(model ir.Model) []string {
	var uniqueFields []string
	for _, field := range model.Fields {
		if field.Unique {
			uniqueFields = append(uniqueFields, field.ColumnName)
		}
	}
	return uniqueFields
}

// toSnakeCase converts a string to snake_case
func toSnakeCase(s string) string {
	var result []rune
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}
	return strings.ToLower(string(result))
}
