package service

import (
	models "crawlablite.local/core/models/models/v2"
	"testing"
)

func TestTaskV2CollectionWithArgvFields(t *testing.T) {
	if got := getCollectionName[models.TaskV2](); got != "tasks" {
		t.Fatalf("TaskV2 collection = %q, want tasks", got)
	}
	if got := GetCollectionNameByInstance(models.TaskV2{}); got != "tasks" {
		t.Fatalf("instance collection = %q, want tasks", got)
	}
	if got := getCollectionName[models.SpiderV2](); got != "spiders" {
		t.Fatalf("SpiderV2 collection = %q, want spiders", got)
	}
}
