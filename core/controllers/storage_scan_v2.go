package controllers

import (
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/storagecheck"
	"errors"
	"github.com/apex/log"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

func GetSpiderStorageScan(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	s, err := service.NewModelServiceV2[models.SpiderV2]().GetById(id)
	if err != nil {
		HandleErrorNotFound(c, err)
		return
	}
	HandleSuccessWithData(c, s.StorageScan)
}

func PostSpiderStorageScan(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	modelSvc := service.NewModelServiceV2[models.SpiderV2]()
	s, err := modelSvc.GetById(id)
	if err != nil {
		HandleErrorNotFound(c, err)
		return
	}
	root, err := spiderWorkspace(c)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	inspector := viper.GetString("storage.inspector")
	if inspector == "" {
		inspector = "../tools/inspect_storage.py"
	}
	report, err := storagecheck.Scan(c.Request.Context(), viper.GetString("workspace"), root, inspector, viper.GetString("storage.python"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	// A file mutation during inspection must not be overwritten by a fresh-looking report.
	query := bson.M{"_id": id, "storage_revision": s.StorageRevision}
	if s.StorageRevision == 0 {
		delete(query, "storage_revision")
		query["$or"] = []bson.M{{"storage_revision": 0}, {"storage_revision": bson.M{"$exists": false}}}
	}
	result, err := modelSvc.GetCol().GetCollection().UpdateOne(c.Request.Context(), query, bson.M{"$set": bson.M{"storage_scan": report}})
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	if result.MatchedCount == 0 {
		report.Stale = true
		report.Warnings = append(report.Warnings, "Files changed during inspection; rescan required.")
	}
	HandleSuccessWithData(c, report)
}

func PutSpiderStorageAnnotation(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	var input struct {
		Value string `json:"value"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	if !storagecheck.ValidAnnotation(input.Value) {
		HandleErrorBadRequest(c, errors.New("invalid storage annotation"))
		return
	}
	modelSvc := service.NewModelServiceV2[models.SpiderV2]()
	result, err := modelSvc.GetCol().GetCollection().UpdateOne(c.Request.Context(), bson.M{"_id": id}, bson.M{"$set": bson.M{
		"storage_annotation": input.Value, "storage_annotation_ts": time.Now().UTC(), "storage_annotation_stale": false,
	}})
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	if result.MatchedCount == 0 {
		HandleErrorNotFound(c, errors.New("spider not found"))
		return
	}
	HandleSuccess(c)
}

// Existing code/file APIs only invalidate the advisory report; they never change
// the result sink, database credentials, or the crawler's source code.
func invalidateSpiderStorageScan(c *gin.Context) {
	if c.Writer.Status() >= 400 {
		return
	}
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return
	}
	modelSvc := service.NewModelServiceV2[models.SpiderV2]()
	if err := modelSvc.UpdateById(id, bson.M{"$inc": bson.M{"storage_revision": 1}}); err != nil {
		log.Warnf("failed to invalidate storage scan revision: %v", err)
	}
	if err := modelSvc.UpdateOne(bson.M{"_id": id, "storage_scan": bson.M{"$type": "object"}}, bson.M{"$set": bson.M{"storage_scan.stale": true}}); err != nil {
		log.Warnf("failed to mark storage scan stale: %v", err)
	}
	if err := modelSvc.UpdateOne(bson.M{"_id": id, "storage_annotation": bson.M{"$in": []string{"self_managed", "not_self_managed"}}}, bson.M{"$set": bson.M{"storage_annotation_stale": true}}); err != nil {
		log.Warnf("failed to mark manual storage annotation stale: %v", err)
	}
}

// Server-owned fields cannot be overwritten through the ordinary spider form.
func preserveStorageMetadata(destination, source *models.SpiderV2) {
	destination.StorageScan = source.StorageScan
	destination.StorageAnnotation = source.StorageAnnotation
	destination.StorageAnnotationAt = source.StorageAnnotationAt
	destination.StorageRevision = source.StorageRevision
	destination.StorageAnnotationStale = source.StorageAnnotationStale
}
