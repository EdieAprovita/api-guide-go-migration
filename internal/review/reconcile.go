package review

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ReconcileReport struct {
	Scanned   int `json:"scanned"`
	Divergent int `json:"divergent"`
	Updated   int `json:"updated"`
}

type helpfulRecord struct {
	ID           bson.ObjectID `bson:"_id"`
	HelpfulCount int           `bson:"helpfulCount"`
	HelpfulVotes bson.RawValue `bson:"helpfulVotes"`
}

func reconcileHelpfulRecord(record helpfulRecord) ([]bson.ObjectID, bool, error) {
	votes := make([]bson.ObjectID, 0)
	missing := record.HelpfulVotes.Type == 0 || record.HelpfulVotes.Type == bson.TypeNull
	if !missing {
		if err := record.HelpfulVotes.Unmarshal(&votes); err != nil {
			return nil, false, err
		}
	}
	return votes, missing || record.HelpfulCount != len(votes), nil
}

func (r *MongoRepository) ReconcileHelpful(ctx context.Context, apply bool) (ReconcileReport, error) {
	var report ReconcileReport
	cursor, err := r.collection.Find(ctx, bson.M{}, nil)
	if err != nil {
		return report, err
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		var record helpfulRecord
		if err := cursor.Decode(&record); err != nil {
			return report, err
		}
		report.Scanned++
		votes, divergent, err := reconcileHelpfulRecord(record)
		if err != nil {
			return report, err
		}
		if !divergent {
			continue
		}
		report.Divergent++
		if !apply {
			continue
		}
		result, err := r.collection.UpdateOne(ctx, bson.M{"_id": record.ID}, bson.M{"$set": bson.M{"helpfulVotes": votes, "helpfulCount": len(votes)}})
		if err != nil {
			return report, err
		}
		if result.MatchedCount != 1 {
			return report, errors.New("review disappeared during reconciliation")
		}
		report.Updated++
	}
	if err := cursor.Err(); err != nil {
		return report, err
	}
	return report, nil
}
