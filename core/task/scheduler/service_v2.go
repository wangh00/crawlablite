package scheduler

import (
	"context"
	"crawlablite.local/core/constants"
	"crawlablite.local/core/errors"
	"crawlablite.local/core/grpc/server"
	"crawlablite.local/core/interfaces"
	"crawlablite.local/core/lifecycle"
	models2 "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	nodeconfig "crawlablite.local/core/node/config"
	"crawlablite.local/core/nodeenv"
	"crawlablite.local/core/projectsync"
	"crawlablite.local/core/pythonenv"
	"crawlablite.local/core/resultsink"
	"crawlablite.local/core/task/handler"
	"crawlablite.local/core/utils"
	grpc "crawlablite.local/grpc"
	"crawlablite.local/trace"
	errors2 "errors"
	"github.com/apex/log"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongo2 "go.mongodb.org/mongo-driver/mongo"
	"time"
)

type ServiceV2 struct {
	// dependencies
	nodeCfgSvc interfaces.NodeConfigService
	svr        *server.GrpcServerV2
	handlerSvc *handler.ServiceV2

	// settings
	interval time.Duration
}

func (svc *ServiceV2) Start() {
	go svc.initTaskStatus()
	go svc.cleanupTasks()
	utils.DefaultWait()
}

func (svc *ServiceV2) Enqueue(t *models2.TaskV2, by primitive.ObjectID) (t2 *models2.TaskV2, err error) {
	lifecycle.Gate.RLock()
	defer lifecycle.Gate.RUnlock()
	// Freeze destination for this run, including restarted tasks. Credentials stay only on Master.
	spider, err := service.NewModelServiceV2[models2.SpiderV2]().GetById(t.SpiderId)
	if err != nil {
		return nil, err
	}
	if err = nodeenv.CheckDispatch(context.Background(), spider.Id, t.NodeId); err != nil {
		return nil, err
	}
	if err = projectsync.CheckReady(viper.GetString("workspace"), spider.Id.Hex()); err != nil {
		return nil, err
	}
	t.ResultSink = resultsink.SpiderSnapshot(spider)
	t.PythonEnvironment = nil
	if !spider.PythonEnvironmentId.IsZero() {
		env, e := pythonenv.Ready(context.Background(), spider.PythonEnvironmentId)
		if e != nil {
			return nil, e
		}
		if t.NodeId != env.NodeId {
			return nil, errors2.New("Python环境与执行节点不一致")
		}
		n, e := service.NewModelServiceV2[models2.NodeV2]().GetById(env.NodeId)
		if e != nil {
			return nil, e
		}
		if n.PythonRuntime == nil || !n.Active || !n.Enabled || n.Status != constants.NodeStatusOnline {
			return nil, errors2.New("环境所属节点未在线或未支持Python环境")
		}
		if _, e = pythonenv.CommandArgs(t.Cmd, &models2.PythonEnvironmentSnapshot{Id: env.Id}); e != nil {
			return nil, e
		}
		t.PythonEnvironment = &models2.PythonEnvironmentSnapshot{Id: env.Id, NodeId: env.NodeId, Name: env.Name}
	}
	if !spider.DataSourceId.IsZero() {
		if err = resultsink.ValidateSnapshot(context.Background(), t.ResultSink); err != nil {
			return nil, err
		}
	}
	// set task status
	t.Status = constants.TaskStatusPending
	t.SetCreated(by)
	t.SetUpdated(by)

	// add task
	taskModelSvc := service.NewModelServiceV2[models2.TaskV2]()
	id, err := taskModelSvc.InsertOne(*t)
	if err != nil {
		return nil, err
	}

	// task queue item
	tq := models2.TaskQueueItemV2{
		Priority: t.Priority,
		NodeId:   t.NodeId,
	}
	if t.PythonEnvironment != nil {
		tq.PythonEnvironmentId = t.PythonEnvironment.Id
	}
	tq.SetId(id)
	tq.SetCreated(by)
	tq.SetUpdated(by)

	// task stat
	ts := models2.TaskStatV2{}
	ts.SetId(id)
	ts.SetCreated(by)
	ts.SetUpdated(by)

	// enqueue task
	_, err = service.NewModelServiceV2[models2.TaskQueueItemV2]().InsertOne(tq)
	if err != nil {
		return nil, trace.TraceError(err)
	}

	// add task stat
	_, err = service.NewModelServiceV2[models2.TaskStatV2]().InsertOne(ts)
	if err != nil {
		return nil, trace.TraceError(err)
	}

	// success
	return t, nil
}

func (svc *ServiceV2) Cancel(id primitive.ObjectID, by primitive.ObjectID) (err error) {
	// task
	t, err := service.NewModelServiceV2[models2.TaskV2]().GetById(id)
	if err != nil {
		return trace.TraceError(err)
	}

	// initial status
	initialStatus := t.Status

	// set task status as "cancelled"
	t.Status = constants.TaskStatusCancelled
	_ = svc.SaveTask(t, by)

	// set status of pending tasks as "cancelled" and remove from task item queue
	if initialStatus == constants.TaskStatusPending {
		// remove from task item queue
		if err := service.NewModelServiceV2[models2.TaskQueueItemV2]().DeleteById(t.Id); err != nil {
			return trace.TraceError(err)
		}
		return nil
	}

	// whether task is running on master node
	isMasterTask, err := svc.isMasterNode(t)
	if err != nil {
		// when error, force status being set as "cancelled"
		t.Status = constants.TaskStatusCancelled
		return svc.SaveTask(t, by)
	}

	// node
	n, err := service.NewModelServiceV2[models2.NodeV2]().GetById(t.NodeId)
	if err != nil {
		return trace.TraceError(err)
	}

	if isMasterTask {
		// cancel task on master
		if err := svc.handlerSvc.Cancel(id); err != nil {
			return trace.TraceError(err)
		}
		// cancel success
		return nil
	} else {
		// send to cancel task on worker nodes
		if err := svc.svr.SendStreamMessageWithData("node:"+n.Key, grpc.StreamMessageCode_CANCEL_TASK, t); err != nil {
			return trace.TraceError(err)
		}
		// cancel success
		return nil
	}
}

func (svc *ServiceV2) SetInterval(interval time.Duration) {
	svc.interval = interval
}

func (svc *ServiceV2) SaveTask(t *models2.TaskV2, by primitive.ObjectID) (err error) {
	if t.Id.IsZero() {
		t.SetCreated(by)
		t.SetUpdated(by)
		_, err = service.NewModelServiceV2[models2.TaskV2]().InsertOne(*t)
		return err
	} else {
		t.SetUpdated(by)
		return service.NewModelServiceV2[models2.TaskV2]().UpdateById(t.Id,
			bson.M{"$set": bson.M{"status": t.Status, "error": t.Error, "pid": t.Pid, "execution_claimed": t.ExecutionClaimed, "updated_ts": t.UpdatedAt, "updated_by": t.UpdatedBy}})
	}
}

// initTaskStatus initialize task status of existing tasks
func (svc *ServiceV2) initTaskStatus() {
	// set status of running tasks as TaskStatusAbnormal
	runningTasks, err := service.NewModelServiceV2[models2.TaskV2]().GetMany(bson.M{"$or": []bson.M{
		{"status": bson.M{"$in": []string{constants.TaskStatusPending, constants.TaskStatusRunning}}}, {"execution_claimed": true},
	}}, nil)
	if err != nil {
		if errors2.Is(err, mongo2.ErrNoDocuments) {
			return
		}
		trace.PrintError(err)
	}
	for _, t := range runningTasks {
		go func(t *models2.TaskV2) {
			if t.ExecutionClaimed {
				n, e := service.NewModelServiceV2[models2.NodeV2]().GetById(t.NodeId)
				if e != nil || !n.IsMaster {
					return
				}
			}
			t.ExecutionClaimed = false
			t.Status = constants.TaskStatusAbnormal
			if err := svc.SaveTask(t, primitive.NilObjectID); err != nil {
				trace.PrintError(err)
			}
		}(&t)
	}
	if err := service.NewModelServiceV2[models2.TaskQueueItemV2]().DeleteMany(nil); err != nil {
		return
	}
}

func (svc *ServiceV2) isMasterNode(t *models2.TaskV2) (ok bool, err error) {
	if t.NodeId.IsZero() {
		return false, trace.TraceError(errors.ErrorTaskNoNodeId)
	}
	n, err := service.NewModelServiceV2[models2.NodeV2]().GetById(t.NodeId)
	if err != nil {
		if errors2.Is(err, mongo2.ErrNoDocuments) {
			return false, trace.TraceError(errors.ErrorTaskNodeNotFound)
		}
		return false, trace.TraceError(err)
	}
	return n.IsMaster, nil
}

func (svc *ServiceV2) cleanupTasks() {
	for {
		// task stats over 30 days ago
		taskStats, err := service.NewModelServiceV2[models2.TaskStatV2]().GetMany(bson.M{
			"create_ts": bson.M{
				"$lt": time.Now().Add(-30 * 24 * time.Hour),
			},
		}, nil)
		if err != nil {
			time.Sleep(30 * time.Minute)
			continue
		}

		// task ids
		var ids []primitive.ObjectID
		for _, ts := range taskStats {
			ids = append(ids, ts.Id)
		}

		if len(ids) > 0 {
			// remove tasks
			if err := service.NewModelServiceV2[models2.TaskV2]().DeleteMany(bson.M{
				"_id": bson.M{"$in": ids},
			}); err != nil {
				trace.PrintError(err)
			}

			// remove task stats
			if err := service.NewModelServiceV2[models2.TaskStatV2]().DeleteMany(bson.M{
				"_id": bson.M{"$in": ids},
			}); err != nil {
				trace.PrintError(err)
			}
		}

		time.Sleep(30 * time.Minute)
	}
}

func NewTaskSchedulerServiceV2() (svc2 *ServiceV2, err error) {
	// service
	svc := &ServiceV2{
		interval: 5 * time.Second,
	}
	svc.nodeCfgSvc = nodeconfig.GetNodeConfigService()
	svc.svr, err = server.GetGrpcServerV2()
	if err != nil {
		log.Errorf("failed to get grpc server: %v", err)
		return nil, err
	}
	svc.handlerSvc, err = handler.GetTaskHandlerServiceV2()
	if err != nil {
		log.Errorf("failed to get task handler service: %v", err)
		return nil, err
	}

	return svc, nil
}

var svcV2 *ServiceV2

func GetTaskSchedulerServiceV2() (svr *ServiceV2, err error) {
	if svcV2 != nil {
		return svcV2, nil
	}
	svcV2, err = NewTaskSchedulerServiceV2()
	if err != nil {
		return nil, err
	}
	return svcV2, nil
}
