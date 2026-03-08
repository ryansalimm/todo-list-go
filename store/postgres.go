package store

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"todo-list-go/models"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(connStr string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	store := &PostgresStore{db: db}
	if err := store.InitSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return store, nil
}

func (s *PostgresStore) InitSchema() error {
	query := `
	CREATE TABLE IF NOT EXISTS todos (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		completed BOOLEAN NOT NULL DEFAULT FALSE
	);
	`
	_, err := s.db.Exec(query)
	return err
}

func (s *PostgresStore) Close() error {
	return s.db.Close()
}

func (s *PostgresStore) List() []models.TodoItem {
	query := `SELECT id, title, completed FROM todos ORDER BY id;`
	rows, err := s.db.Query(query)
	if err != nil {
		log.Printf("Error listing todos: %v", err)
		return nil
	}
	defer rows.Close()

	var result []models.TodoItem
	for rows.Next() {
		var item models.TodoItem
		if err := rows.Scan(&item.ID, &item.Title, &item.Completed); err != nil {
			log.Printf("Error scanning todo row: %v", err)
			continue
		}
		result = append(result, item)
	}

	// Important to handle nil slice so that json marshals to empty array instead of null
	if result == nil {
		result = make([]models.TodoItem, 0)
	}

	return result
}

func (s *PostgresStore) Add(title string) models.TodoItem {
	query := `INSERT INTO todos (title, completed) VALUES ($1, false) RETURNING id, title, completed;`

	var item models.TodoItem
	err := s.db.QueryRow(query, title).Scan(&item.ID, &item.Title, &item.Completed)
	if err != nil {
		log.Printf("Error adding todo: %v", err)
		// Return a zero-value struct or handle error better in a real app
		return models.TodoItem{}
	}

	return item
}

func (s *PostgresStore) Delete(id int) error {
	query := `DELETE FROM todos WHERE id = $1;`
	result, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *PostgresStore) Update(id int, title *string, completed *bool) (models.TodoItem, error) {
	// Let's build the update query dynamically based on logic, or conditionally
	var item models.TodoItem

	// Assuming we use a transaction or just update specific fields
	query := `UPDATE todos SET `
	args := []interface{}{}
	argId := 1

	if title != nil {
		query += fmt.Sprintf(`title = $%d `, argId)
		args = append(args, *title)
		argId++
	}

	if completed != nil {
		if argId > 1 {
			query += `, `
		}
		query += fmt.Sprintf(`completed = $%d `, argId)
		args = append(args, *completed)
		argId++
	}

	// No updates provided
	if argId == 1 {
		// Just retrieve the item
		selectQuery := `SELECT id, title, completed FROM todos WHERE id = $1`
		err := s.db.QueryRow(selectQuery, id).Scan(&item.ID, &item.Title, &item.Completed)
		if err != nil {
			if err == sql.ErrNoRows {
				return item, ErrNotFound
			}
			return item, err
		}
		return item, nil
	}

	query += fmt.Sprintf(`WHERE id = $%d RETURNING id, title, completed;`, argId)
	args = append(args, id)

	err := s.db.QueryRow(query, args...).Scan(&item.ID, &item.Title, &item.Completed)
	if err != nil {
		if err == sql.ErrNoRows {
			return item, ErrNotFound
		}
		return item, err
	}

	return item, nil
}
