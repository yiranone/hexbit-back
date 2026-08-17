package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"strings"
	"time"

	"hexbit-back/internal/domain"
)

type CreateAPIKeyInput struct {
	Name            string     `json:"name"`
	PermissionScope string     `json:"permission_scope"`
	MonthlyLimit    *float64   `json:"monthly_limit"`
	ExpiresAt       *time.Time `json:"expires_at"`
}

type CreatedAPIKey struct {
	domain.APIKey
	Secret string `json:"secret"`
}

func (s *Service) CreateAPIKey(ctx context.Context, userID uint64, input CreateAPIKeyInput) (CreatedAPIKey, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || len([]rune(input.Name)) > 100 || input.MonthlyLimit != nil && *input.MonthlyLimit <= 0 {
		return CreatedAPIKey{}, domain.ErrInvalidInput
	}
	if input.PermissionScope == "" {
		input.PermissionScope = "models:*"
	}
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return CreatedAPIKey{}, err
	}
	secret := "sk-hexbit-" + strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(random))
	digest := sha256.Sum256([]byte(secret))
	now := s.now().UTC()
	key := domain.APIKey{PublicID: randomID("key"), Name: input.Name, KeyPrefix: secret[:20],
		PermissionScope: input.PermissionScope, MonthlyLimit: input.MonthlyLimit, Status: "active",
		ExpiresAt: input.ExpiresAt, CreatedAt: now}
	if err := s.store.CreateAPIKey(ctx, userID, key, hex.EncodeToString(digest[:])); err != nil {
		return CreatedAPIKey{}, err
	}
	return CreatedAPIKey{APIKey: key, Secret: secret}, nil
}

type UpdateAPIKeyInput struct {
	Name            string   `json:"name"`
	PermissionScope string   `json:"permission_scope"`
	MonthlyLimit    *float64 `json:"monthly_limit"`
	Status          string   `json:"status"`
}

func (s *Service) APIKeys(ctx context.Context, userID uint64) ([]domain.APIKey, error) {
	return s.store.APIKeys(ctx, userID)
}

func (s *Service) UpdateAPIKey(ctx context.Context, userID uint64, id string, input UpdateAPIKeyInput) error {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || input.PermissionScope == "" || input.Status != "active" && input.Status != "paused" ||
		input.MonthlyLimit != nil && *input.MonthlyLimit <= 0 {
		return domain.ErrInvalidInput
	}
	return s.store.UpdateAPIKey(ctx, userID, id, input.Name, input.PermissionScope, input.Status, input.MonthlyLimit)
}

func (s *Service) RevokeAPIKey(ctx context.Context, userID uint64, id string) error {
	return s.store.RevokeAPIKey(ctx, userID, id)
}
