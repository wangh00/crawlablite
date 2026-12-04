package database

import (
	"crawlablite.local/core/database/interfaces"
)

var serviceInstance interfaces.DatabaseRegistryService

func SetDatabaseRegistryService(svc interfaces.DatabaseRegistryService) {
	serviceInstance = svc
}

func GetDatabaseRegistryService() interfaces.DatabaseRegistryService {
	return serviceInstance
}
