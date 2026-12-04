package schedule

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"crawlablite.local/core/interfaces"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/spider/admin"
	"crawlablite.local/db/mongo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	driver "go.mongodb.org/mongo-driver/mongo"
)

type memoryPlans struct {
	rows     map[primitive.ObjectID]models.ScheduleV2
	writeErr error
}

func (m *memoryPlans) GetByIdContext(_ context.Context, id primitive.ObjectID) (*models.ScheduleV2, error) {
	row, ok := m.rows[id]
	if !ok {
		return nil, driver.ErrNoDocuments
	}
	return &row, nil
}

func (m *memoryPlans) GetManyContext(_ context.Context, query bson.M, _ *mongo.FindOptions) ([]models.ScheduleV2, error) {
	var out []models.ScheduleV2
	for _, row := range m.rows {
		if query["enabled"] == row.Enabled {
			out = append(out, row)
		}
	}
	return out, nil
}

func (m *memoryPlans) InsertOneContext(_ context.Context, row models.ScheduleV2) (primitive.ObjectID, error) {
	if m.writeErr != nil {
		return primitive.NilObjectID, m.writeErr
	}
	m.rows[row.Id] = row
	return row.Id, nil
}

func (m *memoryPlans) ReplaceByIdContext(_ context.Context, id primitive.ObjectID, row models.ScheduleV2) error {
	if m.writeErr != nil {
		return m.writeErr
	}
	m.rows[id] = row
	return nil
}

func (m *memoryPlans) DeleteManyContext(_ context.Context, query bson.M) error {
	for _, id := range query["_id"].(bson.M)["$in"].([]primitive.ObjectID) {
		delete(m.rows, id)
	}
	return nil
}

type memoryTriggerLog struct {
	initial, finished []models.ScheduleTrigger
	failStart         bool
}

func (m *memoryTriggerLog) start(_ context.Context, row models.ScheduleTrigger) error {
	if m.failStart {
		m.failStart = false
		return errors.New("isolated write failure")
	}
	m.initial = append(m.initial, row)
	return nil
}

func (m *memoryTriggerLog) finish(_ context.Context, row models.ScheduleTrigger) error {
	m.finished = append(m.finished, row)
	return nil
}

func planFixture() models.ScheduleV2 {
	plan := models.ScheduleV2{Name: "fixture", Cron: "0 0 12 9 *", Enabled: true,
		SpiderId: primitive.NewObjectID(), EntryId: 73}
	plan.Id = primitive.NewObjectID()
	plan.SetCreated(primitive.NewObjectID())
	return plan
}

func TestScheduleCronPreviewUsesExecutionGrammarAndZone(t *testing.T) {
	base := time.FixedZone("fixture-zone", 8*3600)
	now := time.Date(2026, 12, 3, 0, 45, 0, 0, time.UTC)
	p := PreviewCron("  0\t 9   * * * ", now, base)
	if !p.Valid || p.Next == nil || p.Zone != "fixture-zone" || p.Next.Format(time.RFC3339) != "2026-12-03T09:00:00+08:00" {
		t.Fatalf("wrong preview: %+v", p)
	}
	p = PreviewCron("CRON_TZ=UTC 0 9 * * *", now, base)
	if !p.Valid || p.Next == nil || p.Zone != "UTC" || p.Next.Format(time.RFC3339) != "2026-12-03T09:00:00Z" {
		t.Fatalf("explicit Cron zone ignored: %+v", p)
	}
	for _, text := range []string{"", "CRON_TZ=UTC", "TZ= 0 9 * * *", "0 0 9 * * *", "62 * * * *", "CRON_TZ=not-a-zone 0 9 * * *"} {
		if p = PreviewCron(text, now, base); p.Valid || p.Next != nil {
			t.Fatalf("invalid %q accepted: %+v", text, p)
		}
	}
	if p = PreviewCron("0 9 31 2 *", now, base); !p.Valid || p.Next != nil {
		t.Fatalf("should not invent the next occurrence of an impossible date: %+v", p)
	}
}

func TestScheduleOneCallbackPerPlanAfterRestartEditAndDisable(t *testing.T) {
	first, second, paused := planFixture(), planFixture(), planFixture()
	paused.Enabled = false
	// Entry IDs are process-local and can collide in legacy persisted rows.
	store := &memoryPlans{rows: map[primitive.ObjectID]models.ScheduleV2{first.Id: first, second.Id: second, paused.Id: paused}}
	svc := newScheduleRuntime(store, &memoryTriggerLog{}, nil, nil, time.UTC)
	t.Cleanup(svc.Stop)
	if err := svc.reconcile(); err != nil {
		t.Fatal(err)
	}
	svc.Start()
	if next := svc.NextFor(first); next.State != "scheduled" || next.At == nil {
		t.Fatalf("enabled plan not restored: %+v", next)
	}
	if len(svc.cron.Entries()) != 2 || svc.NextFor(paused).State != "disabled" {
		t.Fatal("restart did not restore only enabled plans")
	}
	ctx := context.Background()
	old := svc.entries[first.Id]
	if err := svc.SetEnabled(ctx, first.Id, first.CreatedBy, true); err != nil || len(svc.cron.Entries()) != 2 || svc.entries[first.Id] != old {
		t.Fatal("repeated enable changed the registered entry", err)
	}
	invalid := first
	invalid.Cron = "CRON_TZ=UTC"
	if _, err := svc.Save(ctx, invalid, first.CreatedBy, false); !errors.Is(err, ErrInvalidCron) {
		t.Fatal("invalid schedule was not rejected", err)
	}
	first.Cron = "0 12 8 9 *"
	store.writeErr = errors.New("fixture persistence failure")
	if _, err := svc.Save(ctx, first, first.CreatedBy, false); err == nil || len(svc.cron.Entries()) != 2 || svc.entries[first.Id] != old {
		t.Fatal("failed save changed live configuration", err)
	}
	store.writeErr = nil
	if _, err := svc.Save(ctx, first, first.CreatedBy, false); err != nil || len(svc.cron.Entries()) != 2 || svc.cron.Entry(old.id).Valid() {
		t.Fatal("editing did not replace exactly one entry", err)
	}
	svc.fire(first.Id, old) // Already queued old callbacks must be ignored.
	if err := svc.SetEnabled(ctx, first.Id, first.CreatedBy, false); err != nil || svc.NextFor(store.rows[first.Id]).At != nil || len(svc.cron.Entries()) != 1 {
		t.Fatal("pausing left a trigger behind", err)
	}
	if err := svc.Delete(ctx, []primitive.ObjectID{second.Id}); err != nil || len(svc.cron.Entries()) != 0 {
		t.Fatal("deletion left a trigger behind", err)
	}
}

func TestScheduleTriggerNormalOfflineAndPartialUseTheSamePlan(t *testing.T) {
	plan := planFixture()
	log := &memoryTriggerLog{}
	linked := primitive.NewObjectID()
	var nodeErr error
	ids := []primitive.ObjectID{linked}
	load := func(_ context.Context, id primitive.ObjectID) (*models.SpiderV2, error) {
		if id != plan.SpiderId {
			t.Fatalf("wrong crawler: %v", id)
		}
		return &models.SpiderV2{Cmd: "python main.py", Param: "--date today", Priority: 6, Mode: "random"}, nil
	}
	enqueue := func(_ primitive.ObjectID, opts *interfaces.SpiderRunOptions) ([]primitive.ObjectID, error) {
		if opts.ScheduleId != plan.Id || opts.Cmd != "python main.py" || opts.Param != "--date today" || opts.Priority != 6 {
			t.Fatalf("scheduled launch parameters changed: %+v", opts)
		}
		return ids, nodeErr
	}
	svc := newScheduleRuntime(&memoryPlans{rows: map[primitive.ObjectID]models.ScheduleV2{plan.Id: plan}}, log, load, enqueue, time.UTC)
	t.Cleanup(svc.Stop)
	if err := svc.reconcile(); err != nil {
		t.Fatal(err)
	}
	job := svc.cron.Entry(svc.entries[plan.Id].id).Job
	job.Run()
	ids, nodeErr = nil, admin.ErrPythonNodeUnavailable
	job.Run()
	ids, nodeErr = []primitive.ObjectID{linked}, errors.New("fixture second node failed")
	job.Run()
	if len(log.initial) != 3 || len(log.finished) != 3 {
		t.Fatalf("missing trigger events: %+v", log)
	}
	for n, initial := range log.initial {
		if initial.State != "unconfirmed" || initial.ID != log.finished[n].ID || initial.ScheduleID != plan.Id ||
			initial.SpiderID != plan.SpiderId || initial.TriggeredAt.IsZero() {
			t.Fatal("initial record did not preserve the actual plan and trigger", initial)
		}
	}
	if row := log.finished[0]; row.State != "queued" || row.TaskCount != 1 || !reflect.DeepEqual(row.TaskIDs, []primitive.ObjectID{linked}) {
		t.Fatal("normal trigger must link its task", row)
	}
	if row := log.finished[1]; row.State != "not_queued" || row.Reason != "python_node_unavailable" || row.TaskCount != 0 || len(row.TaskIDs) != 0 {
		t.Fatal("offline Python node must record no task", row)
	}
	if row := log.finished[2]; row.State != "partial" || row.TaskCount != 1 || row.Reason != "dispatch_unconfirmed" {
		t.Fatal("partial enqueue must not be labelled as never queued", row)
	}
}

func TestScheduleLedgerFailureDoesNotSuppressDispatch(t *testing.T) {
	plan := planFixture()
	log := &memoryTriggerLog{failStart: true}
	svc := newScheduleRuntime(nil, log,
		func(context.Context, primitive.ObjectID) (*models.SpiderV2, error) { return &models.SpiderV2{}, nil },
		func(primitive.ObjectID, *interfaces.SpiderRunOptions) ([]primitive.ObjectID, error) {
			return []primitive.ObjectID{primitive.NewObjectID()}, nil
		}, time.UTC)
	t.Cleanup(svc.Stop)
	svc.recordTrigger(plan, time.Now())
	if len(log.initial) != 1 || log.initial[0].State != "queued" || log.initial[0].TaskCount != 1 {
		t.Fatal("ledger outage blocked or lost the successful dispatch", log)
	}
}

func TestScheduleBatchEditValidatesAllAndPreservesUnselectedSettings(t *testing.T) {
	a, b := planFixture(), planFixture()
	a.Cmd, b.Cmd = "python a.py", "python b.py"
	store := &memoryPlans{rows: map[primitive.ObjectID]models.ScheduleV2{a.Id: a, b.Id: b}}
	svc := newScheduleRuntime(store, &memoryTriggerLog{}, nil, nil, time.UTC)
	t.Cleanup(svc.Stop)
	if err := svc.reconcile(); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	newCron := "CRON_TZ=UTC"
	if n, err := svc.Patch(ctx, []primitive.ObjectID{a.Id, b.Id}, PlanChanges{Cron: &newCron}, a.CreatedBy); n != 0 || !errors.Is(err, ErrInvalidCron) {
		t.Fatal("invalid batch allowed a write", n, err)
	}
	if store.rows[a.Id].Cron != a.Cron || store.rows[b.Id].Cron != b.Cron {
		t.Fatal("invalid batch changed existing plans")
	}
	paused := false
	if n, err := svc.Patch(ctx, []primitive.ObjectID{a.Id, b.Id}, PlanChanges{Enabled: &paused}, a.CreatedBy); n != 2 || err != nil {
		t.Fatal("bulk pause failed", n, err)
	}
	if len(svc.cron.Entries()) != 0 || store.rows[a.Id].Cmd != a.Cmd || store.rows[b.Id].Cmd != b.Cmd ||
		store.rows[a.Id].CreatedBy != a.CreatedBy || store.rows[b.Id].CreatedBy != b.CreatedBy {
		t.Fatal("batch edit changed unselected settings or left a Cron entry")
	}
}
