package review

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestReconcileHelpfulRecordKeepsConsistentCount(t *testing.T) {
	votes := []bson.ObjectID{bson.NewObjectID(), bson.NewObjectID()}
	corrected, divergent, err := reconcileHelpfulRecord(helpfulRecord{HelpfulCount: 2, HelpfulVotes: bson.RawValue{Type: bson.TypeArray, Value: mustBSONArray(t, votes)}})
	if err != nil || divergent || len(corrected) != 2 {
		t.Fatalf("unexpected result: votes=%d divergent=%v err=%v", len(corrected), divergent, err)
	}
}

func TestReconcileHelpfulRecordDetectsLowerAndHigherCounts(t *testing.T) {
	votes := []bson.ObjectID{bson.NewObjectID(), bson.NewObjectID()}
	for _, count := range []int{1, 3} {
		_, divergent, err := reconcileHelpfulRecord(helpfulRecord{HelpfulCount: count, HelpfulVotes: bson.RawValue{Type: bson.TypeArray, Value: mustBSONArray(t, votes)}})
		if err != nil || !divergent {
			t.Fatalf("count %d: divergent=%v err=%v", count, divergent, err)
		}
	}
}

func TestReconcileHelpfulRecordNormalizesMissingAndNullVotes(t *testing.T) {
	for _, value := range []bson.RawValue{{}, {Type: bson.TypeNull}} {
		votes, divergent, err := reconcileHelpfulRecord(helpfulRecord{HelpfulCount: 0, HelpfulVotes: value})
		if err != nil || !divergent || len(votes) != 0 {
			t.Fatalf("unexpected normalization: votes=%v divergent=%v err=%v", votes, divergent, err)
		}
	}
}

func mustBSONArray(t *testing.T, votes []bson.ObjectID) []byte {
	t.Helper()
	_, value, err := bson.MarshalValue(votes)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
