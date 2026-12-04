package controllers

import (
	"crawlablite.local/core/constants"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/resultsink"
	"errors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongo2 "go.mongodb.org/mongo-driver/mongo"
)

// Resolve the sink via the spider, never an arbitrary user-supplied collection name.
func GetSpiderData(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	spider, err := service.NewModelServiceV2[models.SpiderV2]().GetById(id)
	if errors.Is(err, mongo2.ErrNoDocuments) {
		HandleErrorNotFound(c, err)
		return
	}
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	getResultSinkData(c, resultsink.SpiderSnapshot(spider), primitive.NilObjectID)
}

func getResultSinkData(c *gin.Context, sink *models.ResultSinkSnapshot, taskID primitive.ObjectID) {
	p, err := GetPagination(c)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Size < 1 {
		p.Size = GetDefaultPagination().Size
	}
	if p.Size > 1000 {
		p.Size = 1000
	}
	query := bson.M{}
	if c.Query(constants.FilterQueryFieldConditions) != "" {
		query, err = GetFilterQuery(c)
		if err != nil {
			HandleErrorBadRequest(c, err)
			return
		}
	}
	query, err = memberResultFilter(c, taskID, query)
	if err != nil {
		accessError(c, err)
		return
	}
	rows, total, err := resultsink.Query(c.Request.Context(), sink, taskID, query, p.Page, p.Size)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	HandleSuccessWithListData(c, rows, total)
}

// A supplied filter cannot override the task restriction.
func scopeResultQuery(query bson.M, taskID primitive.ObjectID) bson.M {
	if taskID.IsZero() {
		return query
	}
	return bson.M{"$and": []bson.M{{constants.TaskKey: taskID}, query}}
}
