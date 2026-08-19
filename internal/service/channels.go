package service

import (
	"context"
	"regexp"
	"strings"

	"hexbit-back/internal/domain"
	"hexbit-back/internal/store"
)

var channelCodePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,63}$`)

type AdminChannelInput struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func channelInput(input AdminChannelInput, creating bool) (store.ChannelInput, error) {
	result := store.ChannelInput{Code: strings.ToLower(strings.TrimSpace(input.Code)), Name: strings.TrimSpace(input.Name), Description: strings.TrimSpace(input.Description), Status: input.Status}
	if (creating && !channelCodePattern.MatchString(result.Code)) || result.Name == "" || len([]rune(result.Name)) > 100 || len([]rune(result.Description)) > 255 || (result.Status != "" && result.Status != "active" && result.Status != "disabled") {
		return store.ChannelInput{}, domain.ErrInvalidInput
	}
	return result, nil
}

func (s *Service) AdminChannels(ctx context.Context, userID uint64) ([]store.Channel, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.Channels(ctx)
}
func (s *Service) CreateAdminChannel(ctx context.Context, userID uint64, input AdminChannelInput) (store.Channel, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return store.Channel{}, err
	}
	value, err := channelInput(input, true)
	if err != nil {
		return store.Channel{}, err
	}
	return s.store.CreateChannel(ctx, value, userID)
}
func (s *Service) UpdateAdminChannel(ctx context.Context, userID uint64, publicID string, input AdminChannelInput) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	value, err := channelInput(input, false)
	if err != nil {
		return err
	}
	if strings.TrimSpace(publicID) == "" {
		return domain.ErrInvalidInput
	}
	return s.store.UpdateChannel(ctx, publicID, value)
}
func (s *Service) DeleteAdminChannel(ctx context.Context, userID uint64, publicID string) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	return s.store.DeleteChannel(ctx, publicID)
}
func (s *Service) AdminChannelUsers(ctx context.Context, userID uint64, publicID string) ([]store.ChannelUser, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.ChannelUsers(ctx, publicID)
}
func (s *Service) AssignAdminChannelUser(ctx context.Context, userID uint64, channelID, targetUserID string) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	if strings.TrimSpace(channelID) == "" || strings.TrimSpace(targetUserID) == "" {
		return domain.ErrInvalidInput
	}
	return s.store.AssignChannelUser(ctx, channelID, targetUserID)
}
func (s *Service) UnassignAdminChannelUser(ctx context.Context, userID uint64, channelID, targetUserID string) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	return s.store.UnassignChannelUser(ctx, channelID, targetUserID)
}
