package models

// ResultDataSourceV2 is control-plane configuration; result rows live in the selected SQL database.
// Never serialize credentials, including ciphertext, to API clients.
type ResultDataSourceV2 struct {
	any                             `collection:"data_sources"`
	BaseModelV2[ResultDataSourceV2] `bson:",inline"`
	Name                            string `json:"name" bson:"name"`
	Type                            string `json:"type" bson:"type"`
	ConnectType                     string `json:"connect_type" bson:"connect_type"`
	Host                            string `json:"host" bson:"host"`
	Port                            int    `json:"port" bson:"port"`
	Database                        string `json:"database" bson:"database"`
	Schema                          string `json:"schema" bson:"schema"`
	Username                        string `json:"username" bson:"username"`
	Password                        string `json:"-" bson:"-"`
	EncryptedPassword               string `json:"-" bson:"encrypted_password"`
	TLSMode                         string `json:"tls_mode" bson:"tls_mode"`
	AutoCreateTable                 bool   `json:"auto_create_table" bson:"auto_create_table"`
	Description                     string `json:"description" bson:"description"`
	Status                          string `json:"status" bson:"status"`
	Error                           string `json:"error" bson:"error"`
}
