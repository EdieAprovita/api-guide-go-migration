package mongodb

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// NewClient creates the single process-wide MongoDB client used by all repositories.
// The caller owns the returned client and must call Disconnect exactly once
// during shutdown. Connectivity is checked by the HTTP readiness probe, not
// during startup.
func NewClient(uri string, serverSelectionTimeout time.Duration) (*mongo.Client, error) {
	return mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(serverSelectionTimeout))
}
