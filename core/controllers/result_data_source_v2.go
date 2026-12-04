package controllers

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/resultsink"
	"crawlablite.local/db/mongo"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"strconv"
	"strings"
	"time"
)

func resultDataSourceID(c *gin.Context) (primitive.ObjectID, error) {
	return primitive.ObjectIDFromHex(c.Param("id"))
}
func bindResultDataSource(c *gin.Context, existing *models.ResultDataSourceV2) (*models.ResultDataSourceV2, *string, error) {
	raw := map[string]json.RawMessage{}
	if err := c.ShouldBindJSON(&raw); err != nil {
		return nil, nil, errors.New("invalid data source JSON")
	}
	ds := &models.ResultDataSourceV2{AutoCreateTable: true}
	if existing != nil {
		*ds = *existing
	}
	// Explicit field allowlist: clients cannot set ciphertext, identities, timestamps or connection-test status.
	allowed := map[string]bool{"name": true, "type": true, "connect_type": true, "host": true, "port": true, "database": true, "schema": true, "username": true, "tls_mode": true, "auto_create_table": true, "description": true}
	var password *string
	if b, ok := raw["password"]; ok {
		var p string
		if err := json.Unmarshal(b, &p); err != nil {
			return nil, nil, errors.New("password must be a string")
		}
		password = &p
	}
	fields := map[string]json.RawMessage{}
	for k, v := range raw {
		if allowed[k] {
			fields[k] = v
		}
	}
	if b, ok := fields["port"]; ok {
		var n int
		if err := json.Unmarshal(b, &n); err != nil {
			var s string
			if err = json.Unmarshal(b, &s); err != nil {
				return nil, nil, errors.New("invalid port")
			}
			var err error
			n, err = strconv.Atoi(s)
			if err != nil {
				return nil, nil, errors.New("invalid port")
			}
		}
		fields["port"], _ = json.Marshal(n)
	}
	b, _ := json.Marshal(fields)
	if err := json.Unmarshal(b, ds); err != nil {
		return nil, nil, errors.New("invalid data source fields")
	}
	if err := resultsink.ValidateConfig(ds); err != nil {
		return nil, nil, err
	}
	return ds, password, nil
}
func GetResultDataSources(c *gin.Context) {
	query := bson.M{}
	if c.Query("conditions") != "" {
		var err error
		query, err = GetFilterQuery(c)
		if err != nil {
			HandleErrorBadRequest(c, err)
			return
		}
	}
	// Password/ciphertext fields are neither searchable nor returned.
	for k := range query {
		if k != "name" && k != "type" && k != "status" && k != "description" && k != "host" && k != "database" {
			HandleErrorBadRequest(c, errors.New("unsupported data source filter"))
			return
		}
	}
	all := MustGetFilterAll(c)
	p, err := GetPagination(c)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	opts := &mongo.FindOptions{Sort: bson.D{{Key: "created_ts", Value: -1}}}
	if !all {
		if p.Page < 1 {
			p.Page = 1
		}
		if p.Size < 1 {
			p.Size = 10
		}
		if p.Size > 1000 {
			p.Size = 1000
		}
		opts.Skip = (p.Page - 1) * p.Size
		opts.Limit = p.Size
	}
	svc := service.NewModelServiceV2[models.ResultDataSourceV2]()
	items, err := svc.GetManyContext(c.Request.Context(), query, opts)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	if items == nil {
		items = []models.ResultDataSourceV2{}
	}
	count, err := mongo.GetMongoCol("data_sources").GetCollection().CountDocuments(c.Request.Context(), query)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	HandleSuccessWithListData(c, items, int(count))
}
func GetResultDataSource(c *gin.Context) {
	id, err := resultDataSourceID(c)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	ds, err := service.NewModelServiceV2[models.ResultDataSourceV2]().GetByIdContext(c.Request.Context(), id)
	if err != nil {
		HandleErrorNotFound(c, errors.New("data source not found"))
		return
	}
	HandleSuccessWithData(c, ds)
}
func PostResultDataSource(c *gin.Context) {
	ds, p, err := bindResultDataSource(c, nil)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	if p == nil {
		empty := ""
		p = &empty
	}
	ds.EncryptedPassword, err = resultsink.EncryptPassword(*p)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	u := GetUserFromContextV2(c)
	ds.SetId(primitive.NewObjectID())
	ds.SetCreated(u.Id)
	ds.SetUpdated(u.Id)
	ds.Status = "off"
	ds.Error = "Not tested"
	_, err = service.NewModelServiceV2[models.ResultDataSourceV2]().InsertOne(*ds)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	HandleSuccessWithData(c, ds)
}
func dataSourceHasTask(ctx context.Context, id primitive.ObjectID) (bool, error) {
	n, err := mongo.GetMongoCol("tasks").GetCollection().CountDocuments(ctx, bson.M{"result_sink.data_source_id": id})
	return n > 0, err
}
func sameDataSourceDestination(a, b *models.ResultDataSourceV2) bool {
	return a.Type == b.Type && a.Host == b.Host && a.Port == b.Port && a.Database == b.Database && a.Schema == b.Schema
}
func PutResultDataSource(c *gin.Context) {
	id, err := resultDataSourceID(c)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	svc := service.NewModelServiceV2[models.ResultDataSourceV2]()
	old, err := svc.GetByIdContext(c.Request.Context(), id)
	if err != nil {
		HandleErrorNotFound(c, errors.New("data source not found"))
		return
	}
	ds, p, err := bindResultDataSource(c, old)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	if !sameDataSourceDestination(ds, old) {
		used, e := dataSourceHasTask(c.Request.Context(), id)
		if e != nil {
			HandleErrorInternalServerError(c, e)
			return
		}
		if used {
			HandleErrorBadRequest(c, errors.New("this destination is referenced by historical tasks; create a new data source instead"))
			return
		}
	}
	// Missing/blank password on ordinary edit keeps it; change-password explicitly allows empty passwords.
	if p != nil && *p != "" {
		ds.EncryptedPassword, err = resultsink.EncryptPassword(*p)
		if err != nil {
			HandleErrorInternalServerError(c, err)
			return
		}
	}
	ds.Status = "off"
	ds.Error = "Not tested after editing"
	ds.SetUpdated(GetUserFromContextV2(c).Id)
	if err = svc.ReplaceByIdContext(c.Request.Context(), id, *ds); err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	HandleSuccessWithData(c, ds)
}
func PostResultDataSourcePassword(c *gin.Context) {
	id, err := resultDataSourceID(c)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	var in struct {
		Password *string `json:"password"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Password == nil {
		HandleErrorBadRequest(c, errors.New("password is required"))
		return
	}
	svc := service.NewModelServiceV2[models.ResultDataSourceV2]()
	if _, err = svc.GetByIdContext(c.Request.Context(), id); err != nil {
		HandleErrorNotFound(c, errors.New("data source not found"))
		return
	}
	encrypted, err := resultsink.EncryptPassword(*in.Password)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	if err = svc.UpdateByIdContext(c.Request.Context(), id, bson.M{"$set": bson.M{"encrypted_password": encrypted, "status": "off", "error": "Not tested after password change", "updated_ts": time.Now()}}); err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	HandleSuccess(c)
}
func PostResultDataSourceTest(c *gin.Context) {
	var ds *models.ResultDataSourceV2
	var err error
	id := primitive.NilObjectID
	if c.Param("id") != "" {
		id, err = resultDataSourceID(c)
		if err == nil {
			ds, err = resultsink.LoadDataSource(c.Request.Context(), id)
		}
	} else {
		var p *string
		ds, p, err = bindResultDataSource(c, nil)
		if err == nil && p != nil {
			ds.Password = *p
		}
	}
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	err = resultsink.TestConnection(ctx, ds)
	status, message := "on", ""
	if err != nil {
		status = "off"
		message = err.Error()
	}
	if !id.IsZero() {
		if e := service.NewModelServiceV2[models.ResultDataSourceV2]().UpdateByIdContext(c.Request.Context(), id, bson.M{"$set": bson.M{"status": status, "error": message}}); e != nil {
			HandleErrorInternalServerError(c, e)
			return
		}
	}
	HandleSuccessWithData(c, gin.H{"connected": err == nil, "status": status, "error": message, "message": "Connection test only: no tables created, no rows written"})
}
func DeleteResultDataSource(c *gin.Context) {
	id, err := resultDataSourceID(c)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	used, err := dataSourceHasTask(c.Request.Context(), id)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	n, err := mongo.GetMongoCol("spiders").GetCollection().CountDocuments(c.Request.Context(), bson.M{"data_source_id": id})
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	if used || n > 0 {
		HandleErrorBadRequest(c, errors.New("data source is referenced by spiders/tasks; it cannot be deleted"))
		return
	}
	if err = service.NewModelServiceV2[models.ResultDataSourceV2]().DeleteByIdContext(c.Request.Context(), id); err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	HandleSuccess(c)
}

func freezeLegacyTaskSinks(c *gin.Context, old *models.SpiderV2) error {
	_, err := mongo.GetMongoCol("tasks").GetCollection().UpdateMany(c.Request.Context(), bson.M{"spider_id": old.Id, "$or": []bson.M{{"result_sink": bson.M{"$exists": false}}, {"result_sink": nil}}}, bson.M{"$set": bson.M{"result_sink": resultsink.SpiderSnapshot(old)}})
	return err
}

func PatchSpidersWithSinkGuard(c *gin.Context) {
	var payload struct {
		Ids    []primitive.ObjectID `json:"ids"`
		Update bson.M               `json:"update"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	for k := range payload.Update {
		if k == "run_presets" || k == "run_preset_revision" || strings.HasPrefix(k, "run_presets.") || strings.HasPrefix(k, "run_preset_revision.") {
			HandleErrorBadRequest(c, errors.New("change parameter presets using the run-presets API"))
			return
		}
		if k == "data_source_id" || k == "col_name" || k == "col_id" {
			HandleErrorBadRequest(c, errors.New("change result destination per spider using the result sink settings"))
			return
		}
	}
	if err := service.NewModelServiceV2[models.SpiderV2]().UpdateMany(bson.M{"_id": bson.M{"$in": payload.Ids}}, bson.M{"$set": payload.Update}); err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	HandleSuccess(c)
}
