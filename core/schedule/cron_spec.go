package schedule

import (
	"errors"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

var ErrInvalidCron = errors.New("Cron 表达式无效，请检查执行时间设置")

// Parse once with the same grammar used to register the running cron job.
// robfig v3 expects a space after a TZ prefix, even for malformed input.
func parseCron(spec string) (string, cron.Schedule, error) {
	if len(spec) > 256 {
		return "", nil, ErrInvalidCron
	}
	parts := strings.Fields(spec)
	if len(parts) == 0 {
		return "", nil, ErrInvalidCron
	}
	if strings.HasPrefix(parts[0], "TZ=") || strings.HasPrefix(parts[0], "CRON_TZ=") {
		if len(parts) < 2 || strings.HasSuffix(parts[0], "=") {
			return "", nil, ErrInvalidCron
		}
	}
	expression := strings.Join(parts, " ")
	parsed, err := cron.ParseStandard(expression)
	if err != nil {
		return "", nil, ErrInvalidCron
	}
	return expression, parsed, nil
}

type CronPreview struct {
	Valid bool       `json:"valid"`
	Zone  string     `json:"time_zone"`
	Next  *time.Time `json:"next_run_at,omitempty"`
}

func cronZone(parsed cron.Schedule, base *time.Location) *time.Location {
	if spec, ok := parsed.(*cron.SpecSchedule); ok && spec.Location != time.Local {
		return spec.Location
	}
	return base
}

func PreviewCron(spec string, now time.Time, base *time.Location) CronPreview {
	_, parsed, err := parseCron(spec)
	if err != nil {
		return CronPreview{Zone: base.String()}
	}
	zone := cronZone(parsed, base)
	preview := CronPreview{Valid: true, Zone: zone.String()}
	if next := parsed.Next(now.In(base)); !next.IsZero() {
		local := next.In(zone)
		preview.Next = &local
	}
	return preview
}

type NextRun struct {
	State string     `json:"state"`
	Zone  string     `json:"time_zone"`
	At    *time.Time `json:"at,omitempty"`
}
