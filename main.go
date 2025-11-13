package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5" // A popular and lightweight router
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv" // For loading .env files
	
	// Adjust the import path to match your go.mod module name
	"shortner/api"
	"shortner/store"
)
func main() {
	// 1. Load environment variables from .env file (if it exists)
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, loading from os environment")
	}
	mongoURI := os.Getenv("MONGO_URI")
	dbName := os.Getenv("DB_NAME")
	if mongoURI == "" || dbName == "" {
		log.Fatal("MONGO_URI and DB_NAME not set in environment")
	}
	dbStore, err := store.NewStore(mongoURI, dbName)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	r:= chi.NewRouter()

	// 2. Set up middleware
	r.Use(middleware.Logger) // Logs each request
	r.Use(middleware.Recoverer) // Recovers from panics
	r.Use(middleware.Heartbeat("/ping")) // Health check endpoint
	api.RegisterRoutes(r, dbStore)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default port
	}
	log.Printf("Starting server on port %s...", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
