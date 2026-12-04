package entity

type NodeRuntime struct {
	Executable    string `json:"executable" bson:"executable"`
	Version       string `json:"version" bson:"version"`
	NpmExecutable string `json:"npm_executable" bson:"npm_executable"`
	NpmVersion    string `json:"npm_version" bson:"npm_version"`
	Status        string `json:"status" bson:"status"`
}

type NodeManifest struct {
	Path        string            `json:"path"`
	Digest      string            `json:"digest"`
	Entries     int               `json:"entries"`
	LockFile    string            `json:"lock_file"`
	Command     string            `json:"command"`
	Installable bool              `json:"installable"`
	Issues      []string          `json:"issues"`
	Files       []RequirementFile `json:"-"`
}
