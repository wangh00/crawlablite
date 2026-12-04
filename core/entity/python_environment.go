package entity

type PythonRuntime struct {
	Executable string `json:"executable" bson:"executable"`
	Version    string `json:"version" bson:"version"`
	// Empty on older agents or when no compatible bundled wheel is available.
	SDKUpgradeVersion string `json:"sdk_upgrade_version,omitempty" bson:"sdk_upgrade_version,omitempty"`
}
type PythonPackage struct {
	Name    string `json:"name" bson:"name"`
	Version string `json:"version" bson:"version"`
}
type RequirementFile struct {
	Path    string `json:"path" bson:"path"`
	Content string `json:"content" bson:"content"`
}
type RequirementIssue struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Code string `json:"code"`
}
type RequirementReport struct {
	Path        string             `json:"path"`
	Digest      string             `json:"digest"`
	Entries     int                `json:"entries"`
	Installable bool               `json:"installable"`
	Issues      []RequirementIssue `json:"issues"`
	Files       []RequirementFile  `json:"-"`
}
