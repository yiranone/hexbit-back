package service

import (
	"context"
	"strings"

	"hexbit-back/internal/domain"
)

func (s *Service) Regions(ctx context.Context) ([]domain.Region, error) {
	return s.store.Regions(ctx)
}

func (s *Service) Offerings(ctx context.Context, category, region string) ([]domain.Offering, error) {
	if category != "" && category != "cpu" && category != "gpu" && category != "bare_metal" {
		return nil, domain.ErrInvalidInput
	}
	return s.store.Offerings(ctx, category, region)
}

func (s *Service) ResourceGroups(ctx context.Context, userID uint64) ([]domain.ResourceGroup, error) {
	return s.store.ResourceGroups(ctx, userID)
}

func (s *Service) Models(ctx context.Context, modelType, query string) ([]domain.Model, error) {
	return s.store.Models(ctx, strings.TrimSpace(modelType), strings.TrimSpace(query))
}
