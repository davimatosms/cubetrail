package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
)

const (
	defaultMessagePage = 50
	maxMessagePage     = 200
)

type threadResponse struct {
	ID        string        `json:"id"`
	AgentID   string        `json:"agent_id"`
	ProjectID string        `json:"project_id"`
	Title     string        `json:"title"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
	Busy      bool          `json:"busy"` // Agents are working on it.
	Todos     []domain.Todo `json:"todos,omitempty"`
	PlanMode  bool          `json:"plan_mode"`
	// Preview is the beginning of the last message. Only in the list.
	Preview     string             `json:"preview,omitempty"`
	PreviewRole domain.MessageRole `json:"preview_role,omitempty"`
	// TaskFrom is the agent that gave the latest work. Empty when it was the user.
	TaskFrom string `json:"task_from,omitempty"`
	// Failed says that the latest work ended in an error. Only in the list.
	Failed bool `json:"failed,omitempty"`
}

func newThreadResponse(thread domain.Thread) threadResponse {
	return threadResponse{ID: thread.ID, AgentID: thread.AgentID, ProjectID: thread.ProjectID, Title: thread.Title, CreatedAt: thread.CreatedAt, UpdatedAt: thread.UpdatedAt, Todos: thread.Todos, PlanMode: thread.PlanMode}
}

func (s *Server) describeThread(thread domain.Thread) threadResponse {
	response := newThreadResponse(thread)
	response.Busy = s.runner.IsBusy(thread.ID)
	return response
}

func (s *Server) registerThreadRoutes() {
	s.handle("GET /api/threads", s.listThreads)
	s.handle("POST /api/threads", s.createThread)
	s.handle("GET /api/threads/{id}", s.getThread)
	s.handle("PATCH /api/threads/{id}", s.changeThread)
	s.handle("DELETE /api/threads/{id}/todos", s.dismissTodos)
	s.handle("POST /api/threads/{id}/rewind", s.rewindThread)
	s.handle("POST /api/threads/{id}/branch", s.branchThread)
	s.handle("GET /api/threads/{id}/subtasks", s.listSubtasks)
	s.handle("DELETE /api/threads/{id}", s.deleteThread)
	s.handle("GET /api/threads/{id}/messages", s.listMessages)
}

func (s *Server) listThreads(w http.ResponseWriter, r *http.Request) error {
	threads, err := s.store.Threads(r.Context())
	if err != nil {
		return err
	}
	previews, err := s.store.ThreadPreviews(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"threads": mapSlice(threads, func(thread domain.Thread) threadResponse {
		response := s.describeThread(thread)
		preview := previews[thread.ID]
		response.Preview, response.PreviewRole, response.TaskFrom, response.Failed = preview.Text, preview.Role, preview.TaskFrom, preview.Failed
		return response
	})})
	return nil
}

func (s *Server) getThread(w http.ResponseWriter, r *http.Request) error {
	thread, err := s.store.Thread(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, s.describeThread(thread))
	return nil
}

func (s *Server) createThread(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		AgentID  string `json:"agent_id"`
		Title    string `json:"title"`
		PlanMode bool   `json:"plan_mode"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	thread, err := domain.NewThread(request.AgentID, request.Title, time.Now().UTC())
	if err != nil {
		return err
	}
	project, err := s.store.CurrentProject(r.Context())
	if err != nil {
		return err
	}
	thread.PlanMode, thread.ProjectID = request.PlanMode, project.ID
	if err := s.store.CreateThread(r.Context(), thread); err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, s.describeThread(thread))
	return nil
}

// changeThread applies the fields that were sent.
func (s *Server) changeThread(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Title    *string `json:"title"`
		PlanMode *bool   `json:"plan_mode"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	if request.Title != nil {
		title, err := domain.ValidateThreadTitle(*request.Title)
		if err != nil {
			return err
		}
		if err := s.store.RenameThread(r.Context(), r.PathValue("id"), title); err != nil {
			return err
		}
	}
	if request.PlanMode != nil {
		if err := s.runner.SetPlanMode(r.Context(), r.PathValue("id"), *request.PlanMode); err != nil {
			return err
		}
	}
	return s.getThread(w, r)
}

func (s *Server) dismissTodos(w http.ResponseWriter, r *http.Request) error {
	if err := s.runner.DismissTodos(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

type messageReference struct {
	MessageID string `json:"message_id"`
}

// rewindThread removes a message of the user and everything after it. Files do not change.
func (s *Server) rewindThread(w http.ResponseWriter, r *http.Request) error {
	var request messageReference
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	threadID := r.PathValue("id")
	if err := s.runner.WhileIdle(threadID, func() error {
		return s.store.RewindThread(r.Context(), threadID, request.MessageID)
	}); err != nil {
		return err
	}
	s.hub.Publish(events.Event{Type: events.ThreadRewound, ThreadID: threadID, Payload: struct{}{}})
	return s.getThread(w, r)
}

// branchThread starts a conversation with what came before a message of the user.
func (s *Server) branchThread(w http.ResponseWriter, r *http.Request) error {
	var request messageReference
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	var branch domain.Thread
	err := s.runner.WhileIdle(r.PathValue("id"), func() (err error) {
		branch, err = s.store.BranchThread(r.Context(), r.PathValue("id"), request.MessageID)
		return err
	})
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, s.describeThread(branch))
	return nil
}

func (s *Server) listSubtasks(w http.ResponseWriter, r *http.Request) error {
	writeJSON(w, http.StatusOK, events.SubtasksUpdatedPayload{Subtasks: s.runner.Subtasks(r.PathValue("id"))})
	return nil
}

func (s *Server) deleteThread(w http.ResponseWriter, r *http.Request) error {
	threadID := r.PathValue("id")
	s.runner.Stop(threadID)
	err := s.runner.WhileIdle(threadID, func() error {
		s.background.StopThread(threadID)
		subtasks, err := s.store.Subtasks(r.Context(), threadID)
		if err != nil {
			return err
		}
		for _, id := range append(mapSlice(subtasks, func(subtask domain.Thread) string { return subtask.ID }), threadID) {
			if err := s.removeWorktreeIfAny(r.Context(), id, confirmsDiscard(r)); err != nil {
				return err
			}
			if err := s.browser.CloseTab(r.Context(), id); err != nil {
				return err
			}
		}
		return s.store.DeleteThread(r.Context(), threadID)
	})
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// listMessages returns one page, oldest first. To read further back, the client passes
// the position of the first message it has as "before".
func (s *Server) listMessages(w http.ResponseWriter, r *http.Request) error {
	before, err := queryNumber(r, "before", 0)
	if err != nil {
		return err
	}
	limit, err := queryNumber(r, "limit", defaultMessagePage)
	if err != nil {
		return err
	}
	if limit < 1 || limit > maxMessagePage {
		return badRequest("limit goes from 1 to 200")
	}
	threadID := r.PathValue("id")
	if _, err := s.store.Thread(r.Context(), threadID); err != nil {
		return err
	}
	// One extra message tells whether there is a previous page.
	messages, err := s.store.MessagesBefore(r.Context(), threadID, before, int(limit)+1)
	if err != nil {
		return err
	}
	hasMore := len(messages) > int(limit)
	if hasMore {
		messages = messages[1:]
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": mapSlice(messages, events.NewMessagePayload), "has_more": hasMore})
	return nil
}

func queryNumber(r *http.Request, name string, fallback int64) (int64, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return fallback, nil
	}
	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil || number < 0 {
		return 0, badRequest(name + " must be a positive number")
	}
	return number, nil
}
