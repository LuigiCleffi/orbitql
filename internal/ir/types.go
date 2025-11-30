package ir

// Schema represents the intermediate representation of a complete schema
type Schema struct {
	Models []Model
}

// Model represents a database table/model
type Model struct {
	Name       string
	TableName  string
	Fields     []Field
	Relations  []Relation
	Indexes    []Index
	Directives []Directive
}

// Field represents a column in a database table
type Field struct {
	Name         string
	Type         FieldType
	ColumnName   string
	Nullable     bool
	Unique       bool
	PrimaryKey   bool
	DefaultValue *string
	Directives   []Directive
}

// FieldType represents the type of a field
type FieldType struct {
	Kind       TypeKind
	Name       string
	IsList     bool
	IsScalar   bool
	IsRelation bool
}

// TypeKind represents the kind of a type
type TypeKind string

const (
	TypeKindString   TypeKind = "String"
	TypeKindInt      TypeKind = "Int"
	TypeKindFloat    TypeKind = "Float"
	TypeKindBoolean  TypeKind = "Boolean"
	TypeKindID       TypeKind = "ID"
	TypeKindDateTime TypeKind = "DateTime"
	TypeKindJSON     TypeKind = "JSON"
	TypeKindUUID     TypeKind = "UUID"
	TypeKindEnum     TypeKind = "Enum"
	TypeKindObject   TypeKind = "Object"
)

// Relation represents a relationship between models
type Relation struct {
	Name       string
	Type       RelationType
	FromModel  string
	ToModel    string
	FromField  string
	ToField    string
	ForeignKey *string
	References *string
	JoinTable  *JoinTable
	OnDelete   CascadeAction
	OnUpdate   CascadeAction
}

// RelationType represents the type of relationship
type RelationType string

const (
	RelationOneToOne   RelationType = "ONE_TO_ONE"
	RelationOneToMany  RelationType = "ONE_TO_MANY"
	RelationManyToOne  RelationType = "MANY_TO_ONE"
	RelationManyToMany RelationType = "MANY_TO_MANY"
)

// CascadeAction represents cascade actions for relations
type CascadeAction string

const (
	CascadeNone     CascadeAction = "NO_ACTION"
	CascadeCascade  CascadeAction = "CASCADE"
	CascadeSetNull  CascadeAction = "SET_NULL"
	CascadeRestrict CascadeAction = "RESTRICT"
)

// JoinTable represents a many-to-many join table
type JoinTable struct {
	Name        string
	LeftColumn  string
	RightColumn string
	LeftModel   string
	RightModel  string
}

// Index represents a database index
type Index struct {
	Name   string
	Fields []string
	Unique bool
	Type   IndexType
}

// IndexType represents the type of index
type IndexType string

const (
	IndexTypeBTree IndexType = "BTREE"
	IndexTypeHash  IndexType = "HASH"
	IndexTypeGin   IndexType = "GIN"
	IndexTypeGist  IndexType = "GIST"
)

// Directive represents a GraphQL directive
type Directive struct {
	Name      string
	Arguments map[string]interface{}
}

// Enum represents an enum definition
type Enum struct {
	Name   string
	Values []string
}
