package ds

import (
	"crawlablite.local/core/interfaces"
	"time"
)

type DataSourceServiceOption func(svc interfaces.DataSourceService)

func WithMonitorInterval(duration time.Duration) DataSourceServiceOption {
	return func(svc interfaces.DataSourceService) {
		svc.SetMonitorInterval(duration)
	}
}
