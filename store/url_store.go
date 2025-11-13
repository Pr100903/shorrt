package store
import (
	"context"
	"errors"
	"time"

	"shortner/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)
var ErrCollision = errors.New("hash collision detected")
var ErrURLNotFound = errors.New("URL not found")
func (s *Store) SaveURL(url *models.URL) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var existingURL models.URL
	filter := bson.M{"short_code": url.ShortCode}

	err := s.URLColl.FindOne(ctx, filter).Decode(&existingURL)
	if err == nil {
		// A document was found.
		// Case A: It's the *same* long URL. No problem, just return success.
		if existingURL.LongURL == url.LongURL {
			return nil 
		}
		// Case B: It's a *different* long URL. This is a hash collision.
		return ErrCollision
	}
	if err != mongo.ErrNoDocuments {
		return err // Return the unexpected database error
	}

	// 3. (err == mongo.ErrNoDocuments)
	// This is the ideal case: the short code is new. Insert it.
	_, err = s.URLColl.InsertOne(ctx, url)
	if err != nil {
		return err
	}

	return nil
}
func (s *Store) GetLongURL(shortCode string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var url models.URL
	filter := bson.M{"short_code": shortCode}

	// 1. Find the document
	err := s.URLColl.FindOne(ctx, filter).Decode(&url)
	if err != nil {
		// This includes mongo.ErrNoDocuments
		return "", ErrURLNotFound 
	}

	// 2. Return the found LongURL
	return url.LongURL, nil
}