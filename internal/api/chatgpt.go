package api

import "net/http"

func (s *Server) registerChatGPTRoutes() {
	s.handle("GET /api/chatgpt", s.getChatGPTStatus)
	s.handle("GET /api/chatgpt/models", s.listChatGPTModels)
	s.handle("POST /api/chatgpt/login", s.startChatGPTLogin)
	s.handle("POST /api/chatgpt/login/cancel", s.cancelChatGPTLogin)
	s.handle("POST /api/chatgpt/logout", s.signOutOfChatGPT)
}

func (s *Server) getChatGPTStatus(w http.ResponseWriter, _ *http.Request) error {
	status, err := s.chatGPT.Status()
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, status)
	return nil
}

func (s *Server) listChatGPTModels(w http.ResponseWriter, r *http.Request) error {
	models, err := s.chatGPT.Models(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": models})
	return nil
}

func (s *Server) startChatGPTLogin(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		OtherAccount bool `json:"other_account"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	if err := s.chatGPT.StartLogin(request.OtherAccount); err != nil {
		return err
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

func (s *Server) cancelChatGPTLogin(w http.ResponseWriter, _ *http.Request) error {
	s.chatGPT.CancelLogin()
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// signOutOfChatGPT tells whether OpenAI confirmed the end of the session.
func (s *Server) signOutOfChatGPT(w http.ResponseWriter, r *http.Request) error {
	revoked, err := s.chatGPT.SignOut(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]bool{"revoked": revoked})
	return nil
}
