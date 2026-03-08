package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"todo-list-go/models"
	"todo-list-go/store"
)

type Server struct {
	Store store.TodoStore
}

func NewServer(s store.TodoStore) *Server {
	return &Server{Store: s}
}

func (s *Server) SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", s.ListTodos)
	mux.HandleFunc("POST /todos", s.AddTodo)
	mux.HandleFunc("PATCH /todos/{id}", s.UpdateTodo)
	mux.HandleFunc("DELETE /todos/{id}", s.DeleteTodo)
	return mux
}

func (s *Server) ListTodos(w http.ResponseWriter, r *http.Request) {
	items := s.Store.List()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func (s *Server) AddTodo(w http.ResponseWriter, r *http.Request) {
	var payload models.CreateTodo
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if payload.Title == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Task title cannot be empty"})
		return
	}

	newItem := s.Store.Add(payload.Title)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newItem)
}

func (s *Server) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	err = s.Store.Delete(id)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Task not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var payload models.UpdateTodo
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	item, err := s.Store.Update(id, payload.Title, payload.Completed)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Task not found"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(item)
}
