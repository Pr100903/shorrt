package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// URL defines the structure for a shortened URL in the database
type URL struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	LongURL   string             `bson:"long_url"`
	ShortCode string             `bson:"short_code"`
	Username  string             `bson:"username"` // The user who owns this link
}