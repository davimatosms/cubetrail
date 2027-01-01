package api

import (
	"net/http"
	"time"

	"github.com/davimatosms/cubetrail/internal/apps"
	"github.com/davimatosms/cubetrail/internal/domain"
)

type connectionResponse struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	URL            string            `json:"url"`
	Command        string            `json:"command,omitempty"`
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
		ID: connection.ID, Name: connection.Name, URL: connection.URL, Command: connection.Command, TrustsReadOnly: connection.TrustsReadOnly,
		Tools: mapSlice(connection.Tools, func(tool domain.AppTool) appToolResponse {
			return appToolResponse{Name: tool.Name, Description: tool.Description, ReadOnly: tool.ReadOnly}
		}),
		AgentIDs: connection.AgentIDs, CreatedAt: connection.CreatedAt,
	}
}

func (s *Server) registerConnectionRoutes() {
	s.handle("GET /api/connections", s.listConnections)
	s.handle("POST /api/connections", s.createConnection)
	s.handle("POST /api/connections/local", s.createLocalConnection)
	s.handle("POST /api/connections/{id}/refresh", s.refreshConnection)
	s.handle("PUT /api/connections/{id}/agents", s.setConnectionAgents)
	s.handle("PUT /api/connections/{id}/trust", s.setConnectionTrust)
	s.handle("DELETE /api/connections/{id}", s.deleteConnection)
	s.handle("GET /api/connections/catalog", s.listCatalog)
	s.handle("GET /api/connections/login", s.getConnectionLogin)
	s.handle("POST /api/connections/login", s.startConnectionLogin)
	s.handle("POST /api/connections/login/cancel", s.cancelConnectionLogin)
	s.handle("POST /api/connections/{id}/login", s.repeatConnectionLogin)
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

// createLocalConnection runs a program with the access of the user, so it needs their
// confirmation of the exact command.
func (s *Server) createLocalConnection(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Name           string `json:"name"`
		Command        string `json:"command"`
		Variables      string `json:"variables"`
		TrustsReadOnly bool   `json:"trusts_read_only"`
		Confirmed      bool   `json:"confirmed"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	if !request.Confirmed {
		return &domain.ValidationError{Field: "confirmed", Message: "review the command before it runs"}
	}
	connection, err := s.apps.ConnectLocal(r.Context(), request.Name, request.Command, request.Variables, request.TrustsReadOnly)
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

// setConnectionTrust decides whether reading needs an approval. It counts from the next turn.
func (s *Server) setConnectionTrust(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		TrustsReadOnly bool `json:"trusts_read_only"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	id := r.PathValue("id")
	if err := s.store.SetConnectionTrust(r.Context(), id, request.TrustsReadOnly); err != nil {
		return err
	}
	connection, err := s.store.Connection(r.Context(), id)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, newConnectionResponse(connection))
	return nil
}

// deleteConnection tells whether the app confirmed the end of the access.
func (s *Server) deleteConnection(w http.ResponseWriter, r *http.Request) error {
	revoked, err := s.apps.Disconnect(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]bool{"revoked": revoked})
	return nil
}

// listCatalog has the known apps. Any other server is connected by its address.
func (s *Server) listCatalog(w http.ResponseWriter, _ *http.Request) error {
	writeJSON(w, http.StatusOK, map[string]any{"apps": apps.Catalog()})
	return nil
}

func (s *Server) getConnectionLogin(w http.ResponseWriter, _ *http.Request) error {
	writeJSON(w, http.StatusOK, s.apps.LoginStatus())
	return nil
}

// startConnectionLogin connects a new app through the browser.
func (s *Server) startConnectionLogin(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Name           string `json:"name"`
		URL            string `json:"url"`
		TrustsReadOnly bool   `json:"trusts_read_only"`
		ClientID       string `json:"client_id"`
		ClientSecret   string `json:"client_secret"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	client := apps.OAuthClient{ID: request.ClientID, Secret: request.ClientSecret}
	if err := s.apps.StartLogin(r.Context(), request.Name, request.URL, request.TrustsReadOnly, client); err != nil {
		return err
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

// repeatConnectionLogin replaces an access that expired.
func (s *Server) repeatConnectionLogin(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	client := apps.OAuthClient{ID: request.ClientID, Secret: request.ClientSecret}
	if err := s.apps.StartLoginAgain(r.Context(), r.PathValue("id"), client); err != nil {
		return err
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

func (s *Server) cancelConnectionLogin(w http.ResponseWriter, _ *http.Request) error {
	s.apps.CancelLogin()
	w.WriteHeader(http.StatusNoContent)
	return nil
}
