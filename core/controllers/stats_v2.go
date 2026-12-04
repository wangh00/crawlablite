package controllers

import (
	"crawlablite.local/core/stats"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"time"
)

// Build the rolling window per request, using the timestamp written by V2 models.
// Preserve the existing 30-day statistics scope; do not migrate stored records.
func statsDefaultQuery(now time.Time) bson.M {
	return bson.M{
		"created_ts": bson.M{"$gte": now.Add(-30 * 24 * time.Hour)},
	}
}

func GetStatsOverview(c *gin.Context) {
	data, err := stats.GetStatsService().GetOverviewStats(statsDefaultQuery(time.Now()))
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	HandleSuccessWithData(c, data)
}

func GetStatsDaily(c *gin.Context) {
	data, err := stats.GetStatsService().GetDailyStats(statsDefaultQuery(time.Now()))
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	HandleSuccessWithData(c, data)
}

func GetStatsTasks(c *gin.Context) {
	data, err := stats.GetStatsService().GetTaskStats(statsDefaultQuery(time.Now()))
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	HandleSuccessWithData(c, data)
}
