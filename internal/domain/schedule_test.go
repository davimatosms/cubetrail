package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNextRun(t *testing.T) {
	for name, test := range map[string]struct{ cron, zone, now, want string }{
		"weekday morning":          {"0 9 * * 1-5", "America/Sao_Paulo", "2026-12-25T13:00:00Z", "2026-12-28T12:00:00Z"},
		"strictly after now":       {"0 9 * * *", "UTC", "2026-01-01T09:00:00Z", "2026-01-02T09:00:00Z"},
		"before the clocks change": {"0 9 * * *", "America/New_York", "2026-03-06T20:00:00Z", "2026-03-07T14:00:00Z"},
		"after the clocks change":  {"0 9 * * *", "America/New_York", "2026-03-07T20:00:00Z", "2026-03-08T13:00:00Z"},
		"skipped time":             {"30 2 * * *", "America/New_York", "2026-03-07T20:00:00Z", "2026-03-08T07:00:00Z"},
		"the day after the skip":   {"30 2 * * *", "America/New_York", "2026-03-08T07:00:00Z", "2026-03-09T06:30:00Z"},
		"skipped midnight":         {"0 0 * * *", "America/Santiago", "2026-09-05T12:00:00Z", "2026-09-06T04:00:00Z"},
		"repeated time, first":     {"30 1 * * *", "America/New_York", "2026-10-31T20:00:00Z", "2026-11-01T05:30:00Z"},
		"repeated time, only once": {"30 1 * * *", "America/New_York", "2026-11-01T05:30:00Z", "2026-11-02T06:30:00Z"},
		"inside the repeated hour": {"*/10 * * * *", "America/New_York", "2026-11-01T06:10:00Z", "2026-11-01T07:00:00Z"},
		"half-hour jump":           {"15 2 * * *", "Australia/Lord_Howe", "2026-10-03T00:00:00Z", "2026-10-03T15:30:00Z"},
		"next leap year":           {"0 0 29 2 *", "UTC", "2026-01-01T00:00:00Z", "2028-02-29T00:00:00Z"},
	} {
		t.Run(name, func(t *testing.T) {
			now, _ := time.Parse(time.RFC3339, test.now)
			task := ScheduledTask{Cron: test.cron, Timezone: test.zone}
			got, err := task.Next(now)
			if err != nil || got.Format(time.RFC3339) != test.want {
				t.Fatalf("got %s, %v, want %s", got.Format(time.RFC3339), err, test.want)
			}
		})
	}
}

func TestPlanRefusals(t *testing.T) {
	valid := ScheduledTask{Title: "Resumo", Prompt: "Resuma", Cron: "0 9 * * *", Timezone: "America/Sao_Paulo"}
	for field, change := range map[string]func(*ScheduledTask){
		"title":         func(task *ScheduledTask) { task.Title = " " },
		"prompt":        func(task *ScheduledTask) { task.Prompt = " " },
		"cron":          func(task *ScheduledTask) { task.Cron = "0 9 * *" },
		"cron range":    func(task *ScheduledTask) { task.Cron = "61 9 * * *" },
		"cron every":    func(task *ScheduledTask) { task.Cron = "@every 1s" },
		"cron zone":     func(task *ScheduledTask) { task.Cron = "TZ=UTC 0 9 * * *" },
		"cron never":    func(task *ScheduledTask) { task.Cron = "0 0 30 2 *" },
		"timezone":      func(task *ScheduledTask) { task.Timezone = "Marte/Olimpo" },
		"timezone none": func(task *ScheduledTask) { task.Timezone = "" },
		"timezone here": func(task *ScheduledTask) { task.Timezone = "Local" },
	} {
		task := valid
		change(&task)
		var refusal *ValidationError
		if err := task.Plan(time.Now()); !errors.As(err, &refusal) || refusal.Field != field[:len(refusal.Field)] {
			t.Errorf("%s: got %v", field, err)
		}
	}
	if err := valid.Plan(time.Now()); err != nil || !valid.NextRunAt.IsZero() {
		t.Errorf("a paused task has no next run: %v, %v", valid.NextRunAt, err)
	}
	valid.Enabled = true
	if err := valid.Plan(time.Now()); err != nil || valid.NextRunAt.IsZero() {
		t.Errorf("got %v, %v", valid.NextRunAt, err)
	}
}
