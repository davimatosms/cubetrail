package api

import "net/http"

func (s *Server) registerProviderRoutes() {
	s.handle("GET /api/providers", s.listProviders)
	s.handle("PUT /api/providers/{id}/key", s.saveProviderKey)
	s.handle("DELETE /api/providers/{id}/key", s.deleteProviderKey)
	s.handle("GET /api/providers/{id}/models", s.listProviderModels)
}

func (s *Server) listProviders(w http.ResponseWriter, _ *http.Request) error {
	providers, err := s.models.KeyProviders()
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"providers": providers})
	return nil
}

func (s *Server) saveProviderKey(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Key string `json:"key"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	if err := s.models.SaveKey(r.Context(), r.PathValue("id"), request.Key); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) deleteProviderKey(w http.ResponseWriter, r *http.Request) error {
	if err := s.models.DeleteKey(r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) listProviderModels(w http.ResponseWriter, r *http.Request) error {
	models, err := s.models.ProviderModels(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": models})
	return nil
}
