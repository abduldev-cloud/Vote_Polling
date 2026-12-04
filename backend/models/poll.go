package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	PollStatusActive = "active"
	PollStatusClosed = "closed"
)

type PollOption struct {
	ID   string `bson:"id" json:"id"`
	Text string `bson:"text" json:"text"`
}

type Poll struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Question  string        `bson:"question" json:"question"`
	Options   []PollOption  `bson:"options" json:"options"`
	CreatedBy bson.ObjectID `bson:"created_by" json:"created_by"`
	Status    string        `bson:"status" json:"status"`
	ExpiresAt *time.Time    `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
}
