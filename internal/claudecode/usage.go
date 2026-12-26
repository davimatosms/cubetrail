package claudecode

import (
	"encoding/json"
	"math"
	"time"
)

// Usage says how much of the plan is spent. Claude Code only tells it along with an answer,
// so it is as old as the last one.
type Usage struct {
	FiveHours *UsageWindow `json:"five_hours,omitempty"`
	Week      *UsageWindow `json:"week,omitempty"`
	UpdatedAt *time.Time   `json:"updated_at,omitempty"` // Missing until the first answer.
}

// UsageWindow is one limit of the plan.
type UsageWindow struct {
	UsedPercent int       `json:"used_percent"`
	ResetsAt    time.Time `json:"resets_at"`
}

// Usage returns what the last answer told, without the limits that have already reset.
func (c *Client) Usage() Usage {
	c.mu.Lock()
	defer c.mu.Unlock()
	usage := c.usage
	usage.FiveHours, usage.Week = usage.FiveHours.at(time.Now()), usage.Week.at(time.Now())
	return usage
}

func (w *UsageWindow) at(now time.Time) *UsageWindow {
	if w == nil || now.Before(w.ResetsAt) {
		return w
	}
	return nil
}

// recordUsage never fails the answer: this event is extra information and its format may change.
func (c *Client) recordUsage(info json.RawMessage) {
	type window struct {
		Utilization *float64 `json:"utilization"`
		ResetsAt    int64    `json:"resetsAt"`
	}
	var limits struct {
		Windows struct {
			FiveHours window `json:"five_hour"`
			Week      window `json:"seven_day"`
		} `json:"unifiedWindows"`
	}
	if json.Unmarshal(info, &limits) != nil {
		return
	}
	read := func(w window) *UsageWindow {
		if w.Utilization == nil || w.ResetsAt == 0 {
			return nil
		}
		return &UsageWindow{UsedPercent: int(math.Round(*w.Utilization * 100)), ResetsAt: time.Unix(w.ResetsAt, 0).UTC()}
	}
	now := time.Now().UTC()
	usage := Usage{FiveHours: read(limits.Windows.FiveHours), Week: read(limits.Windows.Week), UpdatedAt: &now}
	if usage.FiveHours == nil && usage.Week == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.usage = usage
}
