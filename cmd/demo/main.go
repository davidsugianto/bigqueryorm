package main

import (
	"fmt"
	"log"
	"os"

	"github.com/davidsugianto/bigqueryorm"
)

// User represents a user model
type User struct {
	bigqueryorm.BaseModel
	Name     string `bigquery:"name" json:"name"`
	Email    string `bigquery:"email" json:"email"`
	Age      int    `bigquery:"age" json:"age"`
	IsActive bool   `bigquery:"is_active" json:"is_active"`
}

// TableName returns the table name for User
func (u *User) TableName() string {
	return "users"
}

func main() {
	// Get configuration from environment variables
	projectID := os.Getenv("BIGQUERY_PROJECT_ID")
	datasetID := os.Getenv("BIGQUERY_DATASET_ID")
	location := os.Getenv("BIGQUERY_LOCATION")
	if location == "" {
		location = "US"
	}

	if projectID == "" || datasetID == "" {
		log.Fatal("Please set BIGQUERY_PROJECT_ID and BIGQUERY_DATASET_ID environment variables")
	}

	// Create configuration
	config := &bigqueryorm.Config{
		ProjectID: projectID,
		DatasetID: datasetID,
		Location:  location,
	}

	// Open database connection
	db, err := bigqueryorm.Open(config)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	fmt.Println("✅ Connected to BigQuery successfully!")

	// Create ORM instance
	orm := bigqueryorm.NewORM(db)

	// Register models
	err = orm.RegisterModel(&User{})
	if err != nil {
		log.Fatalf("Failed to register User model: %v", err)
	}

	// Migrate tables
	err = orm.Migrate(&User{})
	if err != nil {
		log.Fatalf("Failed to migrate tables: %v", err)
	}

	fmt.Println("✅ Tables migrated successfully!")

	// Create a new user
	user := &User{
		Name:     "John Doe",
		Email:    "john@example.com",
		Age:      30,
		IsActive: true,
	}

	err = orm.Create(user)
	if err != nil {
		log.Fatalf("Failed to create user: %v", err)
	}

	fmt.Printf("✅ Created user with ID: %v\n", user.GetID())

	// Find user by ID
	foundUser := &User{}
	err = orm.Find(foundUser, user.GetID())
	if err != nil {
		log.Fatalf("Failed to find user: %v", err)
	}

	fmt.Printf("✅ Found user: %+v\n", foundUser)

	// Update user
	foundUser.Age = 31
	err = orm.Update(foundUser)
	if err != nil {
		log.Fatalf("Failed to update user: %v", err)
	}

	fmt.Println("✅ Updated user successfully!")

	// Query users
	query := orm.Model(&User{}).WhereEqual("is_active", true).OrderBy("created_at", "DESC").Limit(10)

	var users []User
	err = orm.FindAll(&users, query)
	if err != nil {
		log.Fatalf("Failed to find users: %v", err)
	}

	fmt.Printf("✅ Found %d active users\n", len(users))

	// Count users
	count, err := orm.Count(&User{}, query)
	if err != nil {
		log.Fatalf("Failed to count users: %v", err)
	}

	fmt.Printf("✅ Total active users: %d\n", count)

	// Clean up - delete test data
	err = orm.Delete(foundUser)
	if err != nil {
		log.Printf("⚠️  Failed to delete user: %v", err)
	} else {
		fmt.Println("✅ Cleaned up test data successfully!")
	}

	fmt.Println("\n🎉 BigQuery ORM demo completed successfully!")
	fmt.Println("\nTo run this demo, set the following environment variables:")
	fmt.Println("export BIGQUERY_PROJECT_ID='your-project-id'")
	fmt.Println("export BIGQUERY_DATASET_ID='your-dataset-id'")
	fmt.Println("export BIGQUERY_LOCATION='US' (optional, defaults to US)")
}

