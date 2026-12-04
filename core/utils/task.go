package utils

import "crawlablite.local/core/constants"

func IsCancellable(status string) bool {
	switch status {
	case constants.TaskStatusPending,
		constants.TaskStatusRunning:
		return true
	default:
		return false
	}
}
