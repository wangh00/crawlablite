package schedule

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"crawlablite.local/core/constants"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/spider/admin"
	"crawlablite.local/core/utils"
	"crawlablite.local/db/mongo"
	"crawlablite.local/trace"
	"github.com/robfig/cron/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ErrInvalidSchedule = errors.New("请填写计划名称和爬虫，并检查节点模式及优先级")

type scheduleStore interface {
	GetByIdContext(context.Context, primitive.ObjectID) (*models.ScheduleV2, error)
	GetManyContext(context.Context, bson.M, *mongo.FindOptions) ([]models.ScheduleV2, error)
	InsertOneContext(context.Context, models.ScheduleV2) (primitive.ObjectID, error)
	ReplaceByIdContext(context.Context, primitive.ObjectID, models.ScheduleV2) error
	DeleteManyContext(context.Context, bson.M) error
}

type registration struct {
	expression string
	id         cron.EntryID
}

type ServiceV2 struct {
	store      scheduleStore
	triggers   triggerStore
	loadSpider spiderLoader
	enqueue    enqueueTasks
	cron       *cron.Cron

	mu      sync.Mutex
	entries map[primitive.ObjectID]*registration // persisted entry_id belongs to an earlier process after restart
	running bool
	stopped bool
	done    chan struct{}
}

func newScheduleRuntime(store scheduleStore, events triggerStore, load spiderLoader, enqueue enqueueTasks, loc *time.Location) *ServiceV2 {
	logger := NewLogger()
	return &ServiceV2{
		store: store, triggers: events, loadSpider: load, enqueue: enqueue,
		cron:    cron.New(cron.WithLogger(logger), cron.WithLocation(loc), cron.WithChain(cron.Recover(logger))),
		entries: make(map[primitive.ObjectID]*registration), done: make(chan struct{}),
	}
}

func (svc *ServiceV2) Start() {
	svc.mu.Lock()
	if svc.running || svc.stopped {
		svc.mu.Unlock()
		return
	}
	svc.cron.Start()
	svc.running = true
	svc.mu.Unlock()
	go svc.update()
}

func (svc *ServiceV2) Wait() {
	utils.DefaultWait()
	svc.Stop()
}

func (svc *ServiceV2) Stop() {
	svc.mu.Lock()
	defer svc.mu.Unlock()
	if !svc.stopped {
		svc.stopped = true
		svc.running = false
		close(svc.done)
		svc.cron.Stop()
	}
}

func (svc *ServiceV2) update() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-svc.done:
			return
		case <-ticker.C:
			if err := svc.reconcile(); err != nil {
				trace.PrintError(err)
			}
		}
	}
}

func (svc *ServiceV2) reconcile() error {
	svc.mu.Lock()
	defer svc.mu.Unlock()
	if svc.stopped {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	plans, err := svc.store.GetManyContext(ctx, bson.M{"enabled": true}, nil)
	if err != nil {
		return err
	}
	seen := make(map[primitive.ObjectID]bool, len(plans))
	for _, plan := range plans {
		spec, parsed, err := parseCron(plan.Cron)
		if err != nil {
			continue // invalid legacy row is visible as invalid, never scheduled
		}
		seen[plan.Id] = true
		old := svc.entries[plan.Id]
		if old != nil && old.expression == spec {
			continue
		}
		svc.setRegistrationLocked(plan.Id, svc.addLocked(plan.Id, spec, parsed))
	}
	for id := range svc.entries {
		if !seen[id] {
			svc.setRegistrationLocked(id, nil)
		}
	}
	return nil
}

func (svc *ServiceV2) addLocked(id primitive.ObjectID, spec string, parsed cron.Schedule) *registration {
	reg := &registration{expression: spec}
	reg.id = svc.cron.Schedule(parsed, cron.FuncJob(func() { svc.fire(id, reg) }))
	return reg
}

func (svc *ServiceV2) setRegistrationLocked(id primitive.ObjectID, reg *registration) {
	if old := svc.entries[id]; old != nil && old != reg {
		svc.cron.Remove(old.id)
	}
	if reg == nil {
		delete(svc.entries, id)
	} else {
		svc.entries[id] = reg
	}
}

func (svc *ServiceV2) fire(id primitive.ObjectID, reg *registration) {
	at := time.Now()
	svc.mu.Lock()
	if svc.stopped || svc.entries[id] != reg {
		svc.mu.Unlock()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	plan, err := svc.store.GetByIdContext(ctx, id)
	cancel()
	svc.mu.Unlock()
	if err != nil {
		trace.PrintError(err)
		return
	}
	spec, _, err := parseCron(plan.Cron)
	if !plan.Enabled || err != nil || spec != reg.expression {
		return // deleted, paused or replaced by a different cron entry
	}
	// Never hold the registry lock while enqueueing: the queue owns its own
	// lifecycle guard and a concurrent deletion can wait on the registry.
	svc.recordTrigger(*plan, at)
}

func validatePlan(plan models.ScheduleV2) error {
	switch plan.Mode {
	case "", constants.RunTypeRandom, constants.RunTypeAllNodes, constants.RunTypeSelectedNodes:
	default:
		return ErrInvalidSchedule
	}
	if plan.Name == "" || len([]rune(plan.Name)) > 160 || plan.SpiderId.IsZero() || plan.Priority < 0 || plan.Priority > 10 {
		return ErrInvalidSchedule
	}
	return nil
}

func (svc *ServiceV2) Save(ctx context.Context, plan models.ScheduleV2, actor primitive.ObjectID, create bool) (models.ScheduleV2, error) {
	plan.Name = strings.TrimSpace(plan.Name)
	if err := validatePlan(plan); err != nil {
		return plan, err
	}
	spec, parsed, err := parseCron(plan.Cron)
	if err != nil {
		return plan, err
	}
	plan.Cron = spec
	svc.mu.Lock()
	defer svc.mu.Unlock()
	if create {
		plan.Id = primitive.NewObjectID()
		plan.SetCreated(actor)
	} else {
		old, err := svc.store.GetByIdContext(ctx, plan.Id)
		if err != nil {
			return plan, err
		}
		plan.CreatedAt, plan.CreatedBy = old.CreatedAt, old.CreatedBy
	}
	return svc.saveLocked(ctx, plan, actor, create, spec, parsed)
}

func (svc *ServiceV2) SetEnabled(ctx context.Context, id, actor primitive.ObjectID, enabled bool) error {
	svc.mu.Lock()
	defer svc.mu.Unlock()
	plan, err := svc.store.GetByIdContext(ctx, id)
	if err != nil {
		return err
	}
	plan.Enabled = enabled
	var spec string
	var parsed cron.Schedule
	if enabled {
		spec, parsed, err = parseCron(plan.Cron)
		if err != nil {
			return err
		}
		plan.Cron = spec
	}
	_, err = svc.saveLocked(ctx, *plan, actor, false, spec, parsed)
	return err
}

func (svc *ServiceV2) saveLocked(ctx context.Context, plan models.ScheduleV2, actor primitive.ObjectID, create bool, spec string, parsed cron.Schedule) (models.ScheduleV2, error) {
	var reg *registration
	old := svc.entries[plan.Id]
	plan.EntryId = -1
	if plan.Enabled {
		reg = old
		if reg == nil || reg.expression != spec {
			reg = svc.addLocked(plan.Id, spec, parsed)
		}
		plan.EntryId = reg.id
	}
	plan.SetUpdated(actor)
	var err error
	if create {
		_, err = svc.store.InsertOneContext(ctx, plan)
	} else {
		err = svc.store.ReplaceByIdContext(ctx, plan.Id, plan)
	}
	if err != nil {
		if reg != nil && reg != old {
			svc.cron.Remove(reg.id)
		}
		return plan, err
	}
	svc.setRegistrationLocked(plan.Id, reg)
	return plan, nil
}

func (svc *ServiceV2) Delete(ctx context.Context, ids []primitive.ObjectID) error {
	svc.mu.Lock()
	defer svc.mu.Unlock()
	for _, id := range ids {
		if _, err := svc.store.GetByIdContext(ctx, id); err != nil {
			return err
		}
	}
	if err := svc.store.DeleteManyContext(ctx, bson.M{"_id": bson.M{"$in": ids}}); err != nil {
		return err
	}
	for _, id := range ids {
		svc.setRegistrationLocked(id, nil)
	}
	return nil
}

func (svc *ServiceV2) NextFor(plan models.ScheduleV2) NextRun {
	base := svc.cron.Location()
	view := NextRun{State: "disabled", Zone: base.String()}
	if !plan.Enabled {
		return view
	}
	spec, parsed, err := parseCron(plan.Cron)
	if err != nil {
		view.State = "invalid"
		return view
	}
	zone := cronZone(parsed, base)
	view.Zone = zone.String()
	svc.mu.Lock()
	defer svc.mu.Unlock()
	reg := svc.entries[plan.Id]
	if !svc.running || reg == nil || spec != reg.expression {
		view.State = "waiting"
		return view
	}
	entry := svc.cron.Entry(reg.id)
	if !entry.Valid() {
		view.State = "waiting"
		return view
	}
	if entry.Next.IsZero() {
		view.State = "no_match"
		return view
	}
	local := entry.Next.In(zone)
	view.State, view.At = "scheduled", &local
	return view
}

func NewScheduleServiceV2() (*ServiceV2, error) {
	adminSvc, err := admin.GetSpiderAdminServiceV2()
	if err != nil {
		return nil, err
	}
	svc := newScheduleRuntime(service.NewModelServiceV2[models.ScheduleV2](), mongoTriggers{},
		service.NewModelServiceV2[models.SpiderV2]().GetByIdContext, adminSvc.Schedule, time.Local)
	if err := svc.reconcile(); err != nil {
		return nil, err
	}
	return svc, nil
}

var (
	svcV2    *ServiceV2
	svcOnce  sync.Once
	svcError error
)

func GetScheduleServiceV2() (*ServiceV2, error) {
	svcOnce.Do(func() { svcV2, svcError = NewScheduleServiceV2() })
	return svcV2, svcError
}

// Crawler deletion already removed these plans under the lifecycle lock.
func RemoveDeletedPlans(ids []primitive.ObjectID) {
	if len(ids) == 0 {
		return
	}
	svc, err := GetScheduleServiceV2()
	if err != nil {
		trace.PrintError(err)
		return
	}
	svc.mu.Lock()
	defer svc.mu.Unlock()
	for _, id := range ids {
		svc.setRegistrationLocked(id, nil)
	}
}
