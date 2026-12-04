package resultsink

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
)

func TestMaintenanceItemIDs(t *testing.T) {
	id := primitive.NewObjectID().Hex()
	for _, ids := range [][]string{{id, id}, {"invalid"}, {"000000000000000000000000"}} {
		if _, e := validateItemIDs(ids); e == nil {
			t.Fatal("invalid selection accepted")
		}
	}
	if ids, e := validateItemIDs([]string{id}); e != nil || len(ids) != 1 {
		t.Fatal(e)
	}
	large := make([]string, 501)
	if _, e := validateItemIDs(large); e == nil {
		t.Fatal("unbounded selection accepted")
	}
}
