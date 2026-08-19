package httpapi

import (
	"net/http"

	"hexbit-back/internal/service"
)

func (s *Server) adminChannels(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.AdminChannels(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}
func (s *Server) adminCreateChannel(w http.ResponseWriter, r *http.Request) {
	var input service.AdminChannelInput
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CreateAdminChannel(r.Context(), userID(r.Context()), input)
	respond(w, result, err, http.StatusCreated)
}
func (s *Server) adminUpdateChannel(w http.ResponseWriter, r *http.Request) {
	var input service.AdminChannelInput
	if !decodeJSON(w, r, &input) {
		return
	}
	respondEmpty(w, s.service.UpdateAdminChannel(r.Context(), userID(r.Context()), r.PathValue("id"), input))
}
func (s *Server) adminDeleteChannel(w http.ResponseWriter, r *http.Request) {
	respondEmpty(w, s.service.DeleteAdminChannel(r.Context(), userID(r.Context()), r.PathValue("id")))
}
func (s *Server) adminChannelUsers(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.AdminChannelUsers(r.Context(), userID(r.Context()), r.PathValue("id"))
	respond(w, result, err, http.StatusOK)
}
func (s *Server) adminBindChannelUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		UserID string `json:"user_id"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	respondEmpty(w, s.service.AssignAdminChannelUser(r.Context(), userID(r.Context()), r.PathValue("id"), input.UserID))
}
func (s *Server) adminUnbindChannelUser(w http.ResponseWriter, r *http.Request) {
	respondEmpty(w, s.service.UnassignAdminChannelUser(r.Context(), userID(r.Context()), r.PathValue("id"), r.PathValue("userId")))
}
