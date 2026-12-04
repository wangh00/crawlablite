package controllers

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/runpreset"
	"errors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongoDriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"net/http"
	"time"
)

func GetSpiderRunPresets(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil || id.IsZero() {
		HandleErrorBadRequest(c, errors.New("invalid spider id"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 6*time.Second)
	defer cancel()
	var state runpreset.State
	col := service.NewModelServiceV2[models.SpiderV2]().GetCol().GetCollection()
	err = col.FindOne(ctx, bson.M{"_id": id}, options.FindOne().SetProjection(bson.M{"run_presets": 1, "run_preset_revision": 1})).Decode(&state)
	if errors.Is(err, mongoDriver.ErrNoDocuments) {
		HandleErrorNotFound(c, errors.New("spider not found"))
		return
	}
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	if state.Presets == nil {
		state.Presets = []runpreset.Preset{}
	}
	HandleSuccessWithData(c, state)
}
func PutSpiderRunPresets(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil || id.IsZero() {
		HandleErrorBadRequest(c, errors.New("invalid spider id"))
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256*1024)
	var input struct {
		Presets  []runpreset.Preset `json:"presets"`
		Revision *int64             `json:"revision"`
	}
	if err = c.ShouldBindJSON(&input); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	if input.Revision == nil || *input.Revision < 0 || *input.Revision >= 1000000000 {
		HandleErrorBadRequest(c, errors.New("valid preset revision is required"))
		return
	}
	presets, err := runpreset.Normalize(input.Presets)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 6*time.Second)
	defer cancel()
	col := service.NewModelServiceV2[models.SpiderV2]().GetCol().GetCollection()
	res, err := col.UpdateOne(ctx, runpreset.RevisionQuery(id, *input.Revision), bson.M{"$set": bson.M{"run_presets": presets}, "$inc": bson.M{"run_preset_revision": 1}})
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	if res.MatchedCount == 0 {
		if err = col.FindOne(ctx, bson.M{"_id": id}, options.FindOne().SetProjection(bson.M{"_id": 1})).Err(); errors.Is(err, mongoDriver.ErrNoDocuments) {
			HandleErrorNotFound(c, errors.New("spider not found"))
			return
		}
		if err != nil {
			HandleErrorInternalServerError(c, err)
			return
		}
		c.JSON(http.StatusConflict, gin.H{"status": "error", "message": "Presets changed in another session. Reload before saving.", "error": "preset_revision_conflict"})
		return
	}
	HandleSuccessWithData(c, runpreset.State{Presets: presets, Revision: *input.Revision + 1})
}
