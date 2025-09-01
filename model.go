package bigqueryorm

import (
	"reflect"
	"time"

	"cloud.google.com/go/bigquery"
)

// Model interface defines the methods that all models must implement
type Model interface {
	TableName() string
	GetID() interface{}
	SetID(interface{})
	GetCreatedAt() *time.Time
	GetUpdatedAt() *time.Time
	SetCreatedAt(*time.Time)
	SetUpdatedAt(*time.Time)
}

// BaseModel provides common fields and methods for all models
type BaseModel struct {
	ID        interface{} `bigquery:"id" json:"id"`
	CreatedAt *time.Time  `bigquery:"created_at" json:"created_at"`
	UpdatedAt *time.Time  `bigquery:"updated_at" json:"updated_at"`
}

// TableName returns the default table name based on the struct name
func (b *BaseModel) TableName() string {
	return "base_model"
}

// GetID returns the ID field
func (b *BaseModel) GetID() interface{} {
	return b.ID
}

// SetID sets the ID field
func (b *BaseModel) SetID(id interface{}) {
	b.ID = id
}

// GetCreatedAt returns the CreatedAt field
func (b *BaseModel) GetCreatedAt() *time.Time {
	return b.CreatedAt
}

// GetUpdatedAt returns the UpdatedAt field
func (b *BaseModel) GetUpdatedAt() *time.Time {
	return b.UpdatedAt
}

// SetCreatedAt sets the CreatedAt field
func (b *BaseModel) SetCreatedAt(t *time.Time) {
	b.CreatedAt = t
}

// SetUpdatedAt sets the UpdatedAt field
func (b *BaseModel) SetUpdatedAt(t *time.Time) {
	b.UpdatedAt = t
}

// ModelRegistry holds registered models and their metadata
type ModelRegistry struct {
	models map[string]*ModelInfo
}

// ModelInfo contains metadata about a model
type ModelInfo struct {
	Type       reflect.Type
	TableName  string
	Fields     []FieldInfo
	PrimaryKey string
}

// FieldInfo contains metadata about a model field
type FieldInfo struct {
	Name      string
	Type      reflect.Type
	Tag       string
	IsPrimary bool
	IsCreated bool
	IsUpdated bool
}

// NewModelRegistry creates a new model registry
func NewModelRegistry() *ModelRegistry {
	return &ModelRegistry{
		models: make(map[string]*ModelInfo),
	}
}

// Register registers a model with the registry
func (r *ModelRegistry) Register(model Model) error {
	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	info := &ModelInfo{
		Type:      t,
		TableName: model.TableName(),
		Fields:    r.extractFields(t),
	}

	r.models[info.TableName] = info
	return nil
}

// GetModelInfo returns model info for a given table name
func (r *ModelRegistry) GetModelInfo(tableName string) (*ModelInfo, bool) {
	info, exists := r.models[tableName]
	return info, exists
}

// extractFields extracts field information from a struct type
func (r *ModelRegistry) extractFields(t reflect.Type) []FieldInfo {
	var fields []FieldInfo

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get("bigquery")
		if tag == "" {
			tag = field.Tag.Get("json")
		}
		if tag == "" {
			tag = field.Name
		}

		fieldInfo := FieldInfo{
			Name: field.Name,
			Type: field.Type,
			Tag:  tag,
		}

		// Check for special tags
		if field.Tag.Get("primary") == "true" || field.Name == "ID" {
			fieldInfo.IsPrimary = true
		}
		if field.Tag.Get("created") == "true" || field.Name == "CreatedAt" {
			fieldInfo.IsCreated = true
		}
		if field.Tag.Get("updated") == "true" || field.Name == "UpdatedAt" {
			fieldInfo.IsUpdated = true
		}

		fields = append(fields, fieldInfo)
	}

	return fields
}

// SchemaBuilder helps build BigQuery table schemas from Go structs
type SchemaBuilder struct {
	registry *ModelRegistry
}

// NewSchemaBuilder creates a new schema builder
func NewSchemaBuilder(registry *ModelRegistry) *SchemaBuilder {
	return &SchemaBuilder{
		registry: registry,
	}
}

// BuildSchema builds a BigQuery schema from a model
func (sb *SchemaBuilder) BuildSchema(model Model) (bigquery.Schema, error) {
	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	var schema bigquery.Schema
	sb.buildSchemaFromType(t, &schema)
	return schema, nil
}

// buildSchemaFromType recursively builds schema from a type
func (sb *SchemaBuilder) buildSchemaFromType(t reflect.Type, schema *bigquery.Schema) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Handle embedded structs (like BaseModel)
		if field.Anonymous {
			sb.buildSchemaFromType(field.Type, schema)
			continue
		}

		tag := field.Tag.Get("bigquery")
		if tag == "" {
			tag = field.Tag.Get("json")
		}
		if tag == "" {
			tag = field.Name
		}

		fieldSchema := &bigquery.FieldSchema{
			Name: tag,
			Type: sb.goTypeToBigQueryType(field.Type),
		}

		// Handle repeated fields (slices)
		if field.Type.Kind() == reflect.Slice {
			fieldSchema.Repeated = true
			fieldSchema.Type = sb.goTypeToBigQueryType(field.Type.Elem())
		}

		*schema = append(*schema, fieldSchema)
	}
}

// goTypeToBigQueryType converts Go types to BigQuery types
func (sb *SchemaBuilder) goTypeToBigQueryType(t reflect.Type) bigquery.FieldType {
	switch t.Kind() {
	case reflect.String:
		return bigquery.StringFieldType
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return bigquery.IntegerFieldType
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return bigquery.IntegerFieldType
	case reflect.Float32, reflect.Float64:
		return bigquery.FloatFieldType
	case reflect.Bool:
		return bigquery.BooleanFieldType
	case reflect.Struct:
		if t == reflect.TypeOf(time.Time{}) {
			return bigquery.TimestampFieldType
		}
		return bigquery.RecordFieldType
	default:
		return bigquery.StringFieldType
	}
}
