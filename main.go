package main

import (
	"log"
	"net/http"
	"os"

	"todo-list-go/api"
	"todo-list-go/store"

	"github.com/joho/godotenv"
)

func main() {
	// Attempt to load .env file. Ignore error if it doesn't exist
	_ = godotenv.Load()

	var st store.TodoStore

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl != "" {
		log.Println("Connecting to PostgreSQL...")
		pgStore, err := store.NewPostgresStore(dbUrl)
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}
		defer pgStore.Close()
		st = pgStore
	} else {
		log.Println("Using in-memory store...")
		st = store.NewInMemoryStore()
	}

	server := api.NewServer(st)
	mux := server.SetupRoutes()
	handler := api.CorsMiddleware(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server running on http://0.0.0.0:%s", port)
	if err := http.ListenAndServe("0.0.0.0:"+port, handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
