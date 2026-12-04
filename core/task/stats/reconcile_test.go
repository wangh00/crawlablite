package stats

import (
	"crawlablite.local/core/resultsink"
	"go.mongodb.org/mongo-driver/bson"
	"testing"
)

func TestMySQLCountersUseInsertedNotSubmitted(t *testing.T) {
	inc := mysqlStatsUpdate(resultsink.MySQLSaveResult{Submitted: 5, Inserted: 3, Skipped: 2})["$inc"].(bson.M)
	if inc["result_count"] != 3 || inc["mysql_submitted"] != 5 || inc["mysql_skipped"] != 2 || inc["mysql_batches"] != 1 {
		t.Fatal(inc)
	}
	if terminalTask("running") || terminalTask("pending") || !terminalTask("finished") {
		t.Fatal("terminal guard failed")
	}
}
