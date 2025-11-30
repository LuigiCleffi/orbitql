package migrator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/luigicleffi/orbitql/internal/dialect/postgres"
	"github.com/luigicleffi/orbitql/internal/ir"
)

// Migrator handles schema migrations
type Migrator struct {
	snapshotPath  string
	migrationsDir string
	generator     *postgres.SQLGenerator
}

// NewMigrator creates a new migrator
func NewMigrator(projectRoot string) *Migrator {
	return &Migrator{
		snapshotPath:  filepath.Join(projectRoot, ".orbitql", "schema_state.json"),
		migrationsDir: filepath.Join(projectRoot, "migrations"),
		generator:     postgres.NewSQLGenerator(),
	}
}

// GenerateMigration generates a migration from schema changes
func (m *Migrator) GenerateMigration(newSchema *ir.Schema, name string) (string, error) {
	// Load previous schema
	oldSchema, err := m.loadSnapshot()
	if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("failed to load snapshot: %w", err)
	}

	// Generate migration SQL
	var migrationSQL strings.Builder

	if oldSchema == nil {
		// Initial migration - create all tables
		migrationSQL.WriteString("-- Initial migration\n\n")

		for _, model := range newSchema.Models {
			migrationSQL.WriteString(m.generator.GenerateCreateTable(model))
			migrationSQL.WriteString("\n\n")

			// Generate indexes
			for _, index := range model.Indexes {
				migrationSQL.WriteString(m.generator.GenerateCreateIndex(model.TableName, index))
				migrationSQL.WriteString("\n")
			}

			// Generate join tables for many-to-many relations
			for _, relation := range model.Relations {
				if relation.Type == ir.RelationManyToMany && relation.JoinTable != nil {
					migrationSQL.WriteString("\n")
					migrationSQL.WriteString(m.generator.GenerateJoinTable(*relation.JoinTable))
					migrationSQL.WriteString("\n")
				}
			}
		}
	} else {
		// Generate diff-based migration
		migrationSQL.WriteString("-- Schema update\n\n")
		diff := m.diffSchemas(oldSchema, newSchema)

		if len(diff) == 0 {
			return "", fmt.Errorf("no changes detected")
		}

		for _, change := range diff {
			migrationSQL.WriteString(change)
			migrationSQL.WriteString("\n\n")
		}
	}

	// Create migration file
	timestamp := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("%s_%s.sql", timestamp, toSnakeCase(name))
	migrationPath := filepath.Join(m.migrationsDir, filename)

	// Ensure migrations directory exists
	if err := os.MkdirAll(m.migrationsDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create migrations directory: %w", err)
	}

	// Write migration file
	if err := os.WriteFile(migrationPath, []byte(migrationSQL.String()), 0644); err != nil {
		return "", fmt.Errorf("failed to write migration file: %w", err)
	}

	// Save new snapshot
	if err := m.saveSnapshot(newSchema); err != nil {
		return "", fmt.Errorf("failed to save snapshot: %w", err)
	}

	return migrationPath, nil
}

// diffSchemas compares two schemas and generates SQL for changes
func (m *Migrator) diffSchemas(oldSchema, newSchema *ir.Schema) []string {
	var changes []string

	oldModels := make(map[string]ir.Model)
	for _, model := range oldSchema.Models {
		oldModels[model.Name] = model
	}

	newModels := make(map[string]ir.Model)
	for _, model := range newSchema.Models {
		newModels[model.Name] = model
	}

	// Check for new tables
	for _, newModel := range newSchema.Models {
		if _, exists := oldModels[newModel.Name]; !exists {
			changes = append(changes, fmt.Sprintf("-- Create table %s", newModel.TableName))
			changes = append(changes, m.generator.GenerateCreateTable(newModel))

			for _, index := range newModel.Indexes {
				changes = append(changes, m.generator.GenerateCreateIndex(newModel.TableName, index))
			}
		}
	}

	// Check for modified tables
	for _, newModel := range newSchema.Models {
		if oldModel, exists := oldModels[newModel.Name]; exists {
			tableChanges := m.diffModels(oldModel, newModel)
			changes = append(changes, tableChanges...)
		}
	}

	// Check for removed tables
	for _, oldModel := range oldSchema.Models {
		if _, exists := newModels[oldModel.Name]; !exists {
			changes = append(changes, fmt.Sprintf("-- Drop table %s", oldModel.TableName))
			changes = append(changes, fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE;", oldModel.TableName))
		}
	}

	return changes
}

// diffModels compares two models and generates SQL for changes
func (m *Migrator) diffModels(oldModel, newModel ir.Model) []string {
	var changes []string

	oldFields := make(map[string]ir.Field)
	for _, field := range oldModel.Fields {
		oldFields[field.Name] = field
	}

	newFields := make(map[string]ir.Field)
	for _, field := range newModel.Fields {
		newFields[field.Name] = field
	}

	// Check for new fields
	for _, newField := range newModel.Fields {
		if _, exists := oldFields[newField.Name]; !exists {
			changes = append(changes,
				fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s;",
					newModel.TableName,
					m.generateColumnDef(newField)))
		}
	}

	// Check for removed fields
	for _, oldField := range oldModel.Fields {
		if _, exists := newFields[oldField.Name]; !exists {
			changes = append(changes,
				fmt.Sprintf("ALTER TABLE %s DROP COLUMN IF EXISTS %s;",
					newModel.TableName,
					oldField.ColumnName))
		}
	}

	// Check for modified fields (simplified - just type changes)
	for _, newField := range newModel.Fields {
		if oldField, exists := oldFields[newField.Name]; exists {
			if m.fieldTypeChanged(oldField, newField) {
				changes = append(changes,
					fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s TYPE %s;",
						newModel.TableName,
						newField.ColumnName,
						m.getFieldType(newField)))
			}

			if oldField.Nullable != newField.Nullable {
				if newField.Nullable {
					changes = append(changes,
						fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s DROP NOT NULL;",
							newModel.TableName,
							newField.ColumnName))
				} else {
					changes = append(changes,
						fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET NOT NULL;",
							newModel.TableName,
							newField.ColumnName))
				}
			}
		}
	}

	return changes
}

// generateColumnDef generates a column definition for ALTER TABLE ADD COLUMN
func (m *Migrator) generateColumnDef(field ir.Field) string {
	mapper := postgres.NewTypeMapper()
	parts := []string{field.ColumnName, mapper.MapType(field.Type, field)}

	if !field.Nullable {
		parts = append(parts, "NOT NULL")
	}

	if field.DefaultValue != nil {
		defaultVal := mapper.GetDefaultValue(field)
		if defaultVal != "" {
			parts = append(parts, fmt.Sprintf("DEFAULT %s", defaultVal))
		}
	}

	return strings.Join(parts, " ")
}

// getFieldType returns the SQL type for a field
func (m *Migrator) getFieldType(field ir.Field) string {
	mapper := postgres.NewTypeMapper()
	return mapper.MapType(field.Type, field)
}

// fieldTypeChanged checks if a field's type has changed
func (m *Migrator) fieldTypeChanged(oldField, newField ir.Field) bool {
	return m.getFieldType(oldField) != m.getFieldType(newField)
}

// loadSnapshot loads the previous schema snapshot
func (m *Migrator) loadSnapshot() (*ir.Schema, error) {
	data, err := os.ReadFile(m.snapshotPath)
	if err != nil {
		return nil, err
	}

	var schema ir.Schema
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, fmt.Errorf("failed to unmarshal snapshot: %w", err)
	}

	return &schema, nil
}

// saveSnapshot saves the current schema snapshot
func (m *Migrator) saveSnapshot(schema *ir.Schema) error {
	// Ensure .orbitql directory exists
	dir := filepath.Dir(m.snapshotPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create .orbitql directory: %w", err)
	}

	data, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal schema: %w", err)
	}

	if err := os.WriteFile(m.snapshotPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write snapshot: %w", err)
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
	return strings.ToLower(string(result))
}
