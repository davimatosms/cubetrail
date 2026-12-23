package api

import (
	"net/http"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

type connectionResponse struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	URL            string            `json:"url"`
	TrustsReadOnly bool              `json:"trusts_read_only"`
	Tools          []appToolResponse `json:"tools"`
	AgentIDs       []string          `json:"agent_ids"`
	CreatedAt      time.Time         `json:"created_at"`
}

type appToolResponse struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ReadOnly    bool   `json:"read_only"`
}

func newConnectionResponse(connection domain.Connection) connectionResponse {
	return connectionResponse{
		ID: connection.ID, Name: connection.Name, URL: connection.URL, TrustsReadOnly: connection.TrustsReadOnly,
		Tools: mapSlice(connection.Tools, func(tool domain.AppTool) appToolResponse {
			return appToolResponse{Name: tool.Name, Description: tool.Description, ReadOnly: tool.ReadOnly}
		}),
		AgentIDs: connection.AgentIDs, CreatedAt: connection.CreatedAt,
	}
}

func (s *Server) registerConnectionRoutes() {
	s.handle("GET /api/connections", s.listConnections)
	s.handle("POST /api/connections", s.createConnection)
	s.handle("POST /api/connections/{id}/refresh", s.refreshConnection)
	s.handle("PUT /api/connections/{id}/agents", s.setConnectionAgents)
	s.handle("DELETE /api/connections/{id}", s.deleteConnection)
}

func (s *Server) listConnections(w http.ResponseWriter, r *http.Request) error {
	connections, err := s.store.Connections(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"connections": mapSlice(connections, newConnectionResponse)})
	return nil
}

func (s *Server) createConnection(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Name           string `json:"name"`
		URL            string `json:"url"`
		Token          string `json:"token"`
		TrustsReadOnly bool   `json:"trusts_read_only"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	connection, err := s.apps.Connect(r.Context(), request.Name, request.URL, request.Token, request.TrustsReadOnly)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, newConnectionResponse(connection))
	return nil
}

func (s *Server) refreshConnection(w http.ResponseWriter, r *http.Request) error {
	connection, err := s.apps.Refresh(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, newConnectionResponse(connection))
	return nil
}

// setConnectionAgents replaces the whole list of agents that may use the app.
func (s *Server) setConnectionAgents(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		AgentIDs []string `json:"agent_ids"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	id := r.PathValue("id")
	if _, err := s.store.Connection(r.Context(), id); err != nil {
		return err
	}
	if err := s.store.SetConnectionAgents(r.Context(), id, request.AgentIDs); err != nil {
		return err
	}
	connection, err := s.store.Connection(r.Context(), id)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, newConnectionResponse(connection))
	return nil
}

func (s *Server) deleteConnection(w http.ResponseWriter, r *http.Request) error {
	if err := s.apps.Disconnect(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
