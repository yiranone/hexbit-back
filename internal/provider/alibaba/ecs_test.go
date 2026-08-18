package alibaba

import (
	"testing"

	"hexbit-back/internal/config"
)

func TestNewRejectsDisabledProvider(t *testing.T) {
	if _, err := New(config.AlibabaConfig{}); err == nil {
		t.Fatal("New() expected disabled provider error")
	}
}

func TestNewRequiresRegionWhenEnabled(t *testing.T) {
	if _, err := New(config.AlibabaConfig{Enabled: true}); err == nil {
		t.Fatal("New() expected missing region error")
	}
}
