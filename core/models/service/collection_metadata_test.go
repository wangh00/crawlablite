package service

import (
	models "crawlablite.local/core/models/models/v2"
	"testing"
)

func TestCollectionMetadataSurvivesAdditiveFields(t *testing.T) {
	fixtures := map[string]any{"tasks": models.TaskV2{}, "task_stats": models.TaskStatV2{}, "nodes": models.NodeV2{}, "spiders": models.SpiderV2{}}
	for want, value := range fixtures {
		if got := GetCollectionNameByInstance(value); got != want {
			t.Fatalf("%s mapped to %q", want, got)
		}
	}
	var v struct {
		Field int
		any   `collection:"test_fixture"`
	}
	if GetCollectionNameByInstance(&v) != "test_fixture" {
		t.Fatal("metadata depended on field order")
	}
}
