package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

// ResultSinkSnapshot freezes the destination per queued task (not its credentials).
type ResultSinkSnapshot struct {
	DataSourceId primitive.ObjectID `json:"data_source_id" bson:"data_source_id"`
	ColName      string             `json:"col_name" bson:"col_name"`
}

type TaskV2 struct {
	ResultTableDeletedAt *time.Time `json:"result_table_deleted_ts,omitempty" bson:"result_table_deleted_ts,omitempty"`
	any                  `collection:"tasks"`
	BaseModelV2[TaskV2]  `bson:",inline"`
	TimeoutSeconds       int                        `json:"timeout_seconds,omitempty" bson:"timeout_seconds,omitempty"`
	Args                 []string                   `json:"args,omitempty" bson:"args,omitempty"`
	UseArgs              bool                       `json:"use_args" bson:"use_args"`
	SpiderId             primitive.ObjectID         `json:"spider_id" bson:"spider_id"`
	CanManage            *bool                      `json:"can_manage,omitempty" bson:"-"`
	ExecutionClaimed     bool                       `json:"execution_claimed,omitempty" bson:"execution_claimed,omitempty"`
	Status               string                     `json:"status" bson:"status"`
	NodeId               primitive.ObjectID         `json:"node_id" bson:"node_id"`
	Cmd                  string                     `json:"cmd" bson:"cmd"`
	Param                string                     `json:"param" bson:"param"`
	Error                string                     `json:"error" bson:"error"`
	Pid                  int                        `json:"pid" bson:"pid"`
	ScheduleId           primitive.ObjectID         `json:"schedule_id" bson:"schedule_id"`
	Type                 string                     `json:"type" bson:"type"`
	Mode                 string                     `json:"mode" bson:"mode"`
	NodeIds              []primitive.ObjectID       `json:"node_ids" bson:"node_ids"`
	ParentId             primitive.ObjectID         `json:"parent_id" bson:"parent_id"`
	Priority             int                        `json:"priority" bson:"priority"`
	ResultSink           *ResultSinkSnapshot        `json:"result_sink,omitempty" bson:"result_sink,omitempty"`
	PythonEnvironment    *PythonEnvironmentSnapshot `json:"python_environment,omitempty" bson:"python_environment,omitempty"`
	Stat                 *TaskStatV2                `json:"stat,omitempty" bson:"-"`
	HasSub               bool                       `json:"has_sub" json:"has_sub"`
	SubTasks             []TaskV2                   `json:"sub_tasks,omitempty" bson:"-"`
	Spider               *SpiderV2                  `json:"spider,omitempty" bson:"-"`
	UserId               primitive.ObjectID         `json:"-" bson:"-"`
}
