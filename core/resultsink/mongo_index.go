package resultsink

import (
	"context"
	"crawlablite.local/db/mongo"
	"go.mongodb.org/mongo-driver/bson"
	m "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"sync"
	"time"
)

var mongoIndexCache = struct {
	sync.Mutex
	names map[string]time.Time
}{names: map[string]time.Time{}}

func ensureMongoTaskIndex(ctx context.Context, name string) error {
	mongoIndexCache.Lock()
	ready := time.Since(mongoIndexCache.names[name]) < time.Hour
	mongoIndexCache.Unlock()
	if ready {
		return nil
	}
	// Non-unique; does not change save_items duplicate semantics.
	_, err := mongo.GetMongoCol(name).GetCollection().Indexes().CreateOne(ctx, m.IndexModel{Keys: bson.D{{Key: "_tid", Value: 1}, {Key: "_id", Value: -1}}, Options: options.Index().SetName("crawlablite_task_id")})
	if err != nil {
		return err
	}
	mongoIndexCache.Lock()
	defer mongoIndexCache.Unlock()
	if len(mongoIndexCache.names) >= 128 {
		mongoIndexCache.names = map[string]time.Time{}
	}
	mongoIndexCache.names[name] = time.Now()
	return nil
}
