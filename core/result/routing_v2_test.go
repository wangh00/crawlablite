package result

import (
	models "crawlablite.local/core/models/models/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
)

func TestResultCollectionUsesConfiguredNameWithoutLegacyID(t *testing.T) {
	s := &models.SpiderV2{ColName: "results_fixture"}
	name, err := ResultCollectionName(s)
	if err != nil || name != s.ColName || !s.ColId.IsZero() {
		t.Fatal("name-based sink requires legacy metadata")
	}
}
func TestResultCollectionRejectsInvalidAndMetadataNames(t *testing.T) {
	for _, name := range []string{"", "  ", "spiders", "tasks", "users", "system.profile", "bad$collection", "nul\x00name"} {
		if _, err := ResultCollectionName(&models.SpiderV2{ColName: name}); err == nil {
			t.Fatalf("accepted %q", name)
		}
	}
	if _, err := ResultCollectionName(&models.SpiderV2{ColName: "rows", DataSourceId: primitive.NewObjectID()}); err == nil {
		t.Fatal("external sink silently fell back to local MongoDB")
	}
}
