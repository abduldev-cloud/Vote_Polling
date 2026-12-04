package database

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func CreateIndexes(ctx context.Context, db *mongo.Database) error {

	// Users: prevent duplicate email addresses
	_, err := db.Collection("users").Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys: bson.D{
				{Key: "email", Value: 1},
			},
			Options: options.Index().SetUnique(true),
		},
	)
	if err != nil {
		return fmt.Errorf("user index creation failed: %w", err)
	}

	// Votes: one vote per user per poll
	_, err = db.Collection("votes").Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys: bson.D{
				{Key: "poll_id", Value: 1},
				{Key: "user_id", Value: 1},
			},
			Options: options.Index().SetUnique(true),
		},
	)
	if err != nil {
		return fmt.Errorf("vote index creation failed: %w", err)
	}

	// Polls: find polls created by a user
	_, err = db.Collection("polls").Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys: bson.D{
				{Key: "created_by", Value: 1},
			},
		},
	)
	if err != nil {
		return fmt.Errorf("poll index creation failed: %w", err)
	}

	// Drop legacy broken unique index if it exists
	_ = db.Collection("polls").Indexes().DropOne(ctx, "status_1_expires_at_1_poll_id_1_user_id_1")

	// Polls: find active and expired polls
	_, err = db.Collection("polls").Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys: bson.D{
				{Key: "status", Value: 1},
				{Key: "expires_at", Value: 1},
			},
		},
	)
	if err != nil {
		return fmt.Errorf("poll expiry index creation failed: %w", err)
	}

	fmt.Println("MongoDB indexes created successfully")
	return nil
}
