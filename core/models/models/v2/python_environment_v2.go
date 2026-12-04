package models

import (
	"crawlablite.local/core/entity"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type PythonEnvironmentV2 struct {
	any                              `collection:"python_environments"`
	BaseModelV2[PythonEnvironmentV2] `bson:",inline"`
	Name                             string                 `json:"name" bson:"name"`
	Description                      string                 `json:"description" bson:"description"`
	NodeId                           primitive.ObjectID     `json:"node_id" bson:"node_id"`
	BasePython                       string                 `json:"base_python" bson:"base_python"`
	PythonVersion                    string                 `json:"python_version" bson:"python_version"`
	IndexURL                         string                 `json:"index_url" bson:"index_url"`
	WithSDK                          bool                   `json:"with_sdk" bson:"with_sdk"`
	Status                           string                 `json:"status" bson:"status"`
	Deleted                          bool                   `json:"deleted" bson:"deleted"`
	Packages                         []entity.PythonPackage `json:"packages" bson:"packages"`
	LastJobId                        primitive.ObjectID     `json:"last_job_id" bson:"last_job_id"`
	Error                            string                 `json:"error" bson:"error"`
}

type PythonEnvironmentSnapshot struct {
	Id     primitive.ObjectID `json:"id" bson:"id"`
	NodeId primitive.ObjectID `json:"node_id" bson:"node_id"`
	Name   string             `json:"name" bson:"name"`
}

type PythonEnvironmentJobV2 struct {
	any                                 `collection:"python_environment_jobs"`
	BaseModelV2[PythonEnvironmentJobV2] `bson:",inline"`
	EnvironmentId                       primitive.ObjectID       `json:"environment_id" bson:"environment_id"`
	NodeId                              primitive.ObjectID       `json:"node_id" bson:"node_id"`
	Kind                                string                   `json:"kind" bson:"kind"`
	ExpectedSDKVersion                  string                   `json:"expected_sdk_version,omitempty" bson:"expected_sdk_version,omitempty"`
	TargetSDKVersion                    string                   `json:"target_sdk_version,omitempty" bson:"target_sdk_version,omitempty"`
	Status                              string                   `json:"status" bson:"status"`
	Packages                            []string                 `json:"packages,omitempty" bson:"packages,omitempty"`
	RequirementPath                     string                   `json:"requirement_path,omitempty" bson:"requirement_path,omitempty"`
	RequirementDigest                   string                   `json:"requirement_digest,omitempty" bson:"requirement_digest,omitempty"`
	Files                               []entity.RequirementFile `json:"-" bson:"files,omitempty"`
	AgentId                             string                   `json:"-" bson:"agent_id,omitempty"`
	Lease                               string                   `json:"-" bson:"lease,omitempty"`
	StartedAt                           time.Time                `json:"started_ts,omitempty" bson:"started_ts,omitempty"`
	FinishedAt                          time.Time                `json:"finished_ts,omitempty" bson:"finished_ts,omitempty"`
	Logs                                string                   `json:"logs" bson:"logs"`
	Phase                               string                   `json:"phase,omitempty" bson:"phase,omitempty"`
	LogSequence                         int64                    `json:"log_sequence,omitempty" bson:"log_sequence,omitempty"`
	LogOffset                           int64                    `json:"log_offset,omitempty" bson:"log_offset,omitempty"`
	LogTruncated                        bool                     `json:"log_truncated" bson:"log_truncated,omitempty"`
	LogUpdatedAt                        time.Time                `json:"log_updated_ts,omitempty" bson:"log_updated_ts,omitempty"`
	Error                               string                   `json:"error" bson:"error"`
}
