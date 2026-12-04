package handler

import "crawlablite.local/core/constants"

func taskRuntimeEnvironment(taskID, address, authKey string) []string {
	if authKey == "" {
		authKey = constants.DefaultGrpcAuthKey
	}
	result := []string{"CRAWLABLITE_TASK_ID=" + taskID, "CRAWLABLITE_GRPC_AUTH_KEY=" + authKey}
	if address != "" {
		result = append(result, "CRAWLABLITE_GRPC_ADDRESS="+address)
	}
	return result
}
