package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"hexbit-back/internal/domain"
)

func TestAccessTokenRoundTrip(t *testing.T) {
	service := New(nil, "01234567890123456789012345678901", "hexbit-test", time.Hour)

	result, err := service.authResult(domain.User{ID: 42, PublicID: "usr_test", Status: "active"})
	if err != nil {
		t.Fatalf("authResult() error = %v", err)
	}
	userID, err := service.ParseAccessToken(result.AccessToken)
	if err != nil {
		t.Fatalf("ParseAccessToken() error = %v", err)
	}
	if userID != 42 {
		t.Fatalf("user id = %d, want 42", userID)
	}
}

func TestRandomIDFitsDatabaseColumns(t *testing.T) {
	for _, prefix := range []string{"usr", "txn", "ins", "ord", "key"} {
		id := randomID(prefix)
		if len(id) > 40 {
			t.Fatalf("randomID(%q) length = %d, want <= 40", prefix, len(id))
		}
	}
}

func TestCreateInstancesRequiresIdempotencyKey(t *testing.T) {
	service := New(nil, "01234567890123456789012345678901", "hexbit-test", time.Hour)
	_, err := service.CreateInstances(context.Background(), 1, CreateInstancesInput{
		OfferingID: "gpu-4090", Name: "test", BillingMode: "hourly", Duration: 1, Quantity: 1,
	}, "")
	if err != domain.ErrInvalidInput {
		t.Fatalf("CreateInstances() error = %v, want %v", err, domain.ErrInvalidInput)
	}
}

func TestCreateOrderRequiresIdempotencyKey(t *testing.T) {
	service := New(nil, "01234567890123456789012345678901", "hexbit-test", time.Hour)
	_, err := service.CreateOrder(context.Background(), 1, CreateInstancesInput{
		OfferingID: "gpu-4090", Name: "test", BillingMode: "monthly", Duration: 1, Quantity: 1,
	}, "")
	if err != domain.ErrInvalidInput {
		t.Fatalf("CreateOrder() error = %v, want %v", err, domain.ErrInvalidInput)
	}
}

func TestPayOrderRequiresIdempotencyKey(t *testing.T) {
	service := New(nil, "01234567890123456789012345678901", "hexbit-test", time.Hour)
	_, err := service.PayOrder(context.Background(), 1, "ord_test", "")
	if err != domain.ErrInvalidInput {
		t.Fatalf("PayOrder() error = %v, want %v", err, domain.ErrInvalidInput)
	}
}

func TestSaveConsoleStateRejectsInvalidJSON(t *testing.T) {
	service := New(nil, "01234567890123456789012345678901", "hexbit-test", time.Hour)
	_, err := service.SaveConsoleState(context.Background(), 1, 0, "test", json.RawMessage(`{"version":`))
	if err != domain.ErrInvalidInput {
		t.Fatalf("SaveConsoleState() error = %v, want %v", err, domain.ErrInvalidInput)
	}
}

func TestSaveConsoleStateRequiresVersion(t *testing.T) {
	service := New(nil, "01234567890123456789012345678901", "hexbit-test", time.Hour)
	_, err := service.SaveConsoleState(context.Background(), 1, 0, "test", json.RawMessage(`{"instances":[]}`))
	if err != domain.ErrInvalidInput {
		t.Fatalf("SaveConsoleState() error = %v, want %v", err, domain.ErrInvalidInput)
	}
}

func TestSaveConsoleStateRejectsLongOperation(t *testing.T) {
	service := New(nil, "01234567890123456789012345678901", "hexbit-test", time.Hour)
	_, err := service.SaveConsoleState(context.Background(), 1, 0, strings.Repeat("操", 201), json.RawMessage(`{"version":4}`))
	if err != domain.ErrInvalidInput {
		t.Fatalf("SaveConsoleState() error = %v, want %v", err, domain.ErrInvalidInput)
	}
}
