package resultsink

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/result"
	"crawlablite.local/db/mongo"
	"errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

func LoadDataSource(ctx context.Context, id primitive.ObjectID) (*models.ResultDataSourceV2, error) {
	ds, err := service.NewModelServiceV2[models.ResultDataSourceV2]().GetByIdContext(ctx, id)
	if err != nil {
		return nil, errors.New("result data source not found")
	}
	ds.Password, err = DecryptPassword(ds.EncryptedPassword)
	if err != nil {
		return nil, err
	}
	return ds, nil
}
func SpiderSnapshot(spider *models.SpiderV2) *models.ResultSinkSnapshot {
	return &models.ResultSinkSnapshot{DataSourceId: spider.DataSourceId, ColName: spider.ColName}
}
func TaskSnapshot(task *models.TaskV2, spider *models.SpiderV2) *models.ResultSinkSnapshot {
	if task.ResultSink != nil {
		return task.ResultSink
	}
	return SpiderSnapshot(spider)
}
func ValidateSnapshot(ctx context.Context, sink *models.ResultSinkSnapshot) error {
	if sink == nil {
		return errors.New("result sink is missing")
	}
	if sink.DataSourceId.IsZero() {
		_, err := result.ResultCollectionName(&models.SpiderV2{ColName: sink.ColName})
		return err
	}
	if err := ValidateIdentifier(sink.ColName); err != nil {
		return err
	}
	ds, err := service.NewModelServiceV2[models.ResultDataSourceV2]().GetByIdContext(ctx, sink.DataSourceId)
	if err != nil {
		return errors.New("result data source not found")
	}
	return ValidateConfig(ds)
}
func Insert(ctx context.Context, sink *models.ResultSinkSnapshot, taskID primitive.ObjectID, records []map[string]interface{}) error {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if err := ValidateSnapshot(ctx, sink); err != nil {
		return err
	}
	if !sink.DataSourceId.IsZero() {
		ds, err := LoadDataSource(ctx, sink.DataSourceId)
		if err != nil {
			return err
		}
		return InsertSQL(ctx, ds, sink.ColName, taskID, records)
	}
	if err := ensureMongoTaskIndex(ctx, sink.ColName); err != nil {
		return err
	}
	rows := make([]interface{}, len(records))
	for i, r := range records {
		rows[i] = r
	}
	_, err := mongo.GetMongoCol(sink.ColName).GetCollection().InsertMany(ctx, rows)
	return err
}
func Query(ctx context.Context, sink *models.ResultSinkSnapshot, taskID primitive.ObjectID, filter bson.M, page, size int) ([]bson.M, int, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if err := ValidateSnapshot(ctx, sink); err != nil {
		return nil, 0, err
	}
	if !sink.DataSourceId.IsZero() {
		ds, err := LoadDataSource(ctx, sink.DataSourceId)
		if err != nil {
			return nil, 0, err
		}
		return QuerySQL(ctx, ds, sink.ColName, taskID, filter, page, size)
	}
	if !taskID.IsZero() {
		filter = bson.M{"$and": []bson.M{{"_tid": taskID}, filter}}
	}
	col := mongo.GetMongoCol(sink.ColName).GetCollection()
	total, err := col.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	cursor, err := col.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetSkip(int64(page-1)*int64(size)).SetLimit(int64(size)))
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	rows := []bson.M{}
	if err = cursor.All(ctx, &rows); err != nil {
		return nil, 0, err
	}
	return rows, int(total), nil
}
