package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	ReviewPending    = "pending"
	ReviewProcessing = "processing"
	ReviewDone       = "done"
	ReviewFailed     = "failed"
)

// Review is an audience review. Only a done review counts towards the movie's average.
type Review struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	ImdbID    string        `bson:"imdb_id" json:"imdb_id"`
	UserID    string        `bson:"user_id" json:"user_id"`
	Author    string        `bson:"author" json:"author"`
	Text      string        `bson:"text" json:"text"`
	Status    string        `bson:"status" json:"status"`
	Ranking   Ranking       `bson:"ranking" json:"ranking"`
	Attempts  int           `bson:"attempts" json:"-"`
	Version   int           `bson:"version" json:"-"`
	RunAfter  time.Time     `bson:"run_after" json:"-"`
	ClaimedAt time.Time     `bson:"claimed_at" json:"-"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at" json:"updated_at"`
}
