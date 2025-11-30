package codegen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/luigicleffi/orbitql/internal/ir"
)

// Generator generates Go code from IR
type Generator struct {
	outputDir string
}

// NewGenerator creates a new code generator
func NewGenerator(outputDir string) *Generator {
	return &Generator{
		outputDir: outputDir,
	}
}

// Generate generates all code for a schema
func (g *Generator) Generate(schema *ir.Schema, packageName string) error {
	for _, model := range schema.Models {
		if err := g.generateModel(model, packageName); err != nil {
			return fmt.Errorf("failed to generate model %s: %w", model.Name, err)
		}

		if err := g.generateService(model, packageName); err != nil {
			return fmt.Errorf("failed to generate service %s: %w", model.Name, err)
		}

		if err := g.generateResolver(model, packageName); err != nil {
			return fmt.Errorf("failed to generate resolver %s: %w", model.Name, err)
		}
	}

	return nil
}

// generateModel generates a model file
func (g *Generator) generateModel(model ir.Model, packageName string) error {
	moduleName := strings.ToLower(model.Name)
	moduleDir := filepath.Join(g.outputDir, "modules", moduleName)

	if err := os.MkdirAll(moduleDir, 0755); err != nil {
		return err
	}

	var content strings.Builder

	// Package declaration
	content.WriteString(fmt.Sprintf("package %s\n\n", moduleName))

	// Imports
	content.WriteString("import (\n")
	if g.needsTimeImport(model) {
		content.WriteString("\t\"time\"\n")
	}
	if g.needsUUIDImport(model) {
		content.WriteString("\t\"github.com/google/uuid\"\n")
	}
	content.WriteString(")\n\n")

	// Model struct
	content.WriteString(fmt.Sprintf("// %s represents a %s entity\n", model.Name, moduleName))
	content.WriteString(fmt.Sprintf("type %s struct {\n", model.Name))

	for _, field := range model.Fields {
		goType := g.mapToGoType(field.Type)
		if field.Nullable && !strings.HasPrefix(goType, "*") {
			goType = "*" + goType
		}

		tags := fmt.Sprintf("`db:\"%s\" json:\"%s\"`",
			field.ColumnName,
			toCamelCase(field.Name))

		content.WriteString(fmt.Sprintf("\t%s %s %s\n",
			field.Name,
			goType,
			tags))
	}

	content.WriteString("}\n\n")

	// Add table name method
	content.WriteString(fmt.Sprintf("// TableName returns the table name for %s\n", model.Name))
	content.WriteString(fmt.Sprintf("func (%s) TableName() string {\n", model.Name))
	content.WriteString(fmt.Sprintf("\treturn \"%s\"\n", model.TableName))
	content.WriteString("}\n")

	// Write file
	filePath := filepath.Join(moduleDir, fmt.Sprintf("%s.model.go", moduleName))
	return os.WriteFile(filePath, []byte(content.String()), 0644)
}

// generateService generates a service file
func (g *Generator) generateService(model ir.Model, packageName string) error {
	moduleName := strings.ToLower(model.Name)
	moduleDir := filepath.Join(g.outputDir, "modules", moduleName)

	var content strings.Builder

	// Package declaration
	content.WriteString(fmt.Sprintf("package %s\n\n", moduleName))

	// Imports
	content.WriteString("import (\n")
	content.WriteString("\t\"context\"\n")
	content.WriteString("\t\"fmt\"\n")
	if g.needsUUIDImport(model) {
		content.WriteString("\t\"github.com/google/uuid\"\n")
	}
	content.WriteString(")\n\n")

	// Service interface
	content.WriteString(fmt.Sprintf("// %sService defines the business logic for %s\n", model.Name, moduleName))
	content.WriteString(fmt.Sprintf("type %sService interface {\n", model.Name))
	content.WriteString(fmt.Sprintf("\tFindByID(ctx context.Context, id uuid.UUID) (*%s, error)\n", model.Name))
	content.WriteString(fmt.Sprintf("\tFindAll(ctx context.Context) ([]*%s, error)\n", model.Name))
	content.WriteString(fmt.Sprintf("\tCreate(ctx context.Context, input *Create%sInput) (*%s, error)\n", model.Name, model.Name))
	content.WriteString(fmt.Sprintf("\tUpdate(ctx context.Context, id uuid.UUID, input *Update%sInput) (*%s, error)\n", model.Name, model.Name))
	content.WriteString("\tDelete(ctx context.Context, id uuid.UUID) error\n")
	content.WriteString("}\n\n")

	// Service implementation
	content.WriteString(fmt.Sprintf("type %sServiceImpl struct {\n", moduleName))
	content.WriteString("\t// TODO: Add repository dependency\n")
	content.WriteString("}\n\n")

	// Constructor
	content.WriteString(fmt.Sprintf("// New%sService creates a new %s service\n", model.Name, moduleName))
	content.WriteString(fmt.Sprintf("func New%sService() %sService {\n", model.Name, model.Name))
	content.WriteString(fmt.Sprintf("\treturn &%sServiceImpl{}\n", moduleName))
	content.WriteString("}\n\n")

	// Implement methods
	content.WriteString(fmt.Sprintf("func (s *%sServiceImpl) FindByID(ctx context.Context, id uuid.UUID) (*%s, error) {\n",
		moduleName, model.Name))
	content.WriteString("\t// TODO: Implement FindByID\n")
	content.WriteString("\treturn nil, fmt.Errorf(\"not implemented\")\n")
	content.WriteString("}\n\n")

	content.WriteString(fmt.Sprintf("func (s *%sServiceImpl) FindAll(ctx context.Context) ([]*%s, error) {\n",
		moduleName, model.Name))
	content.WriteString("\t// TODO: Implement FindAll\n")
	content.WriteString("\treturn nil, fmt.Errorf(\"not implemented\")\n")
	content.WriteString("}\n\n")

	content.WriteString(fmt.Sprintf("func (s *%sServiceImpl) Create(ctx context.Context, input *Create%sInput) (*%s, error) {\n",
		moduleName, model.Name, model.Name))
	content.WriteString("\t// TODO: Implement Create\n")
	content.WriteString("\treturn nil, fmt.Errorf(\"not implemented\")\n")
	content.WriteString("}\n\n")

	content.WriteString(fmt.Sprintf("func (s *%sServiceImpl) Update(ctx context.Context, id uuid.UUID, input *Update%sInput) (*%s, error) {\n",
		moduleName, model.Name, model.Name))
	content.WriteString("\t// TODO: Implement Update\n")
	content.WriteString("\treturn nil, fmt.Errorf(\"not implemented\")\n")
	content.WriteString("}\n\n")

	content.WriteString(fmt.Sprintf("func (s *%sServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {\n",
		moduleName))
	content.WriteString("\t// TODO: Implement Delete\n")
	content.WriteString("\treturn fmt.Errorf(\"not implemented\")\n")
	content.WriteString("}\n\n")

	// Input types
	content.WriteString(g.generateInputTypes(model))

	// Write file
	filePath := filepath.Join(moduleDir, fmt.Sprintf("%s.service.go", moduleName))
	return os.WriteFile(filePath, []byte(content.String()), 0644)
}

// generateResolver generates a resolver file
func (g *Generator) generateResolver(model ir.Model, packageName string) error {
	moduleName := strings.ToLower(model.Name)
	moduleDir := filepath.Join(g.outputDir, "modules", moduleName)

	var content strings.Builder

	// Package declaration
	content.WriteString(fmt.Sprintf("package %s\n\n", moduleName))

	// Imports
	content.WriteString("import (\n")
	content.WriteString("\t\"context\"\n")
	if g.needsUUIDImport(model) {
		content.WriteString("\t\"github.com/google/uuid\"\n")
	}
	content.WriteString(")\n\n")

	// Resolver struct
	content.WriteString(fmt.Sprintf("// %sResolver handles GraphQL queries and mutations for %s\n",
		model.Name, moduleName))
	content.WriteString(fmt.Sprintf("type %sResolver struct {\n", model.Name))
	content.WriteString(fmt.Sprintf("\tservice %sService\n", model.Name))
	content.WriteString("}\n\n")

	// Constructor
	content.WriteString(fmt.Sprintf("// New%sResolver creates a new resolver\n", model.Name))
	content.WriteString(fmt.Sprintf("func New%sResolver(service %sService) *%sResolver {\n",
		model.Name, model.Name, model.Name))
	content.WriteString(fmt.Sprintf("\treturn &%sResolver{\n", model.Name))
	content.WriteString("\t\tservice: service,\n")
	content.WriteString("\t}\n")
	content.WriteString("}\n\n")

	// Query resolvers
	content.WriteString(fmt.Sprintf("// %s resolves a single %s by ID\n", model.Name, moduleName))
	content.WriteString(fmt.Sprintf("func (r *%sResolver) %s(ctx context.Context, id uuid.UUID) (*%s, error) {\n",
		model.Name, model.Name, model.Name))
	content.WriteString("\treturn r.service.FindByID(ctx, id)\n")
	content.WriteString("}\n\n")

	content.WriteString(fmt.Sprintf("// %ss resolves a list of %ss\n", model.Name, moduleName))
	content.WriteString(fmt.Sprintf("func (r *%sResolver) %ss(ctx context.Context) ([]*%s, error) {\n",
		model.Name, model.Name, model.Name))
	content.WriteString("\treturn r.service.FindAll(ctx)\n")
	content.WriteString("}\n\n")

	// Mutation resolvers
	content.WriteString(fmt.Sprintf("// Create%s creates a new %s\n", model.Name, moduleName))
	content.WriteString(fmt.Sprintf("func (r *%sResolver) Create%s(ctx context.Context, input *Create%sInput) (*%s, error) {\n",
		model.Name, model.Name, model.Name, model.Name))
	content.WriteString("\treturn r.service.Create(ctx, input)\n")
	content.WriteString("}\n\n")

	content.WriteString(fmt.Sprintf("// Update%s updates an existing %s\n", model.Name, moduleName))
	content.WriteString(fmt.Sprintf("func (r *%sResolver) Update%s(ctx context.Context, id uuid.UUID, input *Update%sInput) (*%s, error) {\n",
		model.Name, model.Name, model.Name, model.Name))
	content.WriteString("\treturn r.service.Update(ctx, id, input)\n")
	content.WriteString("}\n\n")

	content.WriteString(fmt.Sprintf("// Delete%s deletes a %s\n", model.Name, moduleName))
	content.WriteString(fmt.Sprintf("func (r *%sResolver) Delete%s(ctx context.Context, id uuid.UUID) (bool, error) {\n",
		model.Name, model.Name))
	content.WriteString("\terr := r.service.Delete(ctx, id)\n")
	content.WriteString("\treturn err == nil, err\n")
	content.WriteString("}\n")

	// Write file
	filePath := filepath.Join(moduleDir, fmt.Sprintf("%s.resolver.go", moduleName))
	return os.WriteFile(filePath, []byte(content.String()), 0644)
}

// generateInputTypes generates input type structs
func (g *Generator) generateInputTypes(model ir.Model) string {
	var content strings.Builder

	// Create input
	content.WriteString(fmt.Sprintf("// Create%sInput defines the input for creating a %s\n",
		model.Name, strings.ToLower(model.Name)))
	content.WriteString(fmt.Sprintf("type Create%sInput struct {\n", model.Name))
	for _, field := range model.Fields {
		if field.PrimaryKey {
			continue
		}
		goType := g.mapToGoType(field.Type)
		if field.Nullable {
			goType = "*" + goType
		}
		content.WriteString(fmt.Sprintf("\t%s %s `json:\"%s\"`\n",
			field.Name, goType, toCamelCase(field.Name)))
	}
	content.WriteString("}\n\n")

	// Update input
	content.WriteString(fmt.Sprintf("// Update%sInput defines the input for updating a %s\n",
		model.Name, strings.ToLower(model.Name)))
	content.WriteString(fmt.Sprintf("type Update%sInput struct {\n", model.Name))
	for _, field := range model.Fields {
		if field.PrimaryKey {
			continue
		}
		goType := "*" + g.mapToGoType(field.Type)
		content.WriteString(fmt.Sprintf("\t%s %s `json:\"%s\"`\n",
			field.Name, goType, toCamelCase(field.Name)))
	}
	content.WriteString("}\n")

	return content.String()
}

// mapToGoType maps IR types to Go types
func (g *Generator) mapToGoType(fieldType ir.FieldType) string {
	if fieldType.IsList {
		return "[]" + g.mapScalarToGoType(fieldType.Kind)
	}
	return g.mapScalarToGoType(fieldType.Kind)
}

// mapScalarToGoType maps scalar types to Go types
func (g *Generator) mapScalarToGoType(kind ir.TypeKind) string {
	switch kind {
	case ir.TypeKindID:
		return "uuid.UUID"
	case ir.TypeKindString:
		return "string"
	case ir.TypeKindInt:
		return "int"
	case ir.TypeKindFloat:
		return "float64"
	case ir.TypeKindBoolean:
		return "bool"
	case ir.TypeKindDateTime:
		return "time.Time"
	case ir.TypeKindJSON:
		return "interface{}"
	default:
		return "interface{}"
	}
}

// needsTimeImport checks if model needs time import
func (g *Generator) needsTimeImport(model ir.Model) bool {
	for _, field := range model.Fields {
		if field.Type.Kind == ir.TypeKindDateTime {
			return true
		}
	}
	return false
}

// needsUUIDImport checks if model needs UUID import
func (g *Generator) needsUUIDImport(model ir.Model) bool {
	for _, field := range model.Fields {
		if field.Type.Kind == ir.TypeKindID {
			return true
		}
	}
	return false
}

// toCamelCase converts a string to camelCase
func toCamelCase(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToLower(string(s[0])) + s[1:]
}
