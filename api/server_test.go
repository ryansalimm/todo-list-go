package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"todo-list-go/store"
)

func TestEmptyTodos(t *testing.T) {
	st := store.NewInMemoryStore()
	server := NewServer(st)
	mux := server.SetupRoutes()

	req, _ := http.NewRequest("GET", "/todos", nil)
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	expected := `[]`
	if strings.TrimSpace(rr.Body.String()) != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}

func TestCreateTodo(t *testing.T) {
	st := store.NewInMemoryStore()
	server := NewServer(st)
	mux := server.SetupRoutes()

	payload := map[string]string{"title": "Learn Go testing"}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "/todos", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	if !strings.Contains(rr.Body.String(), "Learn Go testing") {
		t.Errorf("handler returned unexpected body: got %v", rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"id":1`) {
		t.Errorf("handler returned unexpected body: got %v", rr.Body.String())
	}
}

func TestUpdateAndDelete(t *testing.T) {
	st := store.NewInMemoryStore()
	server := NewServer(st)
	mux := server.SetupRoutes()

	// 1. Create a todo using POST
	payload := map[string]string{"title": "Buy groceries"}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "/todos", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("POST returned wrong status code: got %v want %v", status, http.StatusCreated)
	}
	t.Log("Created")

	// 2. Mark it as completed using PATCH
	updatePayload := map[string]interface{}{"completed": true}
	updateBody, _ := json.Marshal(updatePayload)
	req2, _ := http.NewRequest("PATCH", "/todos/1", bytes.NewBuffer(updateBody))
	req2.Header.Set("Content-Type", "application/json")
	rr2 := httptest.NewRecorder()
	mux.ServeHTTP(rr2, req2)

	if status := rr2.Code; status != http.StatusOK {
		t.Errorf("PATCH returned wrong status code: got %v want %v", status, http.StatusOK)
	}
	t.Log("Updated")

	// 3. Delete the todo
	req3, _ := http.NewRequest("DELETE", "/todos/1", nil)
	rr3 := httptest.NewRecorder()
	mux.ServeHTTP(rr3, req3)

	if status := rr3.Code; status != http.StatusNoContent {
		t.Errorf("DELETE returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}
	t.Log("Deleted")

	// 4. Verify list is empty again
	req4, _ := http.NewRequest("GET", "/todos", nil)
	rr4 := httptest.NewRecorder()
	mux.ServeHTTP(rr4, req4)

	expected := `[]`
	if strings.TrimSpace(rr4.Body.String()) != expected {
		t.Errorf("GET returned unexpected body: got %v want %v", rr4.Body.String(), expected)
	}
}
