package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"hexbit-back/internal/domain"
	"hexbit-back/internal/provider"
	"hexbit-back/internal/service"
	"hexbit-back/internal/store"
)

type Server struct {
	service         *service.Service
	store           *store.Store
	logger          *slog.Logger
	allowedOrigins  map[string]struct{}
	enableDemoTopUp bool
}

func New(service *service.Service, store *store.Store, logger *slog.Logger, allowedOrigins []string, enableDemoTopUp bool) http.Handler {
	server := &Server{service: service, store: store, logger: logger, allowedOrigins: make(map[string]struct{}, len(allowedOrigins)), enableDemoTopUp: enableDemoTopUp}
	for _, origin := range allowedOrigins {
		server.allowedOrigins[origin] = struct{}{}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", server.live)
	mux.HandleFunc("GET /health/ready", server.ready)
	mux.HandleFunc("POST /api/v1/auth/register", server.register)
	mux.HandleFunc("POST /api/v1/auth/login", server.login)
	mux.HandleFunc("GET /api/v1/regions", server.regions)
	mux.HandleFunc("GET /api/v1/offerings", server.offerings)
	mux.HandleFunc("GET /api/v1/models", server.models)

	protected := http.NewServeMux()
	protected.HandleFunc("GET /api/v1/me", server.profile)
	protected.HandleFunc("GET /api/v1/console/state", server.consoleState)
	protected.HandleFunc("PUT /api/v1/console/state", server.saveConsoleState)
	protected.HandleFunc("GET /api/v1/dashboard", server.dashboard)
	protected.HandleFunc("GET /api/v1/wallet", server.wallet)
	protected.HandleFunc("POST /api/v1/wallet/topups", server.topUp)
	protected.HandleFunc("GET /api/v1/wallet/transactions", server.walletTransactions)
	protected.HandleFunc("GET /api/v1/resource-groups", server.resourceGroups)
	protected.HandleFunc("GET /api/v1/orders", server.orders)
	protected.HandleFunc("POST /api/v1/orders", server.createOrder)
	protected.HandleFunc("GET /api/v1/orders/{id}", server.order)
	protected.HandleFunc("POST /api/v1/orders/{id}/pay", server.payOrder)
	protected.HandleFunc("GET /api/v1/instances", server.instances)
	protected.HandleFunc("POST /api/v1/instances", server.createInstances)
	protected.HandleFunc("PATCH /api/v1/instances/{id}", server.updateInstance)
	protected.HandleFunc("POST /api/v1/instances/{id}/password", server.resetInstancePassword)
	protected.HandleFunc("DELETE /api/v1/instances/{id}", server.deleteInstance)
	protected.HandleFunc("POST /api/v1/instances/{id}/actions/{action}", server.instanceAction)
	protected.HandleFunc("GET /api/v1/api-keys", server.apiKeys)
	protected.HandleFunc("POST /api/v1/api-keys", server.createAPIKey)
	protected.HandleFunc("PATCH /api/v1/api-keys/{id}", server.updateAPIKey)
	protected.HandleFunc("DELETE /api/v1/api-keys/{id}", server.revokeAPIKey)
	protected.HandleFunc("GET /api/v1/cloud/vpcs", server.cloudVPCs)
	protected.HandleFunc("POST /api/v1/cloud/vpcs", server.cloudCreateVPC)
	protected.HandleFunc("DELETE /api/v1/cloud/vpcs/{id}", server.cloudDeleteVPC)
	protected.HandleFunc("GET /api/v1/cloud/vpcs/{id}/subnets", server.cloudSubnets)
	protected.HandleFunc("POST /api/v1/cloud/subnets", server.cloudCreateSubnet)
	protected.HandleFunc("DELETE /api/v1/cloud/subnets/{id}", server.cloudDeleteSubnet)
	protected.HandleFunc("POST /api/v1/cloud/eips", server.cloudAllocateEIP)
	protected.HandleFunc("GET /api/v1/cloud/eips", server.cloudEIPs)
	protected.HandleFunc("POST /api/v1/cloud/eips/{id}/release", server.cloudReleaseEIP)
	protected.HandleFunc("POST /api/v1/cloud/eips/{id}/associate", server.cloudAssociateEIP)
	protected.HandleFunc("POST /api/v1/cloud/eips/{id}/unassociate", server.cloudUnassociateEIP)
	protected.HandleFunc("GET /api/v1/cloud/disks", server.cloudDisks)
	protected.HandleFunc("POST /api/v1/cloud/disks", server.cloudCreateDisk)
	protected.HandleFunc("DELETE /api/v1/cloud/disks/{id}", server.cloudDeleteDisk)
	protected.HandleFunc("POST /api/v1/cloud/disks/{id}/attach", server.cloudAttachDisk)
	protected.HandleFunc("POST /api/v1/cloud/disks/{id}/detach", server.cloudDetachDisk)
	protected.HandleFunc("GET /api/v1/cloud/security-groups", server.cloudSecurityGroups)
	protected.HandleFunc("POST /api/v1/cloud/security-groups", server.cloudCreateSecurityGroup)
	protected.HandleFunc("DELETE /api/v1/cloud/security-groups/{id}", server.cloudDeleteSecurityGroup)
	protected.HandleFunc("POST /api/v1/cloud/security-groups/{id}/rules", server.cloudAuthorizeSecurityGroup)
	protected.HandleFunc("POST /api/v1/cloud/security-groups/{id}/rules/revoke", server.cloudRevokeSecurityGroup)
	protected.HandleFunc("GET /api/v1/cloud/resources", server.cloudResources)
	// System administration is intentionally isolated from tenant-facing menus.
	protected.HandleFunc("GET /api/v1/admin/users", server.adminUsers)
	protected.HandleFunc("POST /api/v1/admin/users", server.adminCreateUser)
	protected.HandleFunc("PATCH /api/v1/admin/users/{id}", server.adminUpdateUser)
	protected.HandleFunc("DELETE /api/v1/admin/users/{id}", server.adminDisableUser)
	protected.HandleFunc("GET /api/v1/admin/channels", server.adminChannels)
	protected.HandleFunc("POST /api/v1/admin/channels", server.adminCreateChannel)
	protected.HandleFunc("PATCH /api/v1/admin/channels/{id}", server.adminUpdateChannel)
	protected.HandleFunc("DELETE /api/v1/admin/channels/{id}", server.adminDeleteChannel)
	protected.HandleFunc("GET /api/v1/admin/channels/{id}/users", server.adminChannelUsers)
	protected.HandleFunc("POST /api/v1/admin/channels/{id}/users", server.adminBindChannelUser)
	protected.HandleFunc("DELETE /api/v1/admin/channels/{id}/users/{userId}", server.adminUnbindChannelUser)
	protected.HandleFunc("GET /api/v1/admin/wallets", server.adminWallets)
	protected.HandleFunc("GET /api/v1/admin/orders", server.adminOrders)
	protected.HandleFunc("GET /api/v1/admin/recharges", server.adminRecharges)
	protected.HandleFunc("GET /api/v1/admin/catalog/regions", server.adminAliyunRegions)
	protected.HandleFunc("POST /api/v1/admin/catalog/regions", server.adminCreateAliyunRegion)
	protected.HandleFunc("PATCH /api/v1/admin/catalog/regions/{id}", server.adminUpdateAliyunRegion)
	protected.HandleFunc("DELETE /api/v1/admin/catalog/regions/{id}", server.adminDisableAliyunRegion)
	protected.HandleFunc("GET /api/v1/admin/catalog/zones", server.adminAliyunZones)
	protected.HandleFunc("POST /api/v1/admin/catalog/zones", server.adminCreateAliyunZone)
	protected.HandleFunc("PATCH /api/v1/admin/catalog/zones/{id}", server.adminUpdateAliyunZone)
	protected.HandleFunc("DELETE /api/v1/admin/catalog/zones/{id}", server.adminDisableAliyunZone)
	protected.HandleFunc("GET /api/v1/admin/provider-accounts", server.adminProviderAccounts)
	protected.HandleFunc("POST /api/v1/admin/provider-accounts", server.adminCreateProviderAccount)
	protected.HandleFunc("PATCH /api/v1/admin/provider-accounts/{id}", server.adminUpdateProviderAccount)
	protected.HandleFunc("DELETE /api/v1/admin/provider-accounts/{id}", server.adminDeleteProviderAccount)
	protected.HandleFunc("GET /api/v1/admin/provider-accounts/{id}/users", server.adminProviderAccountUsers)
	protected.HandleFunc("POST /api/v1/admin/provider-accounts/{id}/users", server.adminBindProviderAccountUser)
	protected.HandleFunc("DELETE /api/v1/admin/provider-accounts/{id}/users/{userId}", server.adminUnbindProviderAccountUser)
	protected.HandleFunc("GET /api/v1/admin/provider-resources", server.adminProviderResources)
	protected.HandleFunc("POST /api/v1/admin/provider-resources/{resourceType}/{resourceId}/associate", server.adminAssociateProviderResource)
	protected.HandleFunc("GET /api/v1/admin/sync/jobs", server.adminProviderSyncJobs)
	protected.HandleFunc("POST /api/v1/admin/sync/jobs", server.adminCreateProviderSyncJob)
	protected.HandleFunc("PATCH /api/v1/admin/sync/jobs/{id}", server.adminUpdateProviderSyncJob)
	protected.HandleFunc("DELETE /api/v1/admin/sync/jobs/{id}", server.adminDisableProviderSyncJob)
	protected.HandleFunc("POST /api/v1/admin/sync/jobs/{id}/run", server.adminRunProviderSyncJob)
	protected.HandleFunc("GET /api/v1/admin/sync/jobs/{id}/runs", server.adminProviderSyncRuns)
	protected.HandleFunc("GET /api/v1/admin/sync/resources", server.adminProviderSyncResources)
	mux.Handle("/api/v1/", server.authenticate(protected))

	return server.recoverPanic(server.requestID(server.logRequest(server.cors(mux))))
}

func (s *Server) live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "time": time.Now().UTC()})
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		s.logger.Error("readiness check failed", "error", err)
		writeError(w, http.StatusServiceUnavailable, "database_unavailable", "database is unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var input service.RegisterInput
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.Register(r.Context(), input)
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var input service.LoginInput
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.Login(r.Context(), input)
	respond(w, result, err, http.StatusOK)
}

func (s *Server) regions(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.Regions(r.Context())
	respond(w, result, err, http.StatusOK)
}

func (s *Server) offerings(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.Offerings(r.Context(), r.URL.Query().Get("category"), r.URL.Query().Get("region"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) models(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.Models(r.Context(), r.URL.Query().Get("type"), r.URL.Query().Get("q"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) profile(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.Profile(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) consoleState(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.ConsoleState(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) saveConsoleState(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Revision  uint64          `json:"revision"`
		Operation string          `json:"operation"`
		State     json.RawMessage `json:"state"`
	}
	if !decodeJSONLimit(w, r, &input, 2<<20) {
		return
	}
	result, err := s.service.SaveConsoleState(r.Context(), userID(r.Context()), input.Revision, input.Operation, input.State)
	respond(w, result, err, http.StatusOK)
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.Dashboard(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) wallet(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.Wallet(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) topUp(w http.ResponseWriter, r *http.Request) {
	if !s.enableDemoTopUp {
		writeError(w, http.StatusForbidden, "demo_topup_disabled", "direct wallet top-up is disabled")
		return
	}
	var input struct {
		Amount float64 `json:"amount"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.TopUp(r.Context(), userID(r.Context()), input.Amount, r.Header.Get("Idempotency-Key"))
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) walletTransactions(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	result, err := s.service.WalletTransactions(r.Context(), userID(r.Context()), limit)
	respond(w, result, err, http.StatusOK)
}

func (s *Server) resourceGroups(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.ResourceGroups(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) orders(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.Orders(r.Context(), userID(r.Context()), r.URL.Query().Get("status"), r.URL.Query().Get("q"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) order(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.Order(r.Context(), userID(r.Context()), r.PathValue("id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	var input service.CreateInstancesInput
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CreateOrder(r.Context(), userID(r.Context()), input, r.Header.Get("Idempotency-Key"))
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) payOrder(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.PayOrder(r.Context(), userID(r.Context()), r.PathValue("id"), r.Header.Get("Idempotency-Key"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) instances(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.Instances(r.Context(), userID(r.Context()), r.URL.Query().Get("status"), r.URL.Query().Get("q"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) createInstances(w http.ResponseWriter, r *http.Request) {
	var input service.CreateInstancesInput
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CreateInstances(r.Context(), userID(r.Context()), input, r.Header.Get("Idempotency-Key"))
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) updateInstance(w http.ResponseWriter, r *http.Request) {
	var input service.UpdateInstanceInput
	if !decodeJSON(w, r, &input) {
		return
	}
	err := s.service.UpdateInstance(r.Context(), userID(r.Context()), r.PathValue("id"), input)
	respondEmpty(w, err)
}

func (s *Server) deleteInstance(w http.ResponseWriter, r *http.Request) {
	respondEmpty(w, s.service.DeleteInstance(r.Context(), userID(r.Context()), r.PathValue("id")))
}

func (s *Server) instanceAction(w http.ResponseWriter, r *http.Request) {
	err := s.service.InstanceAction(r.Context(), userID(r.Context()), r.PathValue("id"), r.PathValue("action"))
	respondEmpty(w, err)
}

func (s *Server) resetInstancePassword(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	respondEmpty(w, s.service.ResetInstancePassword(r.Context(), userID(r.Context()), r.PathValue("id"), input.Password))
}

func (s *Server) apiKeys(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.APIKeys(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudVPCs(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.CloudVPCs(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudCreateVPC(w http.ResponseWriter, r *http.Request) {
	var input provider.CreateVPCRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Token = cloudToken(r, input.Token)
	result, err := s.service.CloudCreateVPC(r.Context(), userID(r.Context()), input)
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) cloudDeleteVPC(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.CloudDeleteVPC(r.Context(), userID(r.Context()), r.PathValue("id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudSubnets(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.CloudSubnets(r.Context(), userID(r.Context()), r.PathValue("id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudCreateSubnet(w http.ResponseWriter, r *http.Request) {
	var input provider.CreateSubnetRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Token = cloudToken(r, input.Token)
	result, err := s.service.CloudCreateSubnet(r.Context(), userID(r.Context()), input)
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) cloudDeleteSubnet(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.CloudDeleteSubnet(r.Context(), userID(r.Context()), r.PathValue("id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudAllocateEIP(w http.ResponseWriter, r *http.Request) {
	var input provider.AllocateEIPRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Token = cloudToken(r, input.Token)
	result, err := s.service.CloudAllocateEIP(r.Context(), userID(r.Context()), input)
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) cloudEIPs(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.CloudEIPs(r.Context(), userID(r.Context()))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudReleaseEIP(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.CloudReleaseEIP(r.Context(), userID(r.Context()), r.PathValue("id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudAssociateEIP(w http.ResponseWriter, r *http.Request) {
	var input struct {
		InstanceID string `json:"instance_id"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CloudAssociateEIP(r.Context(), userID(r.Context()), r.PathValue("id"), input.InstanceID)
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudUnassociateEIP(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.CloudUnassociateEIP(r.Context(), userID(r.Context()), r.PathValue("id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudDisks(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.CloudDisks(r.Context(), userID(r.Context()), r.URL.Query().Get("instance_id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudCreateDisk(w http.ResponseWriter, r *http.Request) {
	var input provider.CreateDiskRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Token = cloudToken(r, input.Token)
	result, err := s.service.CloudCreateDisk(r.Context(), userID(r.Context()), input)
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) cloudDeleteDisk(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.CloudDeleteDisk(r.Context(), userID(r.Context()), r.PathValue("id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudAttachDisk(w http.ResponseWriter, r *http.Request) {
	var input struct {
		InstanceID string `json:"instance_id"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CloudAttachDisk(r.Context(), userID(r.Context()), r.PathValue("id"), input.InstanceID)
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudDetachDisk(w http.ResponseWriter, r *http.Request) {
	var input struct {
		InstanceID string `json:"instance_id"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CloudDetachDisk(r.Context(), userID(r.Context()), r.PathValue("id"), input.InstanceID)
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudSecurityGroups(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.CloudSecurityGroups(r.Context(), userID(r.Context()), r.URL.Query().Get("vpc_id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudCreateSecurityGroup(w http.ResponseWriter, r *http.Request) {
	var input provider.CreateSecurityGroupRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Token = cloudToken(r, input.Token)
	result, err := s.service.CloudCreateSecurityGroup(r.Context(), userID(r.Context()), input)
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) cloudDeleteSecurityGroup(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.CloudDeleteSecurityGroup(r.Context(), userID(r.Context()), r.PathValue("id"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudAuthorizeSecurityGroup(w http.ResponseWriter, r *http.Request) {
	var input provider.SecurityRuleRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Token = cloudToken(r, input.Token)
	result, err := s.service.CloudAuthorizeSecurityGroup(r.Context(), userID(r.Context()), r.PathValue("id"), input)
	respond(w, result, err, http.StatusOK)
}

func (s *Server) cloudRevokeSecurityGroup(w http.ResponseWriter, r *http.Request) {
	var input provider.SecurityRuleRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CloudRevokeSecurityGroup(r.Context(), userID(r.Context()), r.PathValue("id"), input)
	respond(w, result, err, http.StatusOK)
}

func cloudToken(r *http.Request, bodyToken string) string {
	if headerToken := strings.TrimSpace(r.Header.Get("Idempotency-Key")); headerToken != "" {
		return headerToken
	}
	return strings.TrimSpace(bodyToken)
}

func (s *Server) cloudResources(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.CloudResources(r.Context(), userID(r.Context()), r.URL.Query().Get("type"))
	respond(w, result, err, http.StatusOK)
}

func (s *Server) createAPIKey(w http.ResponseWriter, r *http.Request) {
	var input service.CreateAPIKeyInput
	if !decodeJSON(w, r, &input) {
		return
	}
	result, err := s.service.CreateAPIKey(r.Context(), userID(r.Context()), input)
	respond(w, result, err, http.StatusCreated)
}

func (s *Server) updateAPIKey(w http.ResponseWriter, r *http.Request) {
	var input service.UpdateAPIKeyInput
	if !decodeJSON(w, r, &input) {
		return
	}
	err := s.service.UpdateAPIKey(r.Context(), userID(r.Context()), r.PathValue("id"), input)
	respondEmpty(w, err)
}

func (s *Server) revokeAPIKey(w http.ResponseWriter, r *http.Request) {
	respondEmpty(w, s.service.RevokeAPIKey(r.Context(), userID(r.Context()), r.PathValue("id")))
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	return decodeJSONLimit(w, r, target, 1<<20)
}

func decodeJSONLimit(w http.ResponseWriter, r *http.Request, target any, limit int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must contain one JSON object")
		return false
	}
	return true
}

func respond(w http.ResponseWriter, data any, err error, status int) {
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSONStatus(w, status, map[string]any{"data": data})
}

func respondEmpty(w http.ResponseWriter, err error) {
	if err != nil {
		respondError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func respondError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input", err.Error())
	case errors.Is(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized", err.Error())
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", err.Error())
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, domain.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", err.Error())
	case errors.Is(err, domain.ErrInsufficientFunds):
		writeError(w, http.StatusUnprocessableEntity, "insufficient_funds", err.Error())
	case errors.Is(err, domain.ErrOutOfStock):
		writeError(w, http.StatusUnprocessableEntity, "out_of_stock", err.Error())
	case errors.Is(err, domain.ErrProviderUnavailable):
		writeError(w, http.StatusServiceUnavailable, "provider_unavailable", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal_error", "an internal error occurred")
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	writeJSONStatus(w, status, map[string]any{"data": data})
}

func writeJSONStatus(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSONStatus(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

type contextKey string

const (
	userIDKey    contextKey = "user_id"
	requestIDKey contextKey = "request_id"
)

func userID(ctx context.Context) uint64 {
	value, _ := ctx.Value(userIDKey).(uint64)
	return value
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "unauthorized", "a bearer token is required")
			return
		}
		id, err := s.service.ParseAccessToken(strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized", "the access token is invalid or expired")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey, id)))
	})
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if _, allowed := s.allowedOrigins[origin]; origin != "" && allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key, X-Request-ID")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			if _, allowed := s.allowedOrigins[origin]; !allowed {
				writeError(w, http.StatusForbidden, "origin_not_allowed", "origin is not allowed")
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSpace(r.Header.Get("X-Request-ID"))
		if id == "" || len(id) > 100 {
			id = fmt.Sprintf("req-%d", time.Now().UTC().UnixNano())
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

type responseRecorder struct {
	http.ResponseWriter
	status int
}

func (r *responseRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (s *Server) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		s.logger.Info("http request", "method", r.Method, "path", r.URL.Path, "status", recorder.status,
			"duration_ms", time.Since(start).Milliseconds(), "request_id", r.Context().Value(requestIDKey))
	})
}

func (s *Server) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				s.logger.Error("panic recovered", "value", recovered, "stack", string(debug.Stack()))
				writeError(w, http.StatusInternalServerError, "internal_error", "an internal error occurred")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
