package httpapi

import (
	"net/http"

	"hexbit-back/internal/service"
)

func (s *Server) adminProviderAccounts(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.ProviderAccounts(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) adminCreateProviderAccount(w http.ResponseWriter, r *http.Request) {
	var input service.AlibabaAccountInput
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CreateProviderAccount(r.Context(), userID(r.Context()), input)
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) adminUpdateProviderAccount(w http.ResponseWriter, r *http.Request) {
	var input service.AlibabaAccountUpdateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	err := s.service.UpdateProviderAccount(r.Context(), userID(r.Context()), r.PathValue("id"), input)
	respondEmpty(w, err)
}

func (s *Server) adminDeleteProviderAccount(w http.ResponseWriter, r *http.Request) {
	respondEmpty(w, s.service.DeleteProviderAccount(r.Context(), userID(r.Context()), r.PathValue("id")))
}

func (s *Server) adminProviderAccountUsers(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.ProviderAccountUsers(r.Context(), userID(r.Context()), r.PathValue("id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) adminBindProviderAccountUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		UserID    string `json:"user_id"`
		IsDefault bool   `json:"is_default"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	err := s.service.BindProviderAccountUser(r.Context(), userID(r.Context()), r.PathValue("id"), input.UserID, input.IsDefault)
	respondEmpty(w, err)
}

func (s *Server) adminUnbindProviderAccountUser(w http.ResponseWriter, r *http.Request) {
	err := s.service.UnbindProviderAccountUser(r.Context(), userID(r.Context()), r.PathValue("id"), r.PathValue("userId"))
	respondEmpty(w, err)
}

func (s *Server) adminUsers(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.AdminUsers(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) adminCreateUser(w http.ResponseWriter, r *http.Request) {
	var input service.AdminCreateUserInput
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CreateAdminUser(r.Context(), userID(r.Context()), input)
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) adminUpdateUser(w http.ResponseWriter, r *http.Request) {
	var input service.AdminUpdateUserInput
	if !decodeJSON(w, r, &input) {
		return
	}
	respondEmpty(w, s.service.UpdateAdminUser(r.Context(), userID(r.Context()), r.PathValue("id"), input))
}

func (s *Server) adminDisableUser(w http.ResponseWriter, r *http.Request) {
	respondEmpty(w, s.service.DisableAdminUser(r.Context(), userID(r.Context()), r.PathValue("id")))
}

func (s *Server) adminWallets(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.AdminWallets(r.Context(), userID(r.Context()), r.URL.Query().Get("q"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) adminOrders(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.AdminOrders(r.Context(), userID(r.Context()), r.URL.Query().Get("status"), r.URL.Query().Get("q"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) adminRecharges(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.AdminRecharges(r.Context(), userID(r.Context()), r.URL.Query().Get("q"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) adminAliyunRegions(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.AliyunRegions(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) adminCreateAliyunRegion(w http.ResponseWriter, r *http.Request) {
	var input service.AliyunRegionInput
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CreateAliyunRegion(r.Context(), userID(r.Context()), input)
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) adminUpdateAliyunRegion(w http.ResponseWriter, r *http.Request) {
	var input service.AliyunRegionInput
	if !decodeJSON(w, r, &input) {
		return
	}
	respondEmpty(w, s.service.UpdateAliyunRegion(r.Context(), userID(r.Context()), r.PathValue("id"), input))
}

func (s *Server) adminDisableAliyunRegion(w http.ResponseWriter, r *http.Request) {
	respondEmpty(w, s.service.DisableAliyunRegion(r.Context(), userID(r.Context()), r.PathValue("id")))
}

func (s *Server) adminAliyunZones(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.AliyunZones(r.Context(), userID(r.Context()), r.URL.Query().Get("region_id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) adminCreateAliyunZone(w http.ResponseWriter, r *http.Request) {
	var input service.AliyunZoneInput
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CreateAliyunZone(r.Context(), userID(r.Context()), input)
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) adminUpdateAliyunZone(w http.ResponseWriter, r *http.Request) {
	var input service.AliyunZoneInput
	if !decodeJSON(w, r, &input) {
		return
	}
	respondEmpty(w, s.service.UpdateAliyunZone(r.Context(), userID(r.Context()), r.PathValue("id"), input))
}

func (s *Server) adminDisableAliyunZone(w http.ResponseWriter, r *http.Request) {
	respondEmpty(w, s.service.DisableAliyunZone(r.Context(), userID(r.Context()), r.PathValue("id")))
}

func (s *Server) adminProviderResources(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.AdminProviderResources(r.Context(), userID(r.Context()), r.URL.Query().Get("type"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) adminAssociateProviderResource(w http.ResponseWriter, r *http.Request) {
	var input struct {
		AccountID string `json:"account_id"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	err := s.service.AssociateProviderResource(r.Context(), userID(r.Context()), r.PathValue("resourceType"), r.PathValue("resourceId"), input.AccountID)
	respondEmpty(w, err)
}
