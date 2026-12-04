package stats

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
	"time"
)

func TestFirstDatabaseServiceItemIsReturnedAndCached(t *testing.T) {
	svc := &ServiceV2{databaseServiceItems: map[string]*databaseServiceItem{}}
	taskID, dbID := primitive.NewObjectID(), primitive.NewObjectID()
	first := svc.cacheDatabaseServiceItem(taskID, dbID, "rows")
	if first == nil || first != svc.databaseServiceItems[taskID.Hex()] {
		t.Fatal("first-use result is not the cached object")
	}
	if first.taskId != taskID || first.dbId != dbID || first.tableName != "rows" || first.time.IsZero() {
		t.Fatal("cached routing metadata lost")
	}
	first.time = time.Time{}
	hit, err := svc.getDatabaseServiceItem(taskID)
	if err != nil || hit != first || hit.time.IsZero() {
		t.Fatal("cache hit did not return and refresh the same item")
	}
}
