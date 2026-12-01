package chain

import "testing"

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.ChainID != "tevrion-1" {
		t.Errorf("wrong ChainID: %s", cfg.ChainID)
	}

	if cfg.Name != "TEVRION" {
		t.Errorf("wrong network name: %s", cfg.Name)
	}

	if cfg.Denom != "uthq" {
		t.Errorf("wrong denomination: %s", cfg.Denom)
	}

	if cfg.Bech32Prefix != "thq" {
		t.Errorf("wrong Bech32 prefix: %s", cfg.Bech32Prefix)
	}

	if err := cfg.Validate(); err != nil {
		t.Errorf("configuration validation failed: %v", err)
	}
}
