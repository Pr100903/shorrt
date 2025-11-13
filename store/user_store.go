package store

import (
	"context"
	"errors"
	"time"

	"shortner/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)
func (s *Store) CreateUser(user *models.User) error {
	// 1. Set a 5-second timeout for this operation
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 2. Check if the username already exists
	// We create a filter to find any document where "username" matches
	existingUser := models.User{}
	filter := bson.M{"username": user.Username}
	
	// FindOne returns an error if no document is found, or if another error occurs
	err := s.UserColl.FindOne(ctx, filter).Decode(&existingUser)
	if err == nil {
		// No error means we *found* a user, so it already exists
		return errors.New("username already exists")
	}
	if err != mongo.ErrNoDocuments {
		// An error *other* than "not found" occurred (e.g., connection issue)
		return err
	}

	// 3. If we're here, err was mongo.ErrNoDocuments, so we can insert
	_, err = s.UserColl.InsertOne(ctx, user)
	if err != nil {
		return err
	}

	return nil
}

// GetUserByUsername finds a single user by their username
func (s *Store) GetUserByUsername(username string) (*models.User, error) {
	// 1. Set a 5-second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	filter := bson.M{"username": username}

	// 2. Find the document
	err := s.UserColl.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		// This includes mongo.ErrNoDocuments, which is a valid error here
		return nil, errors.New("user not found")
	}

	// 3. Return the found user
	return &user, nil
}