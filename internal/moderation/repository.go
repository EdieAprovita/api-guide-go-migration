package moderation

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

var ErrDuplicate = errors.New("review already reported by this user")
var ErrNotFound = errors.New("review report not found")

type Resolution struct {
	Status  string        `bson:"status" json:"status"`
	AdminID bson.ObjectID `bson:"adminId" json:"adminId"`
	Note    string        `bson:"note" json:"note"`
	At      time.Time     `bson:"at" json:"at"`
}

type Report struct {
	ID         bson.ObjectID `bson:"_id" json:"id"`
	ReviewID   bson.ObjectID `bson:"reviewId" json:"reviewId"`
	ReporterID bson.ObjectID `bson:"reporterId" json:"reporterId"`
	Reason     string        `bson:"reason" json:"reason"`
	Details    string        `bson:"details,omitempty" json:"details,omitempty"`
	Status     string        `bson:"status" json:"status"`
	History    []Resolution  `bson:"history" json:"history"`
	CreatedAt  time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt  time.Time     `bson:"updatedAt" json:"updatedAt"`
}

type Repository interface {
	EnsureIndexes(context.Context) error
	Create(context.Context, Report) (Report, error)
	List(context.Context, string, int, int) ([]Report, int, error)
	Resolve(context.Context, bson.ObjectID, Resolution) (Report, error)
}
