package service

import (
	"context"
	"regexp"
	"strings"

	"hexbit-back/internal/domain"
	"hexbit-back/internal/store"
)

var catalogCodePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,99}$`)

type AliyunRegionInput struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Status string `json:"status"`
}
type AliyunZoneInput struct {
	RegionID string `json:"region_id"`
	ZoneCode string `json:"zone_code"`
	Name     string `json:"name"`
	Status   string `json:"status"`
}

func validateCatalogText(code, name string) bool {
	return catalogCodePattern.MatchString(strings.TrimSpace(code)) && strings.TrimSpace(name) != "" && len([]rune(name)) <= 100
}

func (s *Service) AliyunRegions(ctx context.Context, userID uint64) ([]store.AliyunRegion, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.AliyunRegions(ctx)
}
func (s *Service) CreateAliyunRegion(ctx context.Context, userID uint64, input AliyunRegionInput) (store.AliyunRegion, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return store.AliyunRegion{}, err
	}
	input.Code = strings.TrimSpace(input.Code)
	input.Name = strings.TrimSpace(input.Name)
	if !validateCatalogText(input.Code, input.Name) {
		return store.AliyunRegion{}, domain.ErrInvalidInput
	}
	return s.store.CreateAliyunRegion(ctx, store.AliyunRegionInput{Code: input.Code, Name: input.Name, Status: input.Status}, userID)
}
func (s *Service) UpdateAliyunRegion(ctx context.Context, userID uint64, publicID string, input AliyunRegionInput) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	input.Code = strings.TrimSpace(input.Code)
	input.Name = strings.TrimSpace(input.Name)
	if !validateCatalogText(input.Code, input.Name) {
		return domain.ErrInvalidInput
	}
	return s.store.UpdateAliyunRegion(ctx, publicID, store.AliyunRegionInput{Code: input.Code, Name: input.Name, Status: input.Status})
}
func (s *Service) DisableAliyunRegion(ctx context.Context, userID uint64, publicID string) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	return s.store.DisableAliyunRegion(ctx, publicID)
}

func (s *Service) AliyunZones(ctx context.Context, userID uint64, regionID string) ([]store.AliyunZone, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.AliyunZones(ctx, strings.TrimSpace(regionID))
}
func (s *Service) CreateAliyunZone(ctx context.Context, userID uint64, input AliyunZoneInput) (store.AliyunZone, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return store.AliyunZone{}, err
	}
	input.RegionID = strings.TrimSpace(input.RegionID)
	input.ZoneCode = strings.TrimSpace(input.ZoneCode)
	input.Name = strings.TrimSpace(input.Name)
	if input.RegionID == "" || !validateCatalogText(input.ZoneCode, input.Name) {
		return store.AliyunZone{}, domain.ErrInvalidInput
	}
	return s.store.CreateAliyunZone(ctx, store.AliyunZoneInput{RegionID: input.RegionID, ZoneCode: input.ZoneCode, Name: input.Name, Status: input.Status}, userID)
}
func (s *Service) UpdateAliyunZone(ctx context.Context, userID uint64, publicID string, input AliyunZoneInput) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	input.RegionID = strings.TrimSpace(input.RegionID)
	input.ZoneCode = strings.TrimSpace(input.ZoneCode)
	input.Name = strings.TrimSpace(input.Name)
	if input.RegionID == "" || !validateCatalogText(input.ZoneCode, input.Name) {
		return domain.ErrInvalidInput
	}
	return s.store.UpdateAliyunZone(ctx, publicID, store.AliyunZoneInput{RegionID: input.RegionID, ZoneCode: input.ZoneCode, Name: input.Name, Status: input.Status})
}
func (s *Service) DisableAliyunZone(ctx context.Context, userID uint64, publicID string) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	return s.store.DisableAliyunZone(ctx, publicID)
}
