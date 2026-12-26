// Package config stores CLI profiles in a JSON file readable only by the
// current user.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
)

// DefaultProfile is used when no profile is selected.
const DefaultProfile = "default"

// Auth types stored in a profile.
const (
	AuthPAT = "pat"
	AuthJWT = "jwt"
)

// Profile is one saved account.
type Profile struct {
	// APIURL is the User API base URL used when the profile was created.
	APIURL string `json:"api_url,omitempty"`
	// AuthType is "pat" (personal access token) or "jwt" (email+password).
	AuthType     string `json:"auth_type,omitempty"`
	Token        string `json:"token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	// Display fields cached from GET /details (never secrets).
	ClientID string `json:"client_id,omitempty"`
	Email    string `json:"email,omitempty"`
}

// Config is the whole config file.
type Config struct {
	CurrentProfile string              `json:"current_profile,omitempty"`
	Profiles       map[string]*Profile `json:"profiles"`

	path string
}

// Dir returns the configuration directory. HITECHCLOUD_CONFIG_DIR overrides
// it; otherwise $XDG_CONFIG_HOME/hitechcloud or ~/.config/hitechcloud
// (%APPDATA%\hitechcloud on Windows).
func Dir() (string, error) {
	if d := os.Getenv("HITECHCLOUD_CONFIG_DIR"); d != "" {
		return d, nil
	}
	if runtime.GOOS == "windows" {
		if d := os.Getenv("APPDATA"); d != "" {
			return filepath.Join(d, "hitechcloud"), nil
		}
	}
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return filepath.Join(d, "hitechcloud"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot find home directory: %w", err)
	}
	return filepath.Join(home, ".config", "hitechcloud"), nil
}

// Path returns the config file path.
func Path() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.json"), nil
}

// Load reads the config file; a missing file yields an empty config.
func Load() (*Config, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	return LoadFile(p)
}

// LoadFile reads a specific config file.
func LoadFile(p string) (*Config, error) {
	c := &Config{Profiles: map[string]*Profile{}, path: p}
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	if err := json.Unmarshal(data, c); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", p, err)
	}
	if c.Profiles == nil {
		c.Profiles = map[string]*Profile{}
	}
	return c, nil
}

// File returns the path this config is saved to.
func (c *Config) File() string { return c.path }

// Save writes the config atomically with mode 0600 (directory 0700).
func (c *Config) Save() error {
	if c.path == "" {
		p, err := Path()
		if err != nil {
			return err
		}
		c.path = p
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(c.path), ".config-*.json")
	if err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(0o600); err != nil && runtime.GOOS != "windows" {
		_ = tmp.Close()
		return fmt.Errorf("chmod config: %w", err)
	}
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	if err := os.Rename(tmpName, c.path); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// ProfileName resolves the profile to use: explicit name, then
// HITECHCLOUD_PROFILE, then the current profile, then "default".
func (c *Config) ProfileName(explicit string) string {
	if explicit != "" {
		return explicit
	}
	if p := os.Getenv("HITECHCLOUD_PROFILE"); p != "" {
		return p
	}
	if c.CurrentProfile != "" {
		return c.CurrentProfile
	}
	return DefaultProfile
}

// Get returns a profile or nil.
func (c *Config) Get(name string) *Profile {
	return c.Profiles[name]
}

// Set stores a profile and makes it current.
func (c *Config) Set(name string, p *Profile) {
	c.Profiles[name] = p
	c.CurrentProfile = name
}

// Delete removes a profile. It reports whether the profile existed.
func (c *Config) Delete(name string) bool {
	if _, ok := c.Profiles[name]; !ok {
		return false
	}
	delete(c.Profiles, name)
	if c.CurrentProfile == name {
		c.CurrentProfile = ""
		names := c.Names()
		if len(names) > 0 {
			c.CurrentProfile = names[0]
		}
	}
	return true
}

// Names returns sorted profile names.
func (c *Config) Names() []string {
	out := make([]string, 0, len(c.Profiles))
	for k := range c.Profiles {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
