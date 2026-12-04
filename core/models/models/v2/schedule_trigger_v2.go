package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const ScheduleTriggerCollection = "schedule_triggers"
const ScheduleTriggerRetentionSeconds = 30 * 24 * 60 * 60

// ScheduleTrigger is separate from a task: a cron callback can fail before
// generating a task ID. The record deliberately contains no commands or secrets.
type ScheduleTrigger struct {
	ID          primitive.ObjectID   `json:"_id" bson:"_id"`
	ScheduleID  primitive.ObjectID   `json:"-" bson:"schedule_id"`
	SpiderID    primitive.ObjectID   `json:"-" bson:"spider_id"`
	TriggeredAt time.Time            `json:"triggered_at" bson:"triggered_at"`
	State       string               `json:"state" bson:"state"`
	Reason      string               `json:"reason,omitempty" bson:"reason,omitempty"`
	TaskIDs     []primitive.ObjectID `json:"task_ids,omitempty" bson:"task_ids,omitempty"`
	TaskCount   int                  `json:"task_count" bson:"task_count"`
}
