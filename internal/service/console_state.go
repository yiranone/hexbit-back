package service

import (
	"context"
	"encoding/json"
	"strings"

	"hexbit-back/internal/domain"
)

func (s *Service) ConsoleState(ctx context.Context, userID uint64) (domain.ConsoleState, error) {
	return s.store.ConsoleState(ctx, userID)
}

func (s *Service) SaveConsoleState(ctx context.Context, userID, revision uint64, operation string, state json.RawMessage) (domain.ConsoleState, error) {
	if len(state) == 0 || len(state) > 2<<20 || !json.Valid(state) {
		return domain.ConsoleState{}, domain.ErrInvalidInput
	}
	operation = strings.TrimSpace(operation)
	if operation == "" {
		operation = "console_state_update"
	}
	if len([]rune(operation)) > 200 {
		return domain.ConsoleState{}, domain.ErrInvalidInput
	}
	var header struct {
		Version uint64 `json:"version"`
	}
	if err := json.Unmarshal(state, &header); err != nil || header.Version == 0 {
		return domain.ConsoleState{}, domain.ErrInvalidInput
	}
	return s.store.SaveConsoleState(ctx, userID, revision, operation, state)
}
