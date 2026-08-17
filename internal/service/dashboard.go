package service

import (
	"context"

	"hexbit-back/internal/domain"
)

func (s *Service) Dashboard(ctx context.Context, userID uint64) (domain.Dashboard, error) {
	return s.store.Dashboard(ctx, userID)
}
