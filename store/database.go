package store

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Store holds the database client and collection references
type Store struct {
	Client   *mongo.Client
	UserColl *mongo.Collection
	URLColl  *mongo.Collection
}

// NewStore creates a new Store and connects to the MongoDB database
func NewStore(mongoURI, dbName string) (*Store, error) {
	// 1. Set up a context with a timeout
	// This tells the driver to stop trying after 10 seconds
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel() // Ensures the context is cleaned up

	// 2. Set client options and connect
	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Printf("Failed to connect to MongoDB: %v", err)
		return nil, err
	}

	// 3. Ping the database to verify the connection
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Printf("Failed to ping MongoDB: %v", err)
		return nil, err
	}

	log.Println("Successfully connected to MongoDB!")

	// 4. Get a handle for your database and collections
	db := client.Database(dbName)
	userColl := db.Collection("users")
	urlColl := db.Collection("urls")

	// 5. Return the initialized Store
	return &Store{
		Client:   client,
		UserColl: userColl,
		URLColl:  urlColl,
	}, nil
}