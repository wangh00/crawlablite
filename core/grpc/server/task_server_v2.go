package server

import (
	"context"
	"crawlablite.local/core/constants"
	"crawlablite.local/core/entity"
	"crawlablite.local/core/interfaces"
	"crawlablite.local/core/lifecycle"
	models2 "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	nodeconfig "crawlablite.local/core/node/config"
	"crawlablite.local/core/notification"
	"crawlablite.local/core/resultsink"
	"crawlablite.local/core/task/stats"
	"crawlablite.local/core/utils"
	"crawlablite.local/db/mongo"
	grpc "crawlablite.local/grpc"
	"crawlablite.local/trace"
	"encoding/json"
	"errors"
	"github.com/apex/log"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongo2 "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"io"
)

type TaskServerV2 struct {
	grpc.UnimplementedTaskServiceServer

	// dependencies
	cfgSvc   interfaces.NodeConfigService
	statsSvc *stats.ServiceV2

	// internals
	server interfaces.GrpcServer
}

// Subscribe acknowledges a completed stream only after every message was processed.
// SDK calls send a single data batch and half-close; runner log streams stay open.
func (svr TaskServerV2) Subscribe(stream grpc.TaskService_SubscribeServer) error {
	return receiveTaskStreamWithMySQL(stream, svr.handleInsertMySQLData, func(msg *grpc.StreamMessage) (int64, error) {
		switch msg.Code {
		case grpc.StreamMessageCode_INSERT_DATA:
			return svr.handleInsertData(msg)
		case grpc.StreamMessageCode_INSERT_LOGS:
			return 0, svr.handleInsertLogs(msg)
		default:
			return 0, status.Error(codes.InvalidArgument, "invalid stream message code")
		}
	})
}

func receiveTaskStream(stream grpc.TaskService_SubscribeServer, handle func(*grpc.StreamMessage) (int64, error)) error {
	var saved int64
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&grpc.Response{Code: grpc.ResponseCode_OK, Message: "saved", Total: saved})
		}
		if err != nil {
			return err
		}
		if msg == nil {
			return status.Error(codes.InvalidArgument, "empty task stream message")
		}
		count, err := handle(msg)
		if err != nil {
			log.Errorf("task stream error[%d]: %v", msg.Code, err)
			return err // Never turn a failed write into a successful RPC.
		}
		saved += count
	}
}

// Fetch tasks to be executed by a task handler
func (svr TaskServerV2) Fetch(ctx context.Context, request *grpc.Request) (response *grpc.Response, err error) {
	nodeKey := request.GetNodeKey()
	if nodeKey == "" {
		return nil, errors.New("invalid node key")
	}
	n, err := service.NewModelServiceV2[models2.NodeV2]().GetOne(bson.M{"key": nodeKey}, nil)
	if err != nil {
		return nil, trace.TraceError(err)
	}
	var tid primitive.ObjectID
	opts := &mongo.FindOptions{
		Sort: bson.D{
			{"p", 1},
			{"_id", 1},
		},
		Limit: 1,
	}
	queueQuery := func(node any) bson.M {
		query := bson.M{"nid": node}
		if n.PythonRuntime == nil {
			query["python_environment_id"] = bson.M{"$exists": false}
		}
		return query
	}
	tid, err = svr.getTaskQueueItemIdAndDequeue(ctx, queueQuery(n.Id), opts, n.Id)
	if err != nil {
		return nil, err
	}
	if tid.IsZero() {
		tid, err = svr.getTaskQueueItemIdAndDequeue(ctx, queueQuery(nil), opts, n.Id)
		if err != nil {
			return nil, err
		}
	}

	return HandleSuccessWithData(tid)
}

func (svr TaskServerV2) SendNotification(_ context.Context, request *grpc.TaskServiceSendNotificationRequest) (response *grpc.Response, err error) {
	if !utils.IsPro() {
		return nil, nil
	}

	// task id
	taskId, err := primitive.ObjectIDFromHex(request.TaskId)
	if err != nil {
		log.Errorf("invalid task id: %s", request.TaskId)
		return nil, trace.TraceError(err)
	}

	// arguments
	var args []any

	// task
	task, err := service.NewModelServiceV2[models2.TaskV2]().GetById(taskId)
	if err != nil {
		log.Errorf("task not found: %s", request.TaskId)
		return nil, trace.TraceError(err)
	}
	args = append(args, task)

	// task stat
	taskStat, err := service.NewModelServiceV2[models2.TaskStatV2]().GetById(task.Id)
	if err != nil {
		log.Errorf("task stat not found for task: %s", request.TaskId)
		return nil, trace.TraceError(err)
	}
	args = append(args, taskStat)

	// spider
	spider, err := service.NewModelServiceV2[models2.SpiderV2]().GetById(task.SpiderId)
	if err != nil {
		log.Errorf("spider not found for task: %s", request.TaskId)
		return nil, trace.TraceError(err)
	}
	args = append(args, spider)

	// node
	node, err := service.NewModelServiceV2[models2.NodeV2]().GetById(task.NodeId)
	if err != nil {
		return nil, trace.TraceError(err)
	}
	args = append(args, node)

	// schedule
	var schedule *models2.ScheduleV2
	if !task.ScheduleId.IsZero() {
		schedule, err = service.NewModelServiceV2[models2.ScheduleV2]().GetById(task.ScheduleId)
		if err != nil {
			log.Errorf("schedule not found for task: %s", request.TaskId)
			return nil, trace.TraceError(err)
		}
		args = append(args, schedule)
	}

	// settings
	settings, err := service.NewModelServiceV2[models2.NotificationSettingV2]().GetMany(bson.M{
		"enabled": true,
		"trigger": bson.M{
			"$regex": constants.NotificationTriggerPatternTask,
		},
	}, nil)
	if err != nil {
		return nil, trace.TraceError(err)
	}

	// notification service
	svc := notification.GetNotificationServiceV2()

	for _, s := range settings {
		// compatible with old settings
		trigger := s.Trigger
		if trigger == "" {
			trigger = s.TaskTrigger
		}

		// send notification
		switch trigger {
		case constants.NotificationTriggerTaskFinish:
			if task.Status != constants.TaskStatusPending && task.Status != constants.TaskStatusRunning {
				go svc.Send(&s, args...)
			}
		case constants.NotificationTriggerTaskError:
			if task.Status == constants.TaskStatusError || task.Status == constants.TaskStatusAbnormal {
				go svc.Send(&s, args...)
			}
		case constants.NotificationTriggerTaskEmptyResults:
			if task.Status != constants.TaskStatusPending && task.Status != constants.TaskStatusRunning {
				if taskStat.ResultCount == 0 {
					go svc.Send(&s, args...)
				}
			}
		}
	}

	return nil, nil
}

func (svr TaskServerV2) handleInsertData(msg *grpc.StreamMessage) (int64, error) {
	data, err := svr.deserialize(msg)
	if err != nil {
		return 0, status.Error(codes.InvalidArgument, err.Error())
	}
	if len(data.MySQLOptions) > 0 {
		return 0, status.Error(codes.InvalidArgument, "mysql_options requires the MySQL-only protocol")
	}
	records, err := prepareResultRecords(data.TaskId, data.Records)
	if err != nil {
		return 0, status.Error(codes.InvalidArgument, err.Error())
	}
	if len(records) == 0 {
		return 0, status.Error(codes.InvalidArgument, "empty result batch")
	}
	if err := svr.statsSvc.InsertData(data.TaskId, records...); err != nil {
		return 0, status.Error(codes.FailedPrecondition, err.Error())
	}
	return int64(len(records)), nil
}

func (svr TaskServerV2) handleInsertMySQLData(msg *grpc.StreamMessage) (resultsink.MySQLSaveResult, error) {
	data, err := svr.deserialize(msg)
	if err != nil {
		return resultsink.MySQLSaveResult{}, status.Error(codes.InvalidArgument, err.Error())
	}
	opts, err := resultsink.DecodeMySQLOptions(data.MySQLOptions)
	if err != nil {
		return resultsink.MySQLSaveResult{}, status.Error(codes.InvalidArgument, err.Error())
	}
	records, err := prepareResultRecords(data.TaskId, data.Records)
	if err != nil {
		return resultsink.MySQLSaveResult{}, status.Error(codes.InvalidArgument, err.Error())
	}
	outcome, err := svr.statsSvc.InsertMySQLData(data.TaskId, records, opts)
	if err != nil {
		return resultsink.MySQLSaveResult{}, status.Error(codes.FailedPrecondition, err.Error())
	}
	return outcome, nil
}

type prefixedTaskStream struct {
	grpc.TaskService_SubscribeServer
	first *grpc.StreamMessage
}

func (s *prefixedTaskStream) Recv() (*grpc.StreamMessage, error) {
	if s.first != nil {
		msg := s.first
		s.first = nil
		return msg, nil
	}
	return s.TaskService_SubscribeServer.Recv()
}

// A dedicated message code prevents an old Master from silently ignoring MySQL options.
// MySQL SDK calls must contain exactly one batch; malformed multi-message calls fail BEFORE writing.
func receiveTaskStreamWithMySQL(stream grpc.TaskService_SubscribeServer, mysqlHandle func(*grpc.StreamMessage) (resultsink.MySQLSaveResult, error), legacyHandle func(*grpc.StreamMessage) (int64, error)) error {
	first, err := stream.Recv()
	if err == io.EOF {
		return stream.SendAndClose(&grpc.Response{Code: grpc.ResponseCode_OK, Message: "saved"})
	}
	if err != nil {
		return err
	}
	if first == nil {
		return status.Error(codes.InvalidArgument, "empty task stream message")
	}
	if first.Code != grpc.StreamMessageCode_INSERT_DATA_MYSQL {
		return receiveTaskStream(&prefixedTaskStream{stream, first}, legacyHandle)
	}
	if _, err = stream.Recv(); err != io.EOF {
		if err != nil {
			return err
		}
		return status.Error(codes.InvalidArgument, "MySQL stream must contain exactly one batch")
	}
	outcome, err := mysqlHandle(first)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(outcome)
	if err != nil {
		return err
	}
	return stream.SendAndClose(&grpc.Response{Code: grpc.ResponseCode_OK, Message: "saved_mysql", Total: int64(outcome.Inserted), Data: raw})
}

// Bind each record to the envelope's task, regardless of caller-supplied _tid.
func prepareResultRecords(taskID primitive.ObjectID, input []entity.Result) ([]map[string]interface{}, error) {
	records := make([]map[string]interface{}, 0, len(input))
	for _, item := range input {
		if item == nil {
			return nil, errors.New("result item cannot be null")
		}
		if _, ok := item["_id"]; ok {
			return nil, errors.New("_id is reserved for Master-generated result identifiers")
		}
		record := make(map[string]interface{}, len(item)+1)
		for key, value := range item {
			record[key] = value
		}
		record[constants.TaskKey] = taskID
		records = append(records, record)
	}
	return records, nil
}

func (svr TaskServerV2) handleInsertLogs(msg *grpc.StreamMessage) (err error) {
	data, err := svr.deserialize(msg)
	if err != nil {
		return err
	}
	return svr.statsSvc.InsertLogs(data.TaskId, data.Logs...)
}

func (svr TaskServerV2) getTaskQueueItemIdAndDequeue(ctx context.Context, query bson.M, opts *mongo.FindOptions, nid primitive.ObjectID) (tid primitive.ObjectID, err error) {
	var tq models2.TaskQueueItemV2
	collection := mongo.GetMongoCol(service.GetCollectionNameByInstance(models2.TaskQueueItemV2{})).GetCollection()
	claimOptions := options.FindOneAndDelete()
	if opts != nil && opts.Sort != nil {
		claimOptions.SetSort(opts.Sort)
	}
	if err := collection.FindOneAndDelete(ctx, query, claimOptions).Decode(&tq); err != nil {
		if errors.Is(err, mongo2.ErrNoDocuments) {
			return tid, nil
		}
		return tid, trace.TraceError(err)
	}
	t, err := service.NewModelServiceV2[models2.TaskV2]().GetById(tq.Id)
	if err != nil {
		return tid, trace.TraceError(err)
	}
	lifecycle.Gate.RLock()
	defer lifecycle.Gate.RUnlock()
	t, err = service.NewModelServiceV2[models2.TaskV2]().GetById(tq.Id)
	if err != nil {
		return tid, nil
	}
	if t.Status != constants.TaskStatusPending {
		return tid, nil
	}
	claimed, e := service.NewModelServiceV2[models2.TaskV2]().GetCol().GetCollection().UpdateOne(ctx, bson.M{"_id": t.Id, "status": constants.TaskStatusPending}, bson.M{
		"$set":   bson.M{"node_id": nid, "status": constants.TaskStatusRunning, "execution_claimed": true},
		"$unset": bson.M{"task_progress_session": "", "task_progress": ""},
	})
	if e != nil {
		_, restoreErr := service.NewModelServiceV2[models2.TaskQueueItemV2]().InsertOne(tq)
		return tid, trace.TraceError(errors.Join(e, restoreErr))
	}
	if claimed.MatchedCount == 0 {
		return tid, nil
	}

	return tq.Id, nil
}

func (svr TaskServerV2) deserialize(msg *grpc.StreamMessage) (data entity.StreamMessageTaskData, err error) {
	if err := json.Unmarshal(msg.Data, &data); err != nil {
		return data, trace.TraceError(err)
	}
	if data.TaskId.IsZero() {
		return data, errors.New("invalid task id")
	}
	return data, nil
}

func NewTaskServerV2() (res *TaskServerV2, err error) {
	// task server
	svr := &TaskServerV2{}

	svr.cfgSvc = nodeconfig.GetNodeConfigService()

	svr.statsSvc, err = stats.GetTaskStatsServiceV2()
	if err != nil {
		return nil, err
	}

	return svr, nil
}
