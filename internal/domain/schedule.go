package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/robfig/cron/v3"
)

const maxPromptLength = 20_000

// cronFields has no descriptors such as "@every", and Next assumes that the time zone is
// never part of the expression.
var cronFields = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)

// ScheduledTask is a request sent to an agent at certain times.
type ScheduledTask struct {
	ID string
	// ThreadID is where the answers appear. The agent is the one that owns it.
	ThreadID string
	AgentID  string
	Title    string
	Prompt   string
	Cron     string // Five fields: minute, hour, day, month, weekday.
	Timezone string // IANA name, such as "America/Sao_Paulo".
	Enabled  bool
	// NextRunAt is zero while the task is paused.
	NextRunAt time.Time
	CreatedAt time.Time

	// SuggestTokens is the limit, each time, of the main agent, which only reads and suggests.
	// It is zero in an ordinary task.
	SuggestTokens int

	Trigger      Trigger
	TriggerState string // What the last check saw. Empty before the first one.
	TriggerError string // Why the last check failed.
}

// Plan validates the task and calculates the next time it runs.
func (t *ScheduledTask) Plan(now time.Time) error {
	title, err := ValidateThreadTitle(t.Title)
	if err != nil {
		return err
	}
	t.Title, t.Prompt, t.Cron = title, strings.TrimSpace(t.Prompt), strings.Join(strings.Fields(t.Cron), " ")
	if t.Prompt == "" || utf8.RuneCountInString(t.Prompt) > maxPromptLength {
		return invalid("prompt", "say what the agent should do, in up to 20,000 characters")
	}
	if t.SuggestTokens != 0 && !isTokenBudget(t.SuggestTokens) {
		return invalid("suggest_tokens", "the token limit goes from 1,000 to 10,000,000")
	}
	if err := t.Trigger.validate(); err != nil {
		return err
	}
	next, err := t.Next(now)
	if err != nil {
		return err
	}
	t.NextRunAt = time.Time{}
	if t.Enabled {
		t.NextRunAt = next
	}
	return nil
}

// Next returns the first time after now, in UTC. A time skipped by the start of daylight
// saving runs as soon as the clock jumps, and a time that happens twice runs once.
func (t *ScheduledTask) Next(now time.Time) (time.Time, error) {
	// LoadLocation accepts these two, but their meaning depends on the computer.
	if t.Timezone == "" || t.Timezone == "Local" {
		return time.Time{}, invalid("timezone", "enter a time zone, like America/New_York")
	}
	location, err := time.LoadLocation(t.Timezone)
	if err != nil {
		return time.Time{}, invalid("timezone", "unknown time zone, use a name like America/New_York")
	}
	if strings.Contains(t.Cron, "TZ=") {
		return time.Time{}, invalid("cron", "enter the time zone in its own field")
	}
	schedule, err := cronFields.Parse(t.Cron)
	if err != nil {
		return time.Time{}, invalid("cron", "invalid schedule, use five fields, like 0 9 * * 1-5")
	}
	// The library walks over the clock on the wall, written as if it were UTC, so that it
	// never meets a jump. Each result is then placed in the real time zone.
	local := now.In(location)
	wall := time.Date(local.Year(), local.Month(), local.Day(), local.Hour(), local.Minute(), local.Second(), 0, time.UTC)
	for {
		wall = schedule.Next(wall)
		if wall.IsZero() {
			return time.Time{}, invalid("cron", "this time never happens")
		}
		if moment := atWallClock(wall, location); moment.After(now) {
			return moment.UTC(), nil
		}
	}
}

// atWallClock returns when the clocks of a place show a time.
func atWallClock(wall time.Time, location *time.Location) time.Time {
	moment := time.Date(wall.Year(), wall.Month(), wall.Day(), wall.Hour(), wall.Minute(), 0, 0, location)
	if moment.Hour() == wall.Hour() && moment.Minute() == wall.Minute() {
		return moment
	}
	// The clocks skipped this time. time.Date answers from either side of the jump.
	start, end := moment.ZoneBounds()
	shown := time.Date(moment.Year(), moment.Month(), moment.Day(), moment.Hour(), moment.Minute(), 0, 0, time.UTC)
	if shown.After(wall) {
		return start
	}
	return end
}

// RunStatus is the state of one execution of a scheduled task.
type RunStatus string

const (
	RunRunning     RunStatus = "running"
	RunWaiting     RunStatus = "waiting_approval" // Running, but stopped until the user answers.
	RunDone        RunStatus = "done"
	RunFailed      RunStatus = "failed"
	RunInterrupted RunStatus = "interrupted" // By the user, or because CubeTrail was closed.
)

// ScheduledRun is one execution of a scheduled task.
type ScheduledRun struct {
	ID           string
	TaskID       string
	ScheduledFor time.Time
	Status       RunStatus
	Error        string
	StartedAt    time.Time
	FinishedAt   time.Time // Zero while running.
}
