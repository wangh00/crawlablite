package stats

import (
	"context"
	"crawlablite.local/core/constants"
	"crawlablite.local/core/lifecycle"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/resultsink"
	"crawlablite.local/db/mongo"
	"errors"
	"github.com/apex/log"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"sync"
	"time"
)

var reconcileLock sync.Mutex

func terminalTask(status string) bool {
	return status == constants.TaskStatusFinished || status == constants.TaskStatusError || status == constants.TaskStatusCancelled
}

// SQL is the authority for persisted rows. Do not reconcile active tasks or replay INSERTs.
func ReconcileSQLTask(ctx context.Context, id primitive.ObjectID) (int64, error) {
	lifecycle.Gate.RLock()
	defer lifecycle.Gate.RUnlock()
	reconcileLock.Lock()
	defer reconcileLock.Unlock()
	task, err := service.NewModelServiceV2[models.TaskV2]().GetByIdContext(ctx, id)
	if err != nil {
		return 0, err
	}
	if !terminalTask(task.Status) {
		return 0, errors.New("only terminal tasks can be reconciled")
	}
	stat, err := service.NewModelServiceV2[models.TaskStatV2]().GetByIdContext(ctx, id)
	if err != nil {
		return 0, err
	}
	if stat.EndTs.IsZero() || time.Since(stat.EndTs) < 10*time.Second {
		return 0, errors.New("wait 10 seconds after task completion before reconciliation")
	}
	sink := task.ResultSink
	if sink == nil {
		spider, e := service.NewModelServiceV2[models.SpiderV2]().GetByIdContext(ctx, task.SpiderId)
		if e != nil {
			return 0, e
		}
		sink = resultsink.SpiderSnapshot(spider)
	}
	if sink.DataSourceId.IsZero() {
		return 0, errors.New("reconciliation is for external SQL result sinks only")
	}
	ds, err := resultsink.LoadDataSource(ctx, sink.DataSourceId)
	if err != nil {
		return 0, err
	}
	var count int64
	if task.ResultTableDeletedAt != nil {
		count, err = resultsink.CountResults(ctx, sink, id)
	} else {
		count, err = resultsink.CountSQL(ctx, ds, sink.ColName, id)
	}
	if err != nil {
		return 0, err
	}
	// Never replace timing/counter fields read from a stale TaskStat snapshot.
	_, err = mongo.GetMongoCol("task_stats").GetCollection().UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"result_count": count, "result_sync_ts": time.Now().UTC()}})
	if err != nil {
		return 0, err
	}
	// Idempotent recomputation also repairs a crash between the two Mongo updates.
	pipe := []bson.M{
		{"$match": bson.M{"spider_id": task.SpiderId, "status": bson.M{"$in": []string{constants.TaskStatusFinished, constants.TaskStatusError, constants.TaskStatusCancelled}}}},
		{"$lookup": bson.M{"from": "task_stats", "localField": "_id", "foreignField": "_id", "as": "stat"}},
		{"$unwind": "$stat"},
		{"$group": bson.M{"_id": nil, "count": bson.M{"$sum": "$stat.result_count"}}},
	}
	cur, err := mongo.GetMongoCol("tasks").GetCollection().Aggregate(ctx, pipe)
	if err != nil {
		return 0, err
	}
	defer cur.Close(ctx)
	var totals []struct {
		Count int64 `bson:"count"`
	}
	if err = cur.All(ctx, &totals); err != nil {
		return 0, err
	}
	var total int64
	if len(totals) > 0 {
		total = totals[0].Count
	}
	_, err = mongo.GetMongoCol("spider_stats").GetCollection().UpdateOne(ctx, bson.M{"_id": task.SpiderId}, bson.M{"$set": bson.M{"results": total}})
	return count, err
}

// Low-frequency, bounded scanning. Each task count uses its existing _tid index.
func (svc *ServiceV2) reconcileLoop() {
	if !svc.nodeCfgSvc.IsMaster() {
		return
	}
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()
	var after primitive.ObjectID
	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		q := bson.M{"status": bson.M{"$in": []string{constants.TaskStatusFinished, constants.TaskStatusError, constants.TaskStatusCancelled}}, "result_sink.data_source_id": bson.M{"$exists": true, "$ne": primitive.NilObjectID}}
		if !after.IsZero() {
			q["_id"] = bson.M{"$gt": after}
		}
		cur, err := mongo.GetMongoCol("tasks").GetCollection().Find(ctx, q, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(10))
		if err != nil {
			cancel()
			continue
		}
		var tasks []models.TaskV2
		err = cur.All(ctx, &tasks)
		cur.Close(ctx)
		cancel()
		if err != nil {
			continue
		}
		if len(tasks) == 0 {
			after = primitive.NilObjectID
			continue
		}
		for _, task := range tasks {
			ctx, cancel = context.WithTimeout(context.Background(), 6*time.Second)
			_, err = ReconcileSQLTask(ctx, task.Id)
			cancel()
			if err != nil {
				log.Warnf("SQL result count reconciliation deferred for task %s", task.Id.Hex())
			}
			after = task.Id
		}
	}
}
