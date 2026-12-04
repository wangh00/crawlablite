package result

import (
	models "crawlablite.local/core/models/models/v2"
	"errors"
	"strings"
)

// ResultCollectionName is shared by writes and reads in the community edition.
func ResultCollectionName(spider *models.SpiderV2) (string, error) {
	name := spider.ColName
	if strings.TrimSpace(name) == "" || strings.ContainsRune(name, '\x00') || strings.Contains(name, "$") || strings.HasPrefix(name, "system.") {
		return "", errors.New("configure a valid result collection name on the spider first")
	}
	// A result sink must never overwrite application control-plane collections.
	reserved := map[string]bool{
		"spiders": true, "tasks": true, "task_stats": true, "spider_stats": true,
		"task_queue": true, "projects": true, "nodes": true, "users": true,
		"tokens": true, "settings": true, "data_collections": true, "databases": true,
		"roles": true, "permissions": true, "user_roles": true, "role_permissions": true,
		"schedules": true, models.ScheduleTriggerCollection: true, "environments": true, "variables": true, "gits": true,
		"dependencies": true, "dependency_tasks": true, "dependency_settings": true,
		"dependency_logs": true, "metrics": true, "database_metrics": true,
		"data_sources": true, "notification_alerts": true, "notification_channels": true,
		"notification_requests": true, "notification_settings": true,
	}
	if reserved[name] {
		return "", errors.New("result collection name is reserved for platform metadata")
	}
	if !spider.DataSourceId.IsZero() {
		return "", errors.New("external destinations must use the result sink adapter, not the default MongoDB collection route")
	}
	return name, nil
}
