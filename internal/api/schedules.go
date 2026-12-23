package api

import (
	"net/http"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

type scheduleRequest struct {
	Title    string `json:"title"`
	Prompt   string `json:"prompt"`
	Cron     string `json:"cron"`
	Timezone string `json:"timezone"`
	Enabled  bool   `json:"enabled"`
}

func (request scheduleRequest) applyTo(task *domain.ScheduledTask) error {
	task.Title, task.Prompt, task.Cron, task.Timezone, task.Enabled = request.Title, request.Prompt, request.Cron, request.Timezone, request.Enabled
	return task.Plan(time.Now())
}

type scheduleResponse struct {
	ID        string     `json:"id"`
	ThreadID  string     `json:"thread_id"`
	AgentID   string     `json:"agent_id"`
	Title     string     `json:"title"`
	Prompt    string     `json:"prompt"`
	Cron      string     `json:"cron"`
	Timezone  string     `json:"timezone"`
	Enabled   bool       `json:"enabled"`
	NextRunAt *time.Time `json:"next_run_at"` // null while paused.
	CreatedAt time.Time  `json:"created_at"`
}

func newScheduleResponse(task domain.ScheduledTask) scheduleResponse {
	response := scheduleResponse{
		ID: task.ID, ThreadID: task.ThreadID, AgentID: task.AgentID, Title: task.Title, Prompt: task.Prompt,
		Cron: task.Cron, Timezone: task.Timezone, Enabled: task.Enabled, CreatedAt: task.CreatedAt,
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
	s.handle("PUT /api/schedules/{id}", s.updateSchedule)
	s.handle("DELETE /api/schedules/{id}", s.deleteSchedule)
}

func (s *Server) listSchedules(w http.ResponseWriter, r *http.Request) error {
	tasks, err := s.store.ScheduledTasks(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"schedules": mapSlice(tasks, newScheduleResponse)})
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
	thread, err := domain.NewThread(request.AgentID, task.Title, now)
	if err != nil {
		return err
	}
	if err := s.store.CreateScheduledTask(r.Context(), task, thread); err != nil {
		return err
	}
	task.ThreadID, task.AgentID = thread.ID, thread.AgentID
	writeJSON(w, http.StatusCreated, newScheduleResponse(task))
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
	if err := request.applyTo(&task); err != nil {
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
