package schedule

import (
	"context"
	"strings"

	models "crawlablite.local/core/models/models/v2"
	"github.com/robfig/cron/v3"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type PlanChanges struct {
	Name        *string               `json:"name"`
	Description *string               `json:"description"`
	SpiderID    *primitive.ObjectID   `json:"spider_id"`
	Cron        *string               `json:"cron"`
	Cmd         *string               `json:"cmd"`
	Param       *string               `json:"param"`
	Mode        *string               `json:"mode"`
	NodeIDs     *[]primitive.ObjectID `json:"node_ids"`
	Priority    *int                  `json:"priority"`
	Enabled     *bool                 `json:"enabled"`
}

func setIfProvided[T any](dst, src *T) {
	if src != nil {
		*dst = *src
	}
}

func (p PlanChanges) apply(s *models.ScheduleV2) {
	setIfProvided(&s.Name, p.Name)
	setIfProvided(&s.Description, p.Description)
	setIfProvided(&s.SpiderId, p.SpiderID)
	setIfProvided(&s.Cron, p.Cron)
	setIfProvided(&s.Cmd, p.Cmd)
	setIfProvided(&s.Param, p.Param)
	setIfProvided(&s.Mode, p.Mode)
	setIfProvided(&s.NodeIds, p.NodeIDs)
	setIfProvided(&s.Priority, p.Priority)
	setIfProvided(&s.Enabled, p.Enabled)
	s.Name = strings.TrimSpace(s.Name)
}

func (svc *ServiceV2) Patch(ctx context.Context, ids []primitive.ObjectID, patch PlanChanges, actor primitive.ObjectID) (int, error) {
	if len(ids) == 0 || len(ids) > 100 || patch == (PlanChanges{}) {
		return 0, ErrInvalidSchedule
	}
	svc.mu.Lock()
	defer svc.mu.Unlock()
	type item struct {
		plan       models.ScheduleV2
		expression string
		parsed     cron.Schedule
	}
	pending := make([]item, 0, len(ids))
	seen := make(map[primitive.ObjectID]bool, len(ids))
	for _, id := range ids {
		if id.IsZero() || seen[id] {
			return 0, ErrInvalidSchedule
		}
		seen[id] = true
		plan, err := svc.store.GetByIdContext(ctx, id)
		if err != nil {
			return 0, err
		}
		patch.apply(plan)
		if err := validatePlan(*plan); err != nil {
			return 0, err
		}
		spec, parsed, err := parseCron(plan.Cron)
		if err != nil {
			return 0, err
		}
		plan.Cron = spec
		pending = append(pending, item{*plan, spec, parsed})
	}
	// All input is validated before the first write. A storage interruption
	// can still leave a prefix saved; report exactly that, not success.
	for n, entry := range pending {
		if _, err := svc.saveLocked(ctx, entry.plan, actor, false, entry.expression, entry.parsed); err != nil {
			return n, err
		}
	}
	return len(pending), nil
}
