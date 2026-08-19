package httpapi

import (
	"net/http"

	"hexbit-back/internal/service"
)

func (s *Server) adminProviderSyncJobs(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.AdminProviderSyncJobs(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) adminCreateProviderSyncJob(w http.ResponseWriter, r *http.Request) {
	var input service.ProviderSyncJobInput
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CreateAdminProviderSyncJob(r.Context(), userID(r.Context()), input)
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) adminUpdateProviderSyncJob(w http.ResponseWriter, r *http.Request) {
	var input service.ProviderSyncJobInput
	if !decodeJSON(w, r, &input) {
		return
	}
	respondEmpty(w, s.service.UpdateAdminProviderSyncJob(r.Context(), userID(r.Context()), r.PathValue("id"), input))
}

func (s *Server) adminDisableProviderSyncJob(w http.ResponseWriter, r *http.Request) {
	respondEmpty(w, s.service.DisableAdminProviderSyncJob(r.Context(), userID(r.Context()), r.PathValue("id")))
}

func (s *Server) adminRunProviderSyncJob(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.RunAdminProviderSync(r.Context(), userID(r.Context()), r.PathValue("id"))
	respond(w, result, err, http.StatusAccepted)
}

func (s *Server) adminProviderSyncRuns(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.AdminProviderSyncRuns(r.Context(), userID(r.Context()), r.PathValue("id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) adminProviderSyncResources(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.AdminProviderSyncResources(r.Context(), userID(r.Context()), r.URL.Query().Get("account_id"), r.URL.Query().Get("type"))
	respond(w, result, err, http.StatusOK)
}
