package bigqueryorm

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.Location != "US" {
		t.Errorf("Expected default location to be 'US', got '%s'", config.Location)
	}

	if config.Timeout != 30*time.Second {
		t.Errorf("Expected default timeout to be 30s, got %v", config.Timeout)
	}

	if config.MaxRetries != 3 {
		t.Errorf("Expected default max retries to be 3, got %d", config.MaxRetries)
	}

	if config.UserAgent != "bigqueryorm/1.0.0" {
		t.Errorf("Expected default user agent to be 'bigqueryorm/1.0.0', got '%s'", config.UserAgent)
	}
}

func TestConfigValidation(t *testing.T) {
	// Test with empty project ID
	config := &Config{
		ProjectID: "",
		DatasetID: "test-dataset",
	}

	_, err := Open(config)
	if err == nil {
		t.Error("Expected error when project ID is empty")
	}

	// Test with empty dataset ID
	config = &Config{
		ProjectID: "test-project",
		DatasetID: "",
	}

	_, err = Open(config)
	if err == nil {
		t.Error("Expected error when dataset ID is empty")
	}
}

func TestModelRegistry(t *testing.T) {
	registry := NewModelRegistry()

	// Test registering a model
	user := &TestUser{
		Name:     "Test User",
		Email:    "test@example.com",
		Age:      25,
		IsActive: true,
	}

	err := registry.Register(user)
	if err != nil {
		t.Errorf("Failed to register model: %v", err)
	}

	// Test getting model info
	info, exists := registry.GetModelInfo("test_users")
	if !exists {
		t.Error("Expected model info to exist")
	}

	if info.TableName != "test_users" {
		t.Errorf("Expected table name to be 'test_users', got '%s'", info.TableName)
	}

	// Test getting non-existent model
	_, exists = registry.GetModelInfo("non-existent")
	if exists {
		t.Error("Expected model info to not exist")
	}
}

func TestSchemaBuilder(t *testing.T) {
	registry := NewModelRegistry()
	builder := NewSchemaBuilder(registry)

	user := &TestUser{
		Name:     "Test User",
		Email:    "test@example.com",
		Age:      25,
		IsActive: true,
	}

	schema, err := builder.BuildSchema(user)
	if err != nil {
		t.Errorf("Failed to build schema: %v", err)
	}

	if len(schema) == 0 {
		t.Error("Expected schema to have fields")
	}

	// Check for expected fields
	fieldNames := make(map[string]bool)
	for _, field := range schema {
		fieldNames[field.Name] = true
	}

	expectedFields := []string{"id", "created_at", "updated_at", "name", "email", "age", "is_active"}
	for _, field := range expectedFields {
		if !fieldNames[field] {
			t.Errorf("Expected field '%s' in schema", field)
		}
	}
}

// TestUser represents a test user model for testing
type TestUser struct {
	BaseModel
	Name     string `bigquery:"name" json:"name"`
	Email    string `bigquery:"email" json:"email"`
	Age      int    `bigquery:"age" json:"age"`
	IsActive bool   `bigquery:"is_active" json:"is_active"`
}

// TableName returns the table name for TestUser
func (u *TestUser) TableName() string {
	return "test_users"
}
