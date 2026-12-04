package models

import (
	"crawlablite.local/core/entity"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type SpiderV2 struct {
	any                   `collection:"spiders"`
	BaseModelV2[SpiderV2] `bson:",inline"`
	Name                  string               `json:"name" bson:"name"`                     // spider name
	ColId                 primitive.ObjectID   `json:"col_id" bson:"col_id"`                 // data collection id (deprecated) # TODO: remove this field in the future
	ColName               string               `json:"col_name,omitempty" bson:"col_name"`   // data collection name
	DataSourceId          primitive.ObjectID   `json:"data_source_id" bson:"data_source_id"` // data source id
	DataSource            *DatabaseV2          `json:"data_source,omitempty" bson:"-"`       // data source
	Description           string               `json:"description" bson:"description"`       // description
	ProjectId             primitive.ObjectID   `json:"project_id" bson:"project_id"`         // Project.Id
	Mode                  string               `json:"mode" bson:"mode"`                     // default Task.Mode
	NodeIds               []primitive.ObjectID `json:"node_ids" bson:"node_ids"`             // default Task.NodeIds
	GitId                 primitive.ObjectID   `json:"git_id" bson:"git_id"`                 // related Git.Id
	GitRootPath           string               `json:"git_root_path" bson:"git_root_path"`
	Git                   *GitV2               `json:"git,omitempty" bson:"-"`

	// Co-managers share crawler capabilities, never creator identity or global account rights.
	CollaboratorIDs []primitive.ObjectID `json:"collaborator_ids,omitempty" bson:"collaborator_ids,omitempty"`
	SharingRevision int64                `json:"sharing_revision,omitempty" bson:"sharing_revision,omitempty"`

	// Advisory metadata, independent of the actual result sink.
	StorageScan            *entity.StorageScanReport `json:"storage_scan,omitempty" bson:"storage_scan,omitempty"`
	StorageAnnotation      string                    `json:"storage_annotation,omitempty" bson:"storage_annotation,omitempty"`
	StorageAnnotationAt    time.Time                 `json:"storage_annotation_ts,omitempty" bson:"storage_annotation_ts,omitempty"`
	StorageAnnotationStale bool                      `json:"storage_annotation_stale" bson:"storage_annotation_stale"`
	StorageRevision        int64                     `json:"-" bson:"storage_revision,omitempty"`

	// stats
	Stat *SpiderStatV2 `json:"stat,omitempty" bson:"-"`

	// execution
	PythonEnvironmentId primitive.ObjectID `json:"python_environment_id,omitempty" bson:"python_environment_id,omitempty"`
	Cmd                 string             `json:"cmd" bson:"cmd"`     // execute command
	Param               string             `json:"param" bson:"param"` // default task param
	Priority            int                `json:"priority" bson:"priority"`
	AutoInstall         bool               `json:"auto_install" bson:"auto_install"`
}
