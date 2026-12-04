package models

import (
	"crawlablite.local/core/entity"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type NodeDependencyV2 struct {
	any                           `collection:"node_dependencies"`
	BaseModelV2[NodeDependencyV2] `bson:",inline"`
	SpiderId                      primitive.ObjectID     `json:"spider_id" bson:"spider_id"`
	NodeId                        primitive.ObjectID     `json:"node_id" bson:"node_id"`
	Path                          string                 `json:"path" bson:"path"`
	Registry                      string                 `json:"registry" bson:"registry"`
	Digest                        string                 `json:"digest" bson:"digest"`
	Status                        string                 `json:"status" bson:"status"`
	LastJobId                     primitive.ObjectID     `json:"last_job_id" bson:"last_job_id"`
	Packages                      []entity.PythonPackage `json:"packages" bson:"packages"`
	Error                         string                 `json:"error" bson:"error"`
}

type NodeDependencyJobV2 struct {
	any                              `collection:"node_dependency_jobs"`
	BaseModelV2[NodeDependencyJobV2] `bson:",inline"`
	DependencyId                     primitive.ObjectID       `json:"dependency_id" bson:"dependency_id"`
	SpiderId                         primitive.ObjectID       `json:"spider_id" bson:"spider_id"`
	NodeId                           primitive.ObjectID       `json:"node_id" bson:"node_id"`
	RequirementPath                  string                   `json:"requirement_path" bson:"requirement_path"`
	Digest                           string                   `json:"digest" bson:"digest"`
	Registry                         string                   `json:"registry" bson:"registry"`
	Command                          string                   `json:"command" bson:"command"`
	Kind                             string                   `json:"kind" bson:"kind"`
	Status                           string                   `json:"status" bson:"status"`
	Phase                            string                   `json:"phase" bson:"phase"`
	Logs                             string                   `json:"logs" bson:"logs"`
	Error                            string                   `json:"error" bson:"error"`
	LogSequence                      int64                    `json:"log_sequence" bson:"log_sequence"`
	LogOffset                        int64                    `json:"log_offset" bson:"log_offset"`
	LogTruncated                     bool                     `json:"log_truncated" bson:"log_truncated"`
	LogUpdatedAt                     time.Time                `json:"log_updated_ts" bson:"log_updated_ts"`
	StartedAt                        time.Time                `json:"started_ts" bson:"started_ts"`
	FinishedAt                       time.Time                `json:"finished_ts" bson:"finished_ts"`
	Files                            []entity.RequirementFile `json:"-" bson:"files"`
	AgentId                          string                   `json:"-" bson:"agent_id"`
	Lease                            string                   `json:"-" bson:"lease"`
}
