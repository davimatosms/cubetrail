package api

import (
	"encoding/csv"
	"net/http"
	"strings"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
)

const actionLogPage = 100

type actionResponse struct {
	Position  int64                 `json:"position"`
	At        time.Time             `json:"at"`
	AgentID   string                `json:"agent_id"`
	AgentName string                `json:"agent_name"`
	ThreadID  string                `json:"thread_id"`
	OwnerID   string                `json:"owner_id"`
	Tool      string                `json:"tool"`
	Title     string                `json:"title"`
	Target    string                `json:"target"`
	Decision  domain.ActionDecision `json:"decision"`
	Rule      string                `json:"rule"`
	Outcome   domain.ActionOutcome  `json:"outcome"`
}

func (s *Server) registerActionLogRoutes() {
	s.handle("GET /api/actions", s.listActions)
	s.handle("GET /api/actions/export", s.exportActions)
}

func (s *Server) listActions(w http.ResponseWriter, r *http.Request) error {
	before, err := queryNumber(r, "before", 0)
	if err != nil {
		return err
	}
	filter := actionFilter(r)
	filter.Before, filter.Limit = before, actionLogPage+1 // One more tells whether there is another page.
	records, err := s.store.Actions(r.Context(), filter)
	if err != nil {
		return err
	}
	next := int64(0)
	if len(records) > actionLogPage {
		records = records[:actionLogPage]
		next = records[actionLogPage-1].Position
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"actions":     mapSlice(records, func(record domain.ActionRecord) actionResponse { return actionResponse(record) }),
		"next_before": next,
	})
	return nil
}

func actionFilter(r *http.Request) memory.ActionFilter {
	return memory.ActionFilter{AgentID: r.URL.Query().Get("agent_id"), Text: strings.TrimSpace(r.URL.Query().Get("q"))}
}

// exportActions sends every line of the search as a spreadsheet.
func (s *Server) exportActions(w http.ResponseWriter, r *http.Request) error {
	filter := actionFilter(r)
	filter.Limit = -1
	records, err := s.store.Actions(r.Context(), filter)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="cubetrail-actions.csv"`)
	output := csv.NewWriter(w)
	lines := [][]string{{"date", "agent", "tool", "action", "target", "decided_by", "rule", "outcome"}}
	for _, record := range records {
		lines = append(lines, mapSlice([]string{record.At.Format(time.RFC3339), record.AgentName, record.Tool, record.Title, record.Target, string(record.Decision), record.Rule, string(record.Outcome)}, plainCell))
	}
	return output.WriteAll(lines)
}

// plainCell keeps a spreadsheet from running a text of an agent as a formula.
func plainCell(text string) string {
	if text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) {
		return "'" + text
	}
	return text
}
