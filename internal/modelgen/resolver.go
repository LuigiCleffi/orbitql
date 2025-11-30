package modelgen

import (
	"fmt"

	"github.com/luigicleffi/orbitql/internal/ir"
	"github.com/luigicleffi/orbitql/internal/parser"
)

// RelationResolver resolves relationships between models
type RelationResolver struct {
	schema   *parser.Schema
	irSchema *ir.Schema
	modelMap map[string]*ir.Model
}

// NewRelationResolver creates a new relation resolver
func NewRelationResolver(schema *parser.Schema, irSchema *ir.Schema) *RelationResolver {
	modelMap := make(map[string]*ir.Model)
	for i := range irSchema.Models {
		modelMap[irSchema.Models[i].Name] = &irSchema.Models[i]
	}

	return &RelationResolver{
		schema:   schema,
		irSchema: irSchema,
		modelMap: modelMap,
	}
}

// Resolve analyzes GraphQL types and infers relationships
func (r *RelationResolver) Resolve() error {
	// First pass: identify all relations
	for _, typeDef := range r.schema.Types {
		if err := r.analyzeTypeRelations(typeDef); err != nil {
			return err
		}
	}

	// Second pass: add foreign keys for relations
	for i := range r.irSchema.Models {
		r.addForeignKeysToModel(&r.irSchema.Models[i])
	}

	return nil
}

// analyzeTypeRelations analyzes a type and identifies its relations
func (r *RelationResolver) analyzeTypeRelations(typeDef parser.TypeDefinition) error {
	fromModel := r.modelMap[typeDef.Name]
	if fromModel == nil {
		return fmt.Errorf("model not found: %s", typeDef.Name)
	}

	for _, field := range typeDef.Fields {
		// Skip scalar fields
		if r.isScalarType(field.Type.Name) || r.isEnumType(field.Type.Name) {
			continue
		}

		// This is a relation field
		toModel := r.modelMap[field.Type.Name]
		if toModel == nil {
			return fmt.Errorf("related model not found: %s", field.Type.Name)
		}

		// Check for explicit relation directive
		relationDir := r.getDirective(field.Directives, "relation")

		relationType := r.inferRelationType(typeDef, field, toModel)

		relation := ir.Relation{
			Name:      field.Name,
			Type:      relationType,
			FromModel: typeDef.Name,
			ToModel:   field.Type.Name,
			FromField: field.Name,
			OnDelete:  ir.CascadeNone,
			OnUpdate:  ir.CascadeNone,
		}

		// Parse relation directive if present
		if relationDir != nil {
			r.parseRelationDirective(&relation, relationDir)
		}

		// Set defaults based on relation type
		r.setRelationDefaults(&relation, field)

		fromModel.Relations = append(fromModel.Relations, relation)
	}

	return nil
}

// inferRelationType infers the type of relationship
func (r *RelationResolver) inferRelationType(fromType parser.TypeDefinition, field parser.FieldDefinition, toModel *ir.Model) ir.RelationType {
	// If field is a list, it's either ONE_TO_MANY or MANY_TO_MANY
	if field.Type.IsList {
		// Check if the related model has a reverse relation back to us
		if r.hasReverseRelation(toModel, fromType.Name, true) {
			// Both sides are lists = MANY_TO_MANY
			return ir.RelationManyToMany
		}
		// Only this side is a list = ONE_TO_MANY
		return ir.RelationOneToMany
	}

	// Field is not a list, it's either MANY_TO_ONE or ONE_TO_ONE
	if r.hasReverseRelation(toModel, fromType.Name, false) {
		// The related model has a single reference back = ONE_TO_ONE
		return ir.RelationOneToOne
	}

	// This is the "many" side of a ONE_TO_MANY = MANY_TO_ONE
	return ir.RelationManyToOne
}

// hasReverseRelation checks if a model has a relation back to the source model
func (r *RelationResolver) hasReverseRelation(model *ir.Model, targetModelName string, isList bool) bool {
	sourceType := r.findTypeByName(model.Name)
	if sourceType == nil {
		return false
	}

	for _, field := range sourceType.Fields {
		if field.Type.Name == targetModelName && field.Type.IsList == isList {
			return true
		}
	}

	return false
}

// findTypeByName finds a type definition by name
func (r *RelationResolver) findTypeByName(name string) *parser.TypeDefinition {
	for i := range r.schema.Types {
		if r.schema.Types[i].Name == name {
			return &r.schema.Types[i]
		}
	}
	return nil
}

// parseRelationDirective parses the @relation directive
func (r *RelationResolver) parseRelationDirective(relation *ir.Relation, directive *parser.Directive) {
	if name, ok := directive.Arguments["name"]; ok {
		relation.Name = name
	}

	if fk, ok := directive.Arguments["foreignKey"]; ok {
		relation.ForeignKey = &fk
	}

	if ref, ok := directive.Arguments["references"]; ok {
		relation.References = &ref
	}

	if onDelete, ok := directive.Arguments["onDelete"]; ok {
		relation.OnDelete = r.parseCascadeAction(onDelete)
	}

	if onUpdate, ok := directive.Arguments["onUpdate"]; ok {
		relation.OnUpdate = r.parseCascadeAction(onUpdate)
	}
}

// parseCascadeAction parses a cascade action string
func (r *RelationResolver) parseCascadeAction(action string) ir.CascadeAction {
	switch action {
	case "CASCADE":
		return ir.CascadeCascade
	case "SET_NULL":
		return ir.CascadeSetNull
	case "RESTRICT":
		return ir.CascadeRestrict
	default:
		return ir.CascadeNone
	}
}

// setRelationDefaults sets default values for relations
func (r *RelationResolver) setRelationDefaults(relation *ir.Relation, field parser.FieldDefinition) {
	// Generate foreign key name if not specified
	if relation.ForeignKey == nil {
		fkName := fmt.Sprintf("%s_id", toSnakeCase(field.Name))
		relation.ForeignKey = &fkName
	}

	// Generate references name if not specified
	if relation.References == nil {
		refName := "id"
		relation.References = &refName
	}

	// For MANY_TO_MANY, generate join table
	if relation.Type == ir.RelationManyToMany {
		joinTableName := r.generateJoinTableName(relation.FromModel, relation.ToModel)
		relation.JoinTable = &ir.JoinTable{
			Name:        joinTableName,
			LeftColumn:  fmt.Sprintf("%s_id", toSnakeCase(relation.FromModel)),
			RightColumn: fmt.Sprintf("%s_id", toSnakeCase(relation.ToModel)),
			LeftModel:   relation.FromModel,
			RightModel:  relation.ToModel,
		}
	}
}

// generateJoinTableName generates a name for a join table
func (r *RelationResolver) generateJoinTableName(model1, model2 string) string {
	// Sort alphabetically for consistency
	if model1 > model2 {
		model1, model2 = model2, model1
	}
	return fmt.Sprintf("%s_%s", toSnakeCase(model1), toSnakeCase(model2))
}

// addForeignKeysToModel adds foreign key fields for MANY_TO_ONE relations
func (r *RelationResolver) addForeignKeysToModel(model *ir.Model) {
	for _, relation := range model.Relations {
		// Only MANY_TO_ONE relations need foreign keys in the source model
		if relation.Type == ir.RelationManyToOne && relation.ForeignKey != nil {
			// Check if foreign key field already exists
			if !r.hasField(model, *relation.ForeignKey) {
				// Add foreign key field
				fkField := ir.Field{
					Name:       relation.FromField + "Id",
					ColumnName: *relation.ForeignKey,
					Nullable:   true,
					Type: ir.FieldType{
						Kind:     ir.TypeKindID,
						Name:     "ID",
						IsScalar: true,
					},
				}
				model.Fields = append(model.Fields, fkField)

				// Add index for foreign key
				model.Indexes = append(model.Indexes, ir.Index{
					Name:   fmt.Sprintf("idx_%s_%s", model.TableName, *relation.ForeignKey),
					Fields: []string{*relation.ForeignKey},
					Unique: false,
					Type:   ir.IndexTypeBTree,
				})
			}
		}
	}
}

// hasField checks if a model has a field with the given column name
func (r *RelationResolver) hasField(model *ir.Model, columnName string) bool {
	for _, field := range model.Fields {
		if field.ColumnName == columnName {
			return true
		}
	}
	return false
}

// isScalarType checks if a type is a scalar
func (r *RelationResolver) isScalarType(typeName string) bool {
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
func (r *RelationResolver) isEnumType(typeName string) bool {
	for _, enum := range r.schema.Enums {
		if enum.Name == typeName {
			return true
		}
	}
	return false
}

// getDirective gets a directive by name
func (r *RelationResolver) getDirective(directives []parser.Directive, name string) *parser.Directive {
	for i := range directives {
		if directives[i].Name == name {
			return &directives[i]
		}
	}
	return nil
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
	return string(result)
}
