package store

import (
	"errors"
	"sync"
	"todo-list-go/models"
)

var ErrNotFound = errors.New("task not found")

type TodoStore interface {
	List() []models.TodoItem
	Add(title string) models.TodoItem
	Delete(id int) error
	Update(id int, title *string, completed *bool) (models.TodoItem, error)
}

type InMemoryStore struct {
	mu     sync.Mutex
	items  []models.TodoItem
	nextID int
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		items:  make([]models.TodoItem, 0),
		nextID: 1,
	}
}

func (s *InMemoryStore) List() []models.TodoItem {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]models.TodoItem, len(s.items))
	copy(result, s.items)
	return result
}

func (s *InMemoryStore) Add(title string) models.TodoItem {
	s.mu.Lock()
	defer s.mu.Unlock()

	newItem := models.TodoItem{
		ID:        s.nextID,
		Title:     title,
		Completed: false,
	}
	s.items = append(s.items, newItem)
	s.nextID++

	return newItem
}

func (s *InMemoryStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	initialLen := len(s.items)
	newItems := make([]models.TodoItem, 0)
	for _, item := range s.items {
		if item.ID != id {
			newItems = append(newItems, item)
		}
	}

	if len(newItems) < initialLen {
		s.items = newItems
		return nil
	}
	return ErrNotFound
}

func (s *InMemoryStore) Update(id int, title *string, completed *bool) (models.TodoItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, item := range s.items {
		if item.ID == id {
			if completed != nil {
				s.items[i].Completed = *completed
			}
			if title != nil && *title != "" {
				s.items[i].Title = *title
			}
			return s.items[i], nil
		}
	}

	return models.TodoItem{}, ErrNotFound
}
