package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/authn-sh/cli/internal/config"
)

func TestProjectsListAgainstMockServer(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/projects" {
			http.NotFound(w, r)
			return
		}
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer sk_test_") {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]string{
				{"id": "prj_1", "name": "Acme", "slug": "acme"},
			},
		})
	}))
	defer srv.Close()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	cfg, _ := config.Load(cfgPath)
	_ = cfg.Set("secret-key", "sk_test_xyz")
	_ = cfg.Set("api-base", srv.URL)
	if err := cfg.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}

	root := NewRoot()
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{"--config", cfgPath, "--output", "json", "projects", "list"})
	if err := root.Execute(); err != nil {
		t.Fatalf("execute: %v: %s", err, buf.String())
	}
	var out []map[string]string
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("not json: %v: %s", err, buf.String())
	}
	if len(out) != 1 || out[0]["id"] != "prj_1" {
		t.Fatalf("unexpected: %v", out)
	}
}

func TestVersionCommand(t *testing.T) {
	root := NewRoot()
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{"version"})
	if err := root.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.Contains(buf.String(), "authn ") {
		t.Fatalf("unexpected version output: %q", buf.String())
	}
}
