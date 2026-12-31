package api

import (
	"context"
	"net/http"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const maxListedRuns = 50

type scheduleRequest struct {
	Title    string `json:"title"`
	Prompt   string `json:"prompt"`
	Cron     string `json:"cron"`
	Timezone string `json:"timezone"`
	Enabled  bool   `json:"enabled"`
	// Trigger is null in a task that starts at its times.
	Trigger *domain.Trigger `json:"trigger"`
	// SuggestTokens makes the task the main agent, which only reads.
	SuggestTokens int `json:"suggest_tokens"`
}

func (request scheduleRequest) applyTo(task *domain.ScheduledTask) error {
	task.Title, task.Prompt, task.Cron, task.Timezone, task.Enabled = request.Title, request.Prompt, request.Cron, request.Timezone, request.Enabled
	task.SuggestTokens = request.SuggestTokens
	task.Trigger = domain.Trigger{}
	if request.Trigger != nil {
		task.Trigger = *request.Trigger
	}
	return task.Plan(time.Now())
}

type scheduleResponse struct {
	ID        string       `json:"id"`
	ThreadID  string       `json:"thread_id"`
	AgentID   string       `json:"agent_id"`
	Title     string       `json:"title"`
	Prompt    string       `json:"prompt"`
	Cron      string       `json:"cron"`
	Timezone  string       `json:"timezone"`
	Enabled   bool         `json:"enabled"`
	NextRunAt *time.Time   `json:"next_run_at"` // null while paused.
	LastRun   *runResponse `json:"last_run"`    // Only in the list, null before the first one.
	CreatedAt time.Time    `json:"created_at"`

	Trigger      *domain.Trigger `json:"trigger"`
	TriggerError string          `json:"trigger_error,omitempty"`

	SuggestTokens int `json:"suggest_tokens"`
}

type runResponse struct {
	ID           string           `json:"id"`
	ScheduledFor time.Time        `json:"scheduled_for"`
	Status       domain.RunStatus `json:"status"`
	Error        string           `json:"error,omitempty"`
	StartedAt    time.Time        `json:"started_at"`
	FinishedAt   *time.Time       `json:"finished_at"`
}

func newRunResponse(run domain.ScheduledRun) runResponse {
	response := runResponse{ID: run.ID, ScheduledFor: run.ScheduledFor, Status: run.Status, Error: run.Error, StartedAt: run.StartedAt}
	if !run.FinishedAt.IsZero() {
		response.FinishedAt = &run.FinishedAt
	}
	return response
}

func newScheduleResponse(task domain.ScheduledTask) scheduleResponse {
	response := scheduleResponse{
		ID: task.ID, ThreadID: task.ThreadID, AgentID: task.AgentID, Title: task.Title, Prompt: task.Prompt,
		Cron: task.Cron, Timezone: task.Timezone, Enabled: task.Enabled, CreatedAt: task.CreatedAt, TriggerError: task.TriggerError, SuggestTokens: task.SuggestTokens,
	}
	if task.Trigger.Kind != "" {
		response.Trigger = &task.Trigger
	}
	if !task.NextRunAt.IsZero() {
		response.NextRunAt = &task.NextRunAt
	}
	return response
}

func (s *Server) registerScheduleRoutes() {
	s.handle("GET /api/schedules", s.listSchedules)
	s.handle("POST /api/schedules", s.createSchedule)
	s.handle("GET /api/schedules/{id}", s.getSchedule)
	s.handle("GET /api/schedules/{id}/runs", s.listScheduleRuns)
	s.handle("PUT /api/schedules/{id}", s.updateSchedule)
	s.handle("DELETE /api/schedules/{id}", s.deleteSchedule)
	s.handle("POST /api/schedules/{id}/run", s.runSchedule)
}

func (s *Server) listSchedules(w http.ResponseWriter, r *http.Request) error {
	tasks, err := s.store.ScheduledTasks(r.Context())
	if err != nil {
		return err
	}
	lastRuns, err := s.store.LastScheduledRuns(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"schedules": mapSlice(tasks, func(task domain.ScheduledTask) scheduleResponse {
		response := newScheduleResponse(task)
		if run, found := lastRuns[task.ID]; found {
			last := newRunResponse(run)
			response.LastRun = &last
		}
		return response
	})})
	return nil
}

// listScheduleRuns returns the last executions, newest first.
func (s *Server) listScheduleRuns(w http.ResponseWriter, r *http.Request) error {
	task, err := s.store.ScheduledTask(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	runs, err := s.store.ScheduledRuns(r.Context(), task.ID, maxListedRuns)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"runs": mapSlice(runs, newRunResponse)})
	return nil
}

func (s *Server) getSchedule(w http.ResponseWriter, r *http.Request) error {
	task, err := s.store.ScheduledTask(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, newScheduleResponse(task))
	return nil
}

func (s *Server) createSchedule(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		AgentID string `json:"agent_id"`
		scheduleRequest
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	now := time.Now().UTC()
	task := domain.ScheduledTask{ID: domain.NewID(), CreatedAt: now}
	if err := request.applyTo(&task); err != nil {
		return err
	}
	if err := s.checkTrigger(r.Context(), request.AgentID, task); err != nil {
		return err
	}
	thread, err := domain.NewThread(request.AgentID, task.Title, now)
	if err != nil {
		return err
	}
	project, err := s.store.CurrentProject(r.Context())
	if err != nil {
		return err
	}
	thread.ProjectID = project.ID
	if err := s.store.CreateScheduledTask(r.Context(), task, thread); err != nil {
		return err
	}
	task.ThreadID, task.AgentID = thread.ID, thread.AgentID
	writeJSON(w, http.StatusCreated, newScheduleResponse(task))
	return nil
}

// checkTrigger lets a paused task keep an app that is gone, so that the user can pause it.
func (s *Server) checkTrigger(ctx context.Context, agentID string, task domain.ScheduledTask) error {
	if task.Trigger.Kind != domain.TriggerApp || !task.Enabled {
		return nil
	}
	if err := s.apps.CheckReadable(ctx, agentID, task.Trigger); err != nil {
		return &domain.ValidationError{Field: "trigger", Message: err.Error()}
	}
	return nil
}

// updateSchedule replaces the task. To pause, the client sends enabled as false.
func (s *Server) updateSchedule(w http.ResponseWriter, r *http.Request) error {
	var request scheduleRequest
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	task, err := s.store.ScheduledTask(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	// Forgetting the field must not let the main agent change things.
	if (task.SuggestTokens > 0) != (request.SuggestTokens > 0) {
		return &domain.ValidationError{Field: "suggest_tokens", Message: "a task cannot become the main agent or stop being it, create another"}
	}
	if err := request.applyTo(&task); err != nil {
		return err
	}
	if err := s.checkTrigger(r.Context(), task.AgentID, task); err != nil {
		return err
	}
	if err := s.store.UpdateScheduledTask(r.Context(), task); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, newScheduleResponse(task))
	return nil
}

func (s *Server) deleteSchedule(w http.ResponseWriter, r *http.Request) error {
	if err := s.store.DeleteScheduledTask(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// runSchedule tests a task now. Its next time does not change.
func (s *Server) runSchedule(w http.ResponseWriter, r *http.Request) error {
	if err := s.schedules.RunNow(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
