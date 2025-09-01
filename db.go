package bigqueryorm

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/option"
)

// DB represents a BigQuery database connection
type DB struct {
	client     *bigquery.Client
	projectID  string
	datasetID  string
	location   string
	ctx        context.Context
	cancelFunc context.CancelFunc
}

// Config holds the configuration for BigQuery connection
type Config struct {
	ProjectID   string
	DatasetID   string
	Location    string
	Credentials []byte
	Timeout     time.Duration
	MaxRetries  int
	UserAgent   string
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		Location:   "US",
		Timeout:    30 * time.Second,
		MaxRetries: 3,
		UserAgent:  "bigqueryorm/1.0.0",
	}
}

// Open establishes a connection to BigQuery
func Open(config *Config) (*DB, error) {
	if config == nil {
		config = DefaultConfig()
	}

	if config.ProjectID == "" {
		return nil, fmt.Errorf("project ID is required")
	}

	if config.DatasetID == "" {
		return nil, fmt.Errorf("dataset ID is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	var opts []option.ClientOption

	// Add credentials if provided
	if len(config.Credentials) > 0 {
		opts = append(opts, option.WithCredentialsJSON(config.Credentials))
	}

	// Add user agent if provided
	if config.UserAgent != "" {
		opts = append(opts, option.WithUserAgent(config.UserAgent))
	}

	client, err := bigquery.NewClient(ctx, config.ProjectID, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create BigQuery client: %w", err)
	}

	// Verify connection by checking if dataset exists
	dataset := client.Dataset(config.DatasetID)
	_, err = dataset.Metadata(ctx)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to access dataset %s: %w", config.DatasetID, err)
	}

	// Create a new context for the DB instance
	dbCtx, dbCancel := context.WithCancel(context.Background())

	return &DB{
		client:     client,
		projectID:  config.ProjectID,
		datasetID:  config.DatasetID,
		location:   config.Location,
		ctx:        dbCtx,
		cancelFunc: dbCancel,
	}, nil
}

// Close closes the BigQuery connection
func (db *DB) Close() error {
	db.cancelFunc()
	return db.client.Close()
}

// Client returns the underlying BigQuery client
func (db *DB) Client() *bigquery.Client {
	return db.client
}

// Dataset returns a BigQuery dataset reference
func (db *DB) Dataset() *bigquery.Dataset {
	return db.client.Dataset(db.datasetID)
}

// Table returns a BigQuery table reference
func (db *DB) Table(tableID string) *bigquery.Table {
	return db.client.Dataset(db.datasetID).Table(tableID)
}

// ProjectID returns the project ID
func (db *DB) ProjectID() string {
	return db.projectID
}

// DatasetID returns the dataset ID
func (db *DB) DatasetID() string {
	return db.datasetID
}

// Location returns the location
func (db *DB) Location() string {
	return db.location
}

// Context returns the database context
func (db *DB) Context() context.Context {
	return db.ctx
}
