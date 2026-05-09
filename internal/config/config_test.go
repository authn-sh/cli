package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoadMissingReturnsEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.SecretKey != "" || cfg.APIBase != "" {
		t.Fatalf("expected empty config, got %+v", cfg)
	}
}

func TestSetGetUnsetRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := cfg.Set("secret-key", "sk_test_abcdef"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if err := cfg.Set("default-env", "env_123"); err != nil {
		t.Fatalf("Set default-env: %v", err)
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if runtime.GOOS != "windows" {
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Fatalf("expected mode 0600, got %o", mode)
		}
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	got, _ := loaded.Get("secret-key")
	if got != "sk_test_abcdef" {
		t.Fatalf("secret-key roundtrip: got %q", got)
	}
	got, _ = loaded.Get("default-env")
	if got != "env_123" {
		t.Fatalf("default-env roundtrip: got %q", got)
	}
	if err := loaded.Unset("secret-key"); err != nil {
		t.Fatalf("Unset: %v", err)
	}
	if loaded.SecretKey != "" {
		t.Fatalf("expected unset, got %q", loaded.SecretKey)
	}
}

func TestUnknownKeyRejected(t *testing.T) {
	cfg := &Config{}
	if err := cfg.Set("not-a-real-key", "x"); err == nil {
		t.Fatalf("expected error for unknown key")
	}
	if _, err := cfg.Get("nope"); err == nil {
		t.Fatalf("expected error for unknown key")
	}
}

func TestKeyPrefixMasksSecret(t *testing.T) {
	got := KeyPrefix("sk_test_abcdef123456")
	if got == "" || got == "sk_test_abcdef123456" {
		t.Fatalf("KeyPrefix should mask but preserve prefix; got %q", got)
	}
	if got[:8] != "sk_test_" {
		t.Fatalf("KeyPrefix lost prefix; got %q", got)
	}
}
