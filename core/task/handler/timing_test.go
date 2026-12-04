package handler

import (
	models "crawlablite.local/core/models/models/v2"
	"go.mongodb.org/mongo-driver/bson"
	"testing"
)

func TestTimingUpdateDoesNotOverwriteResultCounters(t *testing.T) {
	update := taskTimingUpdate(&models.TaskStatV2{ResultCount: 9, MySQLSubmitted: 12})
	fields := update["$set"].(bson.M)
	for _, key := range []string{"result_count", "mysql_submitted", "mysql_inserted", "mysql_skipped", "mysql_batches", "result_sync_ts"} {
		if _, ok := fields[key]; ok {
			t.Fatalf("timing update would overwrite %s", key)
		}
	}
}
