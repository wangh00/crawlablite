package schedule

import (
	"context"
	"errors"
	"time"

	"crawlablite.local/core/interfaces"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/projectsync"
	"crawlablite.local/core/spider/admin"
	"crawlablite.local/db/mongo"
	"crawlablite.local/trace"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	driver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const RecentTriggerLimit = 20
const linkedTaskLimit = 12

type triggerStore interface {
	start(context.Context, models.ScheduleTrigger) error
	finish(context.Context, models.ScheduleTrigger) error
}

type mongoTriggers struct{}

func (mongoTriggers) start(ctx context.Context, event models.ScheduleTrigger) error {
	_, err := mongo.GetMongoCol(models.ScheduleTriggerCollection).GetCollection().InsertOne(ctx, event)
	return err
}

func (mongoTriggers) finish(ctx context.Context, event models.ScheduleTrigger) error {
	_, err := mongo.GetMongoCol(models.ScheduleTriggerCollection).GetCollection().UpdateOne(ctx,
		bson.M{"_id": event.ID}, bson.M{"$set": bson.M{
			"state": event.State, "reason": event.Reason, "task_ids": event.TaskIDs, "task_count": event.TaskCount,
		}})
	return err
}

func ListTriggers(ctx context.Context, scheduleID, spiderID primitive.ObjectID) ([]models.ScheduleTrigger, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cutoff := time.Now().UTC().Add(-time.Duration(models.ScheduleTriggerRetentionSeconds) * time.Second)
	rows := make([]models.ScheduleTrigger, 0)
	cursor, err := mongo.GetMongoCol(models.ScheduleTriggerCollection).GetCollection().Find(ctx,
		bson.M{"schedule_id": scheduleID, "spider_id": spiderID, "triggered_at": bson.M{"$gte": cutoff}},
		options.Find().SetLimit(RecentTriggerLimit).SetSort(bson.D{{Key: "triggered_at", Value: -1}, {Key: "_id", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	if err = cursor.All(ctx, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

type spiderLoader func(context.Context, primitive.ObjectID) (*models.SpiderV2, error)
type enqueueTasks func(primitive.ObjectID, *interfaces.SpiderRunOptions) ([]primitive.ObjectID, error)

func (svc *ServiceV2) recordTrigger(plan models.ScheduleV2, at time.Time) {
	event := models.ScheduleTrigger{
		ID: primitive.NewObjectID(), ScheduleID: plan.Id, SpiderID: plan.SpiderId,
		TriggeredAt: at.UTC(), State: "unconfirmed",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	startErr := svc.triggers.start(ctx, event)
	cancel()
	if startErr != nil {
		trace.PrintError(startErr)
	}

	ids, reason, dispatchErr := svc.dispatch(plan)
	event.TaskCount = len(ids)
	event.TaskIDs = ids[:min(len(ids), linkedTaskLimit)]
	event.Reason = reason
	switch {
	case dispatchErr == nil && len(ids) > 0:
		event.State = "queued"
	case len(ids) > 0:
		event.State = "partial"
	case reason != "dispatch_unconfirmed":
		event.State = "not_queued"
	}
	if dispatchErr != nil {
		trace.PrintError(dispatchErr)
	}
	ctx, cancel = context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// Losing the ledger must not suppress normal scheduling. If a write is
	// interrupted, the initial row remains explicitly unconfirmed.
	if startErr == nil {
		if err := svc.triggers.finish(ctx, event); err != nil {
			trace.PrintError(err)
		}
	} else if err := svc.triggers.start(ctx, event); err != nil {
		trace.PrintError(err)
	}
}

func (svc *ServiceV2) dispatch(s models.ScheduleV2) ([]primitive.ObjectID, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	spider, err := svc.loadSpider(ctx, s.SpiderId)
	if err != nil {
		if errors.Is(err, driver.ErrNoDocuments) {
			return nil, "spider_missing", err
		}
		return nil, "dispatch_unconfirmed", err
	}
	opts := &interfaces.SpiderRunOptions{
		Mode: s.Mode, NodeIds: s.NodeIds, Cmd: s.Cmd, Param: s.Param,
		Priority: s.Priority, ScheduleId: s.Id, UserId: s.GetCreatedBy(),
	}
	if opts.Mode == "" {
		opts.Mode = spider.Mode
	}
	if len(opts.NodeIds) == 0 {
		opts.NodeIds = spider.NodeIds
	}
	if opts.Cmd == "" {
		opts.Cmd = spider.Cmd
	}
	if opts.Param == "" {
		opts.Param = spider.Param
	}
	if opts.Priority == 0 {
		opts.Priority = 5
		if spider.Priority > 0 {
			opts.Priority = spider.Priority
		}
	}
	ids, err := svc.enqueue(s.SpiderId, opts)
	switch {
	case err == nil && len(ids) > 0:
		return ids, "", nil
	case errors.Is(err, admin.ErrPythonNodeUnavailable):
		return ids, "python_node_unavailable", err
	case errors.Is(err, admin.ErrNoOnlineNode):
		return ids, "no_online_node", err
	case errors.Is(err, admin.ErrSelectedNodeOffline):
		return ids, "selected_node_unavailable", err
	case errors.Is(err, admin.ErrPythonNodeMismatch):
		return ids, "python_node_mismatch", err
	case errors.Is(err, projectsync.ErrRecovery):
		return ids, "source_recovery_required", err
	default:
		return ids, "dispatch_unconfirmed", err
	}
}
