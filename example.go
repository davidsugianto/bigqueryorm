package bigqueryorm

import (
	"fmt"
	"log"
)

// User represents a user model
type User struct {
	BaseModel
	Name     string `bigquery:"name" json:"name"`
	Email    string `bigquery:"email" json:"email"`
	Age      int    `bigquery:"age" json:"age"`
	IsActive bool   `bigquery:"is_active" json:"is_active"`
}

// TableName returns the table name for User
func (u *User) TableName() string {
	return "users"
}

// Order represents an order model
type Order struct {
	BaseModel
	UserID    string  `bigquery:"user_id" json:"user_id"`
	ProductID string  `bigquery:"product_id" json:"product_id"`
	Amount    float64 `bigquery:"amount" json:"amount"`
	Status    string  `bigquery:"status" json:"status"`
}

// TableName returns the table name for Order
func (o *Order) TableName() string {
	return "orders"
}

// ExampleUsage demonstrates how to use the BigQuery ORM
func ExampleUsage() {
	// Create configuration
	config := &Config{
		ProjectID: "your-project-id",
		DatasetID: "your-dataset-id",
		Location:  "US",
		// Credentials: []byte(`{"type": "service_account", ...}`), // Optional
	}

	// Open database connection
	db, err := Open(config)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Create ORM instance
	orm := NewORM(db)

	// Register models
	err = orm.RegisterModel(&User{})
	if err != nil {
		log.Fatalf("Failed to register User model: %v", err)
	}

	err = orm.RegisterModel(&Order{})
	if err != nil {
		log.Fatalf("Failed to register Order model: %v", err)
	}

	// Migrate tables
	err = orm.Migrate(&User{}, &Order{})
	if err != nil {
		log.Fatalf("Failed to migrate tables: %v", err)
	}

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

	fmt.Printf("Created user with ID: %v\n", user.GetID())

	// Find user by ID
	foundUser := &User{}
	err = orm.Find(foundUser, user.GetID())
	if err != nil {
		log.Fatalf("Failed to find user: %v", err)
	}

	fmt.Printf("Found user: %+v\n", foundUser)

	// Update user
	foundUser.Age = 31
	err = orm.Update(foundUser)
	if err != nil {
		log.Fatalf("Failed to update user: %v", err)
	}

	// Query users
	query := orm.Model(&User{}).WhereEqual("is_active", true).OrderBy("created_at", "DESC").Limit(10)

	var users []User
	err = orm.FindAll(&users, query)
	if err != nil {
		log.Fatalf("Failed to find users: %v", err)
	}

	fmt.Printf("Found %d active users\n", len(users))

	// Count users
	count, err := orm.Count(&User{}, query)
	if err != nil {
		log.Fatalf("Failed to count users: %v", err)
	}

	fmt.Printf("Total active users: %d\n", count)

	// Create an order
	order := &Order{
		UserID:    fmt.Sprintf("%v", user.GetID()),
		ProductID: "product-123",
		Amount:    99.99,
		Status:    "pending",
	}

	err = orm.Create(order)
	if err != nil {
		log.Fatalf("Failed to create order: %v", err)
	}

	// Batch insert multiple orders
	orders := []Model{
		&Order{
			UserID:    fmt.Sprintf("%v", user.GetID()),
			ProductID: "product-456",
			Amount:    149.99,
			Status:    "completed",
		},
		&Order{
			UserID:    fmt.Sprintf("%v", user.GetID()),
			ProductID: "product-789",
			Amount:    79.99,
			Status:    "pending",
		},
	}

	err = orm.BatchInsert(orders)
	if err != nil {
		log.Fatalf("Failed to batch insert orders: %v", err)
	}

	// Complex query with joins
	complexQuery := orm.Model(&Order{}).
		Select("orders.*", "users.name as user_name").
		InnerJoin("users", "orders.user_id = users.id").
		WhereEqual("orders.status", "pending").
		WhereGreaterThan("orders.amount", 50.0).
		OrderBy("orders.created_at", "DESC")

	var ordersWithUsers []map[string]interface{}
	err = orm.FindAll(&ordersWithUsers, complexQuery)
	if err != nil {
		log.Fatalf("Failed to execute complex query: %v", err)
	}

	fmt.Printf("Found %d pending orders with amount > $50\n", len(ordersWithUsers))

	// Raw SQL query
	rawQuery := orm.Raw(`
		SELECT 
			users.name,
			COUNT(orders.id) as order_count,
			SUM(orders.amount) as total_amount
		FROM users
		LEFT JOIN orders ON users.id = orders.user_id
		WHERE users.is_active = @active
		GROUP BY users.id, users.name
		HAVING COUNT(orders.id) > @min_orders
		ORDER BY total_amount DESC
	`, true, 0)

	var userStats []map[string]interface{}
	err = orm.FindAll(&userStats, rawQuery)
	if err != nil {
		log.Fatalf("Failed to execute raw query: %v", err)
	}

	fmt.Printf("Found %d users with order statistics\n", len(userStats))

	// Transaction example (note: BigQuery doesn't support traditional transactions)
	tx, err := orm.Begin()
	if err != nil {
		log.Fatalf("Failed to begin transaction: %v", err)
	}

	// Create user in transaction
	txUser := &User{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		Age:      25,
		IsActive: true,
	}

	err = tx.Create(txUser)
	if err != nil {
		tx.Rollback()
		log.Fatalf("Failed to create user in transaction: %v", err)
	}

	// Create order in transaction
	txOrder := &Order{
		UserID:    fmt.Sprintf("%v", txUser.GetID()),
		ProductID: "product-999",
		Amount:    199.99,
		Status:    "pending",
	}

	err = tx.Create(txOrder)
	if err != nil {
		tx.Rollback()
		log.Fatalf("Failed to create order in transaction: %v", err)
	}

	// Commit transaction
	err = tx.Commit()
	if err != nil {
		log.Fatalf("Failed to commit transaction: %v", err)
	}

	fmt.Println("Transaction completed successfully")

	// Clean up - delete test data
	err = orm.Delete(user)
	if err != nil {
		log.Printf("Failed to delete user: %v", err)
	}

	err = orm.Delete(order)
	if err != nil {
		log.Printf("Failed to delete order: %v", err)
	}

	fmt.Println("Example completed successfully!")
}
