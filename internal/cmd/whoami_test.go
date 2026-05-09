package cmd

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/authn-sh/cli/internal/config"
)

func TestWhoamiJSON(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")

	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	for k, v := range map[string]string{
		"secret-key":      "sk_test_abcdef123456",
		"workspace":       "acme",
		"default-env":     "env_abc",
		"default-project": "prj_xyz",
		"api-base":        "http://127.0.0.1:8080",
	} {
		if err := cfg.Set(k, v); err != nil {
			t.Fatalf("set %s: %v", k, err)
		}
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}

	root := NewRoot()
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{"--config", cfgPath, "--output", "json", "whoami"})
	if err := root.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}

	var out map[string]string
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("not json: %v: %s", err, buf.String())
	}
	if out["workspace"] != "acme" {
		t.Fatalf("workspace: %v", out)
	}
	if out["environment"] != "env_abc" {
		t.Fatalf("environment: %v", out)
	}
	if out["project"] != "prj_xyz" {
		t.Fatalf("project: %v", out)
	}
	if out["api_base"] != "http://127.0.0.1:8080" {
		t.Fatalf("api_base: %v", out)
	}
	if out["secret_key"] == "sk_test_abcdef123456" || out["secret_key"] == "" {
		t.Fatalf("secret_key not masked: %v", out)
	}
}
