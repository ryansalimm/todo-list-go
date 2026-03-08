package store

import (
	"database/sql"
	"os"
	"testing"
)

func getTestDBUrl() string {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://postgres:postgres@localhost:5433/todoapp_test?sslmode=disable"
	}
	return url
}

func setupTestDB(t *testing.T) *PostgresStore {
	connStr := getTestDBUrl()
	
	// Create the test db if it doesn't exist. This connects to default 'postgres' db
	func() {
		defaultDb, err := sql.Open("postgres", "postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable")
		if err == nil {
			defer defaultDb.Close()
			// Ignoring error if already exists
			defaultDb.Exec("CREATE DATABASE todoapp_test")
		}
	}()

	store, err := NewPostgresStore(connStr)
	if err != nil {
		t.Fatalf("Failed to create PostgresStore: %v", err)
	}

	// Clean up existing data
	_, err = store.db.Exec("TRUNCATE TABLE todos RESTART IDENTITY")
	if err != nil {
		t.Fatalf("Failed to truncate table: %v", err)
	}

	return store
}

func TestPostgresStore_AddAndList(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") == "" {
		t.Skip("Skipping integration test; set INTEGRATION_TEST=1 to run")
	}

	store := setupTestDB(t)
	defer store.Close()

	// List initially empty
	todos := store.List()
	if len(todos) != 0 {
		t.Errorf("Expected 0 todos, got %d", len(todos))
	}

	// Add a todo
	added := store.Add("Write tests")
	if added.Title != "Write tests" {
		t.Errorf("Expected Title 'Write tests', got '%s'", added.Title)
	}
	if added.Completed {
		t.Errorf("Expected new todo to be uncompleted")
	}

	// List again
	todos = store.List()
	if len(todos) != 1 {
		t.Errorf("Expected 1 todo, got %d", len(todos))
	}
	if todos[0].ID != added.ID {
		t.Errorf("Expected ID %d, got %d", added.ID, todos[0].ID)
	}
}

func TestPostgresStore_UpdateAndDelete(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") == "" {
		t.Skip("Skipping integration test; set INTEGRATION_TEST=1 to run")
	}

	store := setupTestDB(t)
	defer store.Close()

	added := store.Add("Refactor code")
	
	// Update title
	newTitle := "Refactor code better"
	updated, err := store.Update(added.ID, &newTitle, nil)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.Title != newTitle {
		t.Errorf("Expected updated title '%s', got '%s'", newTitle, updated.Title)
	}
	if updated.Completed {
		t.Errorf("Expected completed to remain false")
	}

	// Update completed
	completed := true
	updated, err = store.Update(added.ID, nil, &completed)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if !updated.Completed {
		t.Errorf("Expected completed to be true")
	}

	// Delete
	err = store.Delete(added.ID)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify deletion
	todos := store.List()
	if len(todos) != 0 {
		t.Errorf("Expected 0 todos after deletion, got %d", len(todos))
	}

	// Delete non-existent
	err = store.Delete(added.ID)
	if err != ErrNotFound {
		t.Errorf("Expected ErrNotFound on second delete, got %v", err)
	}
}
