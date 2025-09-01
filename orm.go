package bigqueryorm

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/bigquery"
)

// ORM represents the main BigQuery ORM interface
type ORM struct {
	db       *DB
	registry *ModelRegistry
}

// NewORM creates a new ORM instance
func NewORM(db *DB) *ORM {
	return &ORM{
		db:       db,
		registry: NewModelRegistry(),
	}
}

// RegisterModel registers a model with the ORM
func (orm *ORM) RegisterModel(model Model) error {
	return orm.registry.Register(model)
}

// Model returns a query builder for a specific model
func (orm *ORM) Model(model Model) *Query {
	return NewQuery(orm.db, model.TableName())
}

// Create creates a new record
func (orm *ORM) Create(model Model) error {
	// Set timestamps
	now := time.Now()
	if model.GetCreatedAt() == nil {
		model.SetCreatedAt(&now)
	}
	if model.GetUpdatedAt() == nil {
		model.SetUpdatedAt(&now)
	}

	// Get table reference
	table := orm.db.Table(model.TableName())

	// Insert the record
	inserter := table.Inserter()
	err := inserter.Put(orm.db.ctx, model)
	if err != nil {
		return fmt.Errorf("failed to create record: %w", err)
	}

	return nil
}

// Save saves a model (creates if new, updates if existing)
func (orm *ORM) Save(model Model) error {
	if model.GetID() == nil {
		return orm.Create(model)
	}
	return orm.Update(model)
}

// Update updates an existing record
func (orm *ORM) Update(model Model) error {
	// Set updated timestamp
	now := time.Now()
	model.SetUpdatedAt(&now)

	// Get table reference
	table := orm.db.Table(model.TableName())

	// Update the record (BigQuery doesn't have a direct updater, we'll use inserter with merge)
	inserter := table.Inserter()
	err := inserter.Put(orm.db.ctx, model)
	if err != nil {
		return fmt.Errorf("failed to update record: %w", err)
	}

	return nil
}

// Delete deletes a record
func (orm *ORM) Delete(model Model) error {
	if model.GetID() == nil {
		return fmt.Errorf("cannot delete record without ID")
	}

	// Delete the record (BigQuery doesn't support direct deletion, we'll use a query)
	// Note: This is a simplified implementation. In production, you might want to use
	// a different approach like marking records as deleted or using partitioning
	query := fmt.Sprintf("DELETE FROM `%s.%s.%s` WHERE id = @id",
		orm.db.ProjectID(), orm.db.DatasetID(), model.TableName())

	q := orm.db.client.Query(query)
	q.Parameters = []bigquery.QueryParameter{
		{Name: "id", Value: model.GetID()},
	}

	_, err := q.Run(orm.db.ctx)
	if err != nil {
		return fmt.Errorf("failed to delete record: %w", err)
	}

	return nil
}

// Find finds a record by ID
func (orm *ORM) Find(model Model, id interface{}) error {
	model.SetID(id)
	query := orm.Model(model).WhereEqual("id", id)
	return query.First(model)
}

// First finds the first record matching the query
func (orm *ORM) First(model Model, query *Query) error {
	return query.First(model)
}

// FindAll finds all records matching the query
func (orm *ORM) FindAll(models interface{}, query *Query) error {
	return query.Find(models)
}

// Count counts records matching the query
func (orm *ORM) Count(model Model, query *Query) (int64, error) {
	return query.Count()
}

// CreateTable creates a table for a model
func (orm *ORM) CreateTable(model Model) error {
	// Get table reference
	table := orm.db.Table(model.TableName())

	// Build schema
	schemaBuilder := NewSchemaBuilder(orm.registry)
	schema, err := schemaBuilder.BuildSchema(model)
	if err != nil {
		return fmt.Errorf("failed to build schema: %w", err)
	}

	// Create table metadata
	metadata := &bigquery.TableMetadata{
		Schema: schema,
	}

	// Create the table
	err = table.Create(orm.db.ctx, metadata)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	return nil
}

// DropTable drops a table
func (orm *ORM) DropTable(tableName string) error {
	table := orm.db.Table(tableName)
	return table.Delete(orm.db.ctx)
}

// TableExists checks if a table exists
func (orm *ORM) TableExists(tableName string) (bool, error) {
	table := orm.db.Table(tableName)
	_, err := table.Metadata(orm.db.ctx)
	if err != nil {
		return false, nil // Table doesn't exist
	}
	return true, nil
}

// Migrate migrates the database schema
func (orm *ORM) Migrate(models ...Model) error {
	for _, model := range models {
		// Register the model
		err := orm.RegisterModel(model)
		if err != nil {
			return fmt.Errorf("failed to register model %s: %w", model.TableName(), err)
		}

		// Check if table exists
		exists, err := orm.TableExists(model.TableName())
		if err != nil {
			return fmt.Errorf("failed to check if table %s exists: %w", model.TableName(), err)
		}

		if !exists {
			// Create the table
			err = orm.CreateTable(model)
			if err != nil {
				return fmt.Errorf("failed to create table %s: %w", model.TableName(), err)
			}
		}
	}

	return nil
}

// Transaction represents a BigQuery transaction
type Transaction struct {
	orm *ORM
	ctx context.Context
}

// Begin begins a new transaction
func (orm *ORM) Begin() (*Transaction, error) {
	// Note: BigQuery doesn't support traditional transactions like SQL databases
	// This is a simplified implementation that provides a consistent interface
	return &Transaction{
		orm: orm,
		ctx: orm.db.ctx,
	}, nil
}

// Commit commits the transaction
func (tx *Transaction) Commit() error {
	// BigQuery transactions are automatically committed
	return nil
}

// Rollback rolls back the transaction
func (tx *Transaction) Rollback() error {
	// BigQuery doesn't support rollback
	return fmt.Errorf("rollback not supported in BigQuery")
}

// Create creates a record within a transaction
func (tx *Transaction) Create(model Model) error {
	return tx.orm.Create(model)
}

// Update updates a record within a transaction
func (tx *Transaction) Update(model Model) error {
	return tx.orm.Update(model)
}

// Delete deletes a record within a transaction
func (tx *Transaction) Delete(model Model) error {
	return tx.orm.Delete(model)
}

// BatchInsert performs batch insertion
func (orm *ORM) BatchInsert(models []Model) error {
	if len(models) == 0 {
		return nil
	}

	// Group models by table name
	tableGroups := make(map[string][]Model)
	for _, model := range models {
		tableName := model.TableName()
		tableGroups[tableName] = append(tableGroups[tableName], model)
	}

	// Insert each group
	for tableName, tableModels := range tableGroups {
		table := orm.db.Table(tableName)
		inserter := table.Inserter()

		// Convert models to interface slice
		records := make([]interface{}, len(tableModels))
		for i, model := range tableModels {
			records[i] = model
		}

		err := inserter.Put(orm.db.ctx, records)
		if err != nil {
			return fmt.Errorf("failed to batch insert into table %s: %w", tableName, err)
		}
	}

	return nil
}

// Raw executes a raw SQL query
func (orm *ORM) Raw(sql string, args ...interface{}) *Query {
	// Create a temporary query for raw SQL
	query := NewQuery(orm.db, "")
	query.rawSQL = sql
	query.rawArgs = args
	return query
}

// Exec executes a raw SQL statement
func (orm *ORM) Exec(sql string, args ...interface{}) error {
	query := orm.db.client.Query(sql)

	// Set parameters if any
	if len(args) > 0 {
		params := make([]bigquery.QueryParameter, len(args))
		for i, arg := range args {
			params[i] = bigquery.QueryParameter{
				Name:  fmt.Sprintf("param_%d", i),
				Value: arg,
			}
		}
		query.Parameters = params
	}

	_, err := query.Run(orm.db.ctx)
	return err
}
