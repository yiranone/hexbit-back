package service

import (
	"context"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"hexbit-back/internal/domain"
	"hexbit-back/internal/store"
)

type AlibabaAccountInput struct {
	Name                   string `json:"name"`
	AccountID              string `json:"account_id"`
	RegionID               string `json:"region_id"`
	AccessKeyID            string `json:"access_key_id"`
	AccessKeySecret        string `json:"access_key_secret"`
	SecurityToken          string `json:"security_token"`
	RoleARN                string `json:"role_arn"`
	RoleSessionName        string `json:"role_session_name"`
	Endpoint               string `json:"endpoint"`
	DefaultInstanceType    string `json:"default_instance_type"`
	DefaultImageID         string `json:"default_image_id"`
	DefaultVSwitchID       string `json:"default_vswitch_id"`
	DefaultSecurityGroupID string `json:"default_security_group_id"`
	Status                 string `json:"status"`
}

type AlibabaAccountUpdateInput struct {
	Name                   string `json:"name"`
	AccountID              string `json:"account_id"`
	RegionID               string `json:"region_id"`
	AccessKeyID            string `json:"access_key_id"`
	AccessKeySecret        string `json:"access_key_secret"`
	SecurityToken          string `json:"security_token"`
	RoleARN                string `json:"role_arn"`
	RoleSessionName        string `json:"role_session_name"`
	Endpoint               string `json:"endpoint"`
	DefaultInstanceType    string `json:"default_instance_type"`
	DefaultImageID         string `json:"default_image_id"`
	DefaultVSwitchID       string `json:"default_vswitch_id"`
	DefaultSecurityGroupID string `json:"default_security_group_id"`
	Status                 string `json:"status"`
}

func (s *Service) requireSystemAdmin(ctx context.Context, userID uint64) error {
	user, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Role != "admin" {
		return domain.ErrForbidden
	}
	return nil
}

func accountInput(input AlibabaAccountInput) (store.AccountInput, error) {
	result := store.AccountInput{
		Name: strings.TrimSpace(input.Name), AccountID: strings.TrimSpace(input.AccountID), RegionID: strings.TrimSpace(input.RegionID),
		AccessKeyID: strings.TrimSpace(input.AccessKeyID), AccessKeySecret: input.AccessKeySecret, SecurityToken: input.SecurityToken,
		RoleARN: strings.TrimSpace(input.RoleARN), RoleSessionName: strings.TrimSpace(input.RoleSessionName), Endpoint: strings.TrimSpace(input.Endpoint),
		DefaultInstanceType: strings.TrimSpace(input.DefaultInstanceType), DefaultImageID: strings.TrimSpace(input.DefaultImageID),
		DefaultVSwitchID: strings.TrimSpace(input.DefaultVSwitchID), DefaultSecurityGroupID: strings.TrimSpace(input.DefaultSecurityGroupID), Status: input.Status,
	}
	if result.Name == "" || len([]rune(result.Name)) > 100 || result.RegionID == "" || len(result.RegionID) > 64 {
		return store.AccountInput{}, domain.ErrInvalidInput
	}
	return result, nil
}

func (s *Service) ProviderAccounts(ctx context.Context, userID uint64) ([]store.ProviderAccount, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.ProviderAccounts(ctx)
}

func (s *Service) CreateProviderAccount(ctx context.Context, userID uint64, input AlibabaAccountInput) (store.ProviderAccount, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return store.ProviderAccount{}, err
	}
	account, err := accountInput(input)
	if err != nil {
		return store.ProviderAccount{}, err
	}
	if valid, err := s.store.ActiveAliyunRegion(ctx, account.RegionID); err != nil {
		return store.ProviderAccount{}, err
	} else if !valid {
		return store.ProviderAccount{}, domain.ErrInvalidInput
	}
	if account.AccessKeyID == "" || strings.TrimSpace(account.AccessKeySecret) == "" {
		return store.ProviderAccount{}, domain.ErrInvalidInput
	}
	return s.store.CreateProviderAccount(ctx, account, userID)
}

func (s *Service) UpdateProviderAccount(ctx context.Context, userID uint64, publicID string, input AlibabaAccountUpdateInput) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	if strings.TrimSpace(publicID) == "" {
		return domain.ErrInvalidInput
	}
	account, err := accountInput(AlibabaAccountInput(input))
	if err != nil {
		return err
	}
	if valid, err := s.store.ActiveAliyunRegion(ctx, account.RegionID); err != nil {
		return err
	} else if !valid {
		return domain.ErrInvalidInput
	}
	return s.store.UpdateProviderAccount(ctx, publicID, account)
}

func (s *Service) DeleteProviderAccount(ctx context.Context, userID uint64, publicID string) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	return s.store.DeleteProviderAccount(ctx, publicID)
}

func (s *Service) ProviderAccountUsers(ctx context.Context, userID uint64, publicID string) ([]store.ProviderAccountUser, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.ProviderAccountUsers(ctx, publicID)
}

func (s *Service) BindProviderAccountUser(ctx context.Context, userID uint64, accountID, targetUserID string, isDefault bool) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	return s.store.BindProviderAccountUser(ctx, accountID, strings.TrimSpace(targetUserID), isDefault)
}

func (s *Service) UnbindProviderAccountUser(ctx context.Context, userID uint64, accountID, targetUserID string) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	return s.store.UnbindProviderAccountUser(ctx, accountID, strings.TrimSpace(targetUserID))
}

func (s *Service) AdminUsers(ctx context.Context, userID uint64) ([]domain.User, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.AdminUsers(ctx)
}

type AdminCreateUserInput struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

type AdminUpdateUserInput struct {
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
	Role        string `json:"role"`
	Status      string `json:"status"`
}

func validateAdminUserRole(role string) bool { return role == "member" || role == "viewer" }

func (s *Service) CreateAdminUser(ctx context.Context, userID uint64, input AdminCreateUserInput) (domain.User, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return domain.User{}, err
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(input.Password) < 8 || len(input.Password) > 72 || strings.TrimSpace(input.DisplayName) == "" || !validateAdminUserRole(input.Role) {
		return domain.User{}, domain.ErrInvalidInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, err
	}
	return s.store.CreateUser(ctx, domain.User{PublicID: randomID("usr"), Email: email, PasswordHash: string(hash), DisplayName: strings.TrimSpace(input.DisplayName), Role: input.Role, Status: "active"})
}

func (s *Service) UpdateAdminUser(ctx context.Context, userID uint64, publicID string, input AdminUpdateUserInput) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	if strings.TrimSpace(publicID) == "" || strings.TrimSpace(input.DisplayName) == "" || !validateAdminUserRole(input.Role) || (input.Status != "active" && input.Status != "disabled") {
		return domain.ErrInvalidInput
	}
	var hash string
	if strings.TrimSpace(input.Password) != "" {
		if len(input.Password) < 8 || len(input.Password) > 72 {
			return domain.ErrInvalidInput
		}
		encoded, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		hash = string(encoded)
	}
	return s.store.UpdateAdminUser(ctx, publicID, store.AdminUserUpdate{DisplayName: strings.TrimSpace(input.DisplayName), Role: input.Role, Status: input.Status, PasswordHash: hash})
}

func (s *Service) DisableAdminUser(ctx context.Context, userID uint64, publicID string) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	if publicID == "" {
		return domain.ErrInvalidInput
	}
	return s.store.DisableAdminUser(ctx, publicID)
}

func (s *Service) AdminProviderResources(ctx context.Context, userID uint64, resourceType string) ([]store.AdminProviderResource, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.AdminProviderResources(ctx, resourceType)
}

func (s *Service) AdminWallets(ctx context.Context, userID uint64, query string) ([]store.AdminWallet, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.AdminWallets(ctx, strings.TrimSpace(query))
}

func (s *Service) AdminOrders(ctx context.Context, userID uint64, status, query string) ([]store.AdminOrder, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	valid := map[string]bool{"": true, "pending_payment": true, "processing": true, "successful": true, "payment_failed": true, "creation_failed": true, "cancelled": true}
	if !valid[status] {
		return nil, domain.ErrInvalidInput
	}
	return s.store.AdminOrders(ctx, status, strings.TrimSpace(query))
}

func (s *Service) AdminRecharges(ctx context.Context, userID uint64, query string) ([]store.AdminRecharge, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.AdminRecharges(ctx, strings.TrimSpace(query))
}

func (s *Service) AssociateProviderResource(ctx context.Context, userID uint64, resourceType, publicID, accountID string) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	if strings.TrimSpace(resourceType) == "" || strings.TrimSpace(publicID) == "" {
		return domain.ErrInvalidInput
	}
	return s.store.AssociateProviderResource(ctx, resourceType, publicID, accountID)
}
