package unit

import (
	"testing"

	"github.com/mibrahimzia/bitnet-runner/internal/engine"
	"github.com/mibrahimzia/bitnet-runner/internal/models"
)

func TestDefaultEngineConfig(t *testing.T) {
	cfg := engine.DefaultConfig()
	if cfg.Temperature <= 0 || cfg.MaxTokens <= 0 || cfg.Threads <= 0 {
		t.Fatalf("unexpected default config: %+v", cfg)
	}
}

func TestModelManagerListDoesNotPanic(t *testing.T) {
	mgr := models.NewManager()
	if _, err := mgr.List(); err != nil {
		t.Fatalf("expected List() to succeed or create models dir, got: %v", err)
	}
}
