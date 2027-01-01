package api

import (
	"net/http"

	"github.com/davimatosms/cubetrail/internal/community"
)

func (s *Server) listCommunityAgents(w http.ResponseWriter, r *http.Request) error {
	agents, err := community.List(r.Context(), s.communityList)
	if err != nil {
		s.logger.Warn("could not read the community", "error", err)
		return &apiError{Status: http.StatusBadGateway, Code: "community_unavailable", Message: "Couldn't open the community. Check your internet connection and try again."}
	}
	writeJSON(w, http.StatusOK, map[string]any{"agents": agents})
	return nil
}

// shareAgent shows what would be published. The user sends it on GitHub.
func (s *Server) shareAgent(w http.ResponseWriter, r *http.Request) error {
	file, _, err := s.buildAgentFile(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	if err := file.CheckOriginal(); err != nil {
		return &apiError{Status: http.StatusConflict, Code: "not_original", Message: err.Error()}
	}
	submission, err := file.Submit()
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"agent": file, "has_secret": file.HasSecret(), "submission": submission})
	return nil
}
