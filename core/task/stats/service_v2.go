package stats

import (
	"context"
	"crawlablite.local/core/interfaces"
	"crawlablite.local/core/lifecycle"
	models2 "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	nodeconfig "crawlablite.local/core/node/config"
	"crawlablite.local/core/resultsink"
	"crawlablite.local/core/task/log"
	"crawlablite.local/trace"
	"errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"sync"
	"time"
)

type databaseServiceItem struct {
	taskId    primitive.ObjectID
	dbId      primitive.ObjectID
	tableName string
	time      time.Time
}

type ServiceV2 struct {
	// dependencies
	nodeCfgSvc interfaces.NodeConfigService

	// internals
	mu                   sync.Mutex
	databaseServiceItems map[string]*databaseServiceItem
	databaseServiceTll   time.Duration
	logDriver            log.Driver
}

func (svc *ServiceV2) Init() (err error) {
	go svc.cleanup()
	go svc.reconcileLoop()
	return nil
}

func (svc *ServiceV2) InsertData(taskId primitive.ObjectID, records ...map[string]interface{}) (err error) {
	lifecycle.Gate.RLock()
	defer lifecycle.Gate.RUnlock()
	if e := writableTask(taskId); e != nil {
		return e
	}
	if len(records) == 0 {
		return nil
	}
	item, err := svc.getDatabaseServiceItem(taskId)
	if err != nil {
		return err
	}
	sink := &models2.ResultSinkSnapshot{DataSourceId: item.dbId, ColName: item.tableName}
	if err = resultsink.Insert(context.Background(), sink, taskId, records); err != nil {
		return err
	}
	svc.updateTaskStats(taskId, len(records))
	return nil
}

// MySQL-only path. Legacy InsertData keeps its original behavior and statistics.
func (svc *ServiceV2) InsertMySQLData(taskId primitive.ObjectID, records []map[string]interface{}, opts resultsink.MySQLOptions) (resultsink.MySQLSaveResult, error) {
	lifecycle.Gate.RLock()
	defer lifecycle.Gate.RUnlock()
	if e := writableTask(taskId); e != nil {
		return resultsink.MySQLSaveResult{}, e
	}
	item, err := svc.getDatabaseServiceItem(taskId)
	if err != nil {
		return resultsink.MySQLSaveResult{}, err
	}
	sink := &models2.ResultSinkSnapshot{DataSourceId: item.dbId, ColName: item.tableName}
	outcome, err := resultsink.InsertMySQL(context.Background(), sink, taskId, records, opts)
	if err != nil {
		return outcome, err
	}
	svc.updateMySQLStats(taskId, outcome)
	return outcome, nil
}

func (svc *ServiceV2) InsertLogs(id primitive.ObjectID, logs ...string) (err error) {
	lifecycle.Gate.RLock()
	defer lifecycle.Gate.RUnlock()
	if _, e := service.NewModelServiceV2[models2.TaskV2]().GetById(id); e != nil {
		return e
	}

	if err := svc.logDriver.WriteLines(id.Hex(), logs); err != nil {
		return err
	}
	return nil
}

func (svc *ServiceV2) getDatabaseServiceItem(taskId primitive.ObjectID) (item *databaseServiceItem, err error) {
	// atomic operation
	svc.mu.Lock()
	defer svc.mu.Unlock()

	// attempt to get from cache
	item, ok := svc.databaseServiceItems[taskId.Hex()]
	if ok {
		// hit in cache
		item.time = time.Now()
		return item, nil
	}

	// task
	t, err := service.NewModelServiceV2[models2.TaskV2]().GetById(taskId)
	if err != nil {
		return nil, err
	}

	// spider
	s, err := service.NewModelServiceV2[models2.SpiderV2]().GetById(t.SpiderId)
	if err != nil {
		return nil, err
	}

	sink := resultsink.TaskSnapshot(t, s)
	if err := resultsink.ValidateSnapshot(context.Background(), sink); err != nil {
		return nil, err
	}
	return svc.cacheDatabaseServiceItem(taskId, sink.DataSourceId, sink.ColName), nil
}

// Caller holds svc.mu. Kept separate so first-use/cache-hit behavior can be tested without a database.
func (svc *ServiceV2) cacheDatabaseServiceItem(taskId, dbId primitive.ObjectID, tableName string) *databaseServiceItem {
	item := &databaseServiceItem{
		taskId: taskId, dbId: dbId, tableName: tableName, time: time.Now(),
	}
	svc.databaseServiceItems[taskId.Hex()] = item
	return item
}

func (svc *ServiceV2) updateTaskStats(id primitive.ObjectID, resultCount int) {
	err := service.NewModelServiceV2[models2.TaskStatV2]().UpdateById(id, bson.M{
		"$inc": bson.M{
			"result_count": resultCount,
		},
	})
	if err != nil {
		trace.PrintError(err)
	}
}

func mysqlStatsUpdate(outcome resultsink.MySQLSaveResult) bson.M {
	return bson.M{"$inc": bson.M{"result_count": outcome.Inserted, "mysql_submitted": outcome.Submitted, "mysql_inserted": outcome.Inserted, "mysql_skipped": outcome.Skipped, "mysql_batches": 1}}
}
func (svc *ServiceV2) updateMySQLStats(id primitive.ObjectID, outcome resultsink.MySQLSaveResult) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := service.NewModelServiceV2[models2.TaskStatV2]().UpdateByIdContext(ctx, id, mysqlStatsUpdate(outcome)); err != nil {
		trace.PrintError(err)
	}
}

func (svc *ServiceV2) cleanup() {
	for {
		// atomic operation
		svc.mu.Lock()

		for k, v := range svc.databaseServiceItems {
			if time.Now().After(v.time.Add(svc.databaseServiceTll)) {
				delete(svc.databaseServiceItems, k)
			}
		}

		svc.mu.Unlock()

		time.Sleep(10 * time.Minute)
	}
}

func NewTaskStatsServiceV2() (svc2 *ServiceV2, err error) {
	// service
	svc := &ServiceV2{
		mu:                   sync.Mutex{},
		databaseServiceItems: map[string]*databaseServiceItem{},
		databaseServiceTll:   10 * time.Minute,
	}

	svc.nodeCfgSvc = nodeconfig.GetNodeConfigService()

	// log driver
	svc.logDriver, err = log.GetLogDriver(log.DriverTypeFile)
	if err != nil {
		return nil, err
	}

	if driver, ok := svc.logDriver.(*log.FileLogDriver); ok {
		driver.SetActiveTasksProvider(activeLogTaskIDs)
	}
	if err = svc.Init(); err != nil {
		return nil, err
	}
	return svc, nil
}

var _serviceV2 *ServiceV2
var serviceOnce sync.Once
var serviceErr error

func GetTaskStatsServiceV2() (*ServiceV2, error) {
	serviceOnce.Do(func() { _serviceV2, serviceErr = NewTaskStatsServiceV2() })
	return _serviceV2, serviceErr
}

func writableTask(id primitive.ObjectID) error {
	t, e := service.NewModelServiceV2[models2.TaskV2]().GetById(id)
	if e != nil {
		return e
	}
	if !t.ExecutionClaimed && (t.Status == "finished" || t.Status == "cancelled" || t.Status == "error" || t.Status == "abnormal") {
		return errors.New("task is no longer accepting results")
	}
	return nil
}

// A bounded live snapshot protects queued/running and still-claimed tasks from
// retention/quota eviction. Any query failure makes cleanup conservative.
func activeLogTaskIDs() (map[string]bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := bson.M{"$or": []bson.M{{"status": bson.M{"$in": []string{"pending", "running"}}}, {"execution_claimed": true}}}
	cur, err := service.NewModelServiceV2[models2.TaskV2]().GetCol().GetCollection().Find(ctx, query, options.Find().SetProjection(bson.M{"_id": 1}).SetLimit(100001))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := map[string]bool{}
	for cur.Next(ctx) {
		var row struct {
			ID primitive.ObjectID `bson:"_id"`
		}
		if err = cur.Decode(&row); err != nil {
			return nil, err
		}
		out[row.ID.Hex()] = true
		if len(out) > 100000 {
			return nil, errors.New("active task snapshot exceeds safety bound")
		}
	}
	return out, cur.Err()
}
