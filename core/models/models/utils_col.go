package models

import (
	"crawlablite.local/core/interfaces"
	"crawlablite.local/core/utils/binders"
)

func GetModelColName(id interfaces.ModelId) (colName string) {
	return binders.NewColNameBinder(id).MustBindString()
}
