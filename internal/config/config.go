package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	KeySecretKey      = "secret-key"
	KeyAPIBase        = "api-base"
	KeyDefaultEnv     = "default-env"
	KeyDefaultProject = "default-project"
	KeyWorkspace      = "workspace"

	DefaultAPIBase = "https://api.authn.sh"
	fileMode       = 0o600
	dirMode        = 0o700
)

var ErrUnknownKey = errors.New("unknown config key")

type Config struct {
	SecretKey      string `json:"secret_key,omitempty"`
	APIBase        string `json:"api_base,omitempty"`
	DefaultEnv     string `json:"default_env,omitempty"`
	DefaultProject string `json:"default_project,omitempty"`
	Workspace      string `json:"workspace,omitempty"`

	path string `json:"-"`
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "authn", "config.json"), nil
}

func resolvePath(override string) (string, error) {
	if override != "" {
		return override, nil
	}
	return DefaultPath()
}

func Load(path string) (*Config, error) {
	p, err := resolvePath(path)
	if err != nil {
		return nil, err
	}
	cfg := &Config{path: p}
	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return cfg, nil
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", p, err)
	}
	cfg.path = p
	return cfg, nil
}

func (c *Config) Path() string { return c.path }

func (c *Config) APIBaseURL() string {
	if c.APIBase != "" {
		return c.APIBase
	}
	return DefaultAPIBase
}

func (c *Config) Save() error {
	if c.path == "" {
		p, err := DefaultPath()
		if err != nil {
			return err
		}
		c.path = p
	}
	if err := os.MkdirAll(filepath.Dir(c.path), dirMode); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := c.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), fileMode); err != nil {
		return err
	}
	return os.Rename(tmp, c.path)
}

func (c *Config) Get(key string) (string, error) {
	switch normalize(key) {
	case KeySecretKey:
		return c.SecretKey, nil
	case KeyAPIBase:
		return c.APIBase, nil
	case KeyDefaultEnv:
		return c.DefaultEnv, nil
	case KeyDefaultProject:
		return c.DefaultProject, nil
	case KeyWorkspace:
		return c.Workspace, nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnknownKey, key)
	}
}

func (c *Config) Set(key, value string) error {
	switch normalize(key) {
	case KeySecretKey:
		c.SecretKey = value
	case KeyAPIBase:
		c.APIBase = value
	case KeyDefaultEnv:
		c.DefaultEnv = value
	case KeyDefaultProject:
		c.DefaultProject = value
	case KeyWorkspace:
		c.Workspace = value
	default:
		return fmt.Errorf("%w: %s", ErrUnknownKey, key)
	}
	return nil
}

func (c *Config) Unset(key string) error {
	return c.Set(key, "")
}

func (c *Config) AsMap() map[string]string {
	return map[string]string{
		KeySecretKey:      mask(c.SecretKey),
		KeyAPIBase:        c.APIBase,
		KeyDefaultEnv:     c.DefaultEnv,
		KeyDefaultProject: c.DefaultProject,
		KeyWorkspace:      c.Workspace,
	}
}

func Keys() []string {
	out := []string{KeySecretKey, KeyAPIBase, KeyDefaultEnv, KeyDefaultProject, KeyWorkspace}
	sort.Strings(out)
	return out
}

func normalize(key string) string {
	return strings.ToLower(strings.TrimSpace(key))
}

// mask returns a non-revealing form of a secret for display.
// Keeps the "sk_test_" / "sk_live_" prefix so users can sanity-check
// which environment they are pointed at.
func mask(secret string) string {
	if secret == "" {
		return ""
	}
	idx := strings.LastIndex(secret, "_")
	if idx < 0 || idx == len(secret)-1 {
		return strings.Repeat("•", len(secret))
	}
	return secret[:idx+1] + strings.Repeat("•", len(secret)-idx-1)
}

func KeyPrefix(secret string) string { return mask(secret) }
