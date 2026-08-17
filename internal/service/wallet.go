package service

import (
	"context"
	"strings"

	"hexbit-back/internal/domain"
)

func (s *Service) Wallet(ctx context.Context, userID uint64) (domain.Wallet, error) {
	return s.store.Wallet(ctx, userID)
}

func (s *Service) TopUp(ctx context.Context, userID uint64, amount float64, idempotencyKey string) (domain.Wallet, error) {
	if amount <= 0 || amount > 1000000 || strings.TrimSpace(idempotencyKey) == "" {
		return domain.Wallet{}, domain.ErrInvalidInput
	}
	return s.store.TopUp(ctx, userID, randomID("txn"), strings.TrimSpace(idempotencyKey), amount)
}

func (s *Service) WalletTransactions(ctx context.Context, userID uint64, limit int) ([]domain.WalletTransaction, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return s.store.WalletTransactions(ctx, userID, limit)
}
