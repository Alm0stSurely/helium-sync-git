// Package config manages helium-sync configuration, device identity, and paths.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/google/uuid"
	"github.com/zalando/go-keyring"
)

const (
	DefaultHeliumDir    = ".config/net.imput.helium"
	ConfigDirName       = "helium-sync"
	StateDirName        = "helium-sync"
	ConfigFileName      = "config.json"
	DeviceIDFileName    = "device_id"
	LockFileName        = "helium-sync.lock"
	DefaultSyncInterval = 15 // minutes
	KeyringService      = "helium-sync"
)

// Config represents the application configuration.
type Config struct {
	HeliumDir    string   `json:"helium_dir"`
	GitURL       string   `json:"git_url,omitempty"`
	GitBranch    string   `json:"git_branch,omitempty"`
	GitToken     string   `json:"git_token,omitempty"` // Deprecated: use Keyring
	SyncKey      string   `json:"sync_key,omitempty"`  // Deprecated: use Keyring
	SyncInterval int      `json:"sync_interval_minutes"`
	SyncProfiles []string `json:"sync_profiles,omitempty"`
	LogLevel     string   `json:"log_level"`
}

// GetGitToken retrieves the Git token from the config or keyring.
func (c *Config) GetGitToken() string {
	if c.GitToken != "" {
		return c.GitToken
	}
	token, _ := keyring.Get(KeyringService, "git_token")
	return token
}

// SetGitToken saves the Git token to the system keyring.
func (c *Config) SetGitToken(token string) error {
	return keyring.Set(KeyringService, "git_token", token)
}

// GetSyncKey retrieves the encryption passphrase from the config or keyring.
func (c *Config) GetSyncKey() string {
	if c.SyncKey != "" {
		return c.SyncKey
	}
	key, _ := keyring.Get(KeyringService, "sync_key")
	return key
}

// SetSyncKey saves the encryption passphrase to the system keyring.
func (c *Config) SetSyncKey(key string) error {
	return keyring.Set(KeyringService, "sync_key", key)
}

var (
	configOnce sync.Once
	cached     *Config
	cachedErr  error
)

// ConfigDir returns the config directory path.
func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", ConfigDirName)
}

// StateDir returns the state/log directory path.
func StateDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state", StateDirName)
}

// ConfigFilePath returns the full path to config.json.
func ConfigFilePath() string {
	return filepath.Join(ConfigDir(), ConfigFileName)
}

// DeviceIDPath returns the path to the device_id file.
func DeviceIDPath() string {
	return filepath.Join(ConfigDir(), DeviceIDFileName)
}

// LockFilePath returns the path to the lock file.
func LockFilePath() string {
	return filepath.Join(ConfigDir(), LockFileName)
}

// DefaultHeliumPath returns the default Helium browser config path.
func DefaultHeliumPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, DefaultHeliumDir)
}

// Load reads the configuration from disk.
func Load() (*Config, error) {
	configOnce.Do(func() {
		cached, cachedErr = loadFromDisk()
	})
	return cached, cachedErr
}

// ForceLoad reads the configuration without caching.
func ForceLoad() (*Config, error) {
	return loadFromDisk()
}

func loadFromDisk() (*Config, error) {
	data, err := os.ReadFile(ConfigFilePath())
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	// Try to populate from keyring if missing in JSON
	if cfg.GitToken == "" {
		if token, err := keyring.Get(KeyringService, "git_token"); err == nil {
			cfg.GitToken = token
		}
	}
	if cfg.SyncKey == "" {
		if key, err := keyring.Get(KeyringService, "sync_key"); err == nil {
			cfg.SyncKey = key
		}
	}

	if cfg.SyncInterval <= 0 {
		cfg.SyncInterval = DefaultSyncInterval
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}
	return &cfg, nil
}

// Save writes the configuration to disk.
func Save(cfg *Config) error {
	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	// Create a copy to save to disk WITHOUT sensitive fields
	diskCfg := *cfg
	diskCfg.GitToken = ""
	diskCfg.SyncKey = ""

	data, err := json.MarshalIndent(diskCfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}
	if err := os.WriteFile(ConfigFilePath(), data, 0600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	// Save sensitive fields to keyring instead
	if cfg.GitToken != "" {
		_ = keyring.Set(KeyringService, "git_token", cfg.GitToken)
	}
	if cfg.SyncKey != "" {
		_ = keyring.Set(KeyringService, "sync_key", cfg.SyncKey)
	}

	// Reset cache
	configOnce = sync.Once{}
	cached = nil
	cachedErr = nil
	return nil
}

// GetDeviceID returns the persistent device ID, creating one if needed.
func GetDeviceID() (string, error) {
	path := DeviceIDPath()
	data, err := os.ReadFile(path)
	if err == nil {
		id := string(data)
		if len(id) > 0 {
			return id, nil
		}
	}
	// Generate new device ID
	id := uuid.New().String()
	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("creating config dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(id), 0600); err != nil {
		return "", fmt.Errorf("writing device ID: %w", err)
	}
	return id, nil
}

// Exists returns true if a config file exists.
func Exists() bool {
	_, err := os.Stat(ConfigFilePath())
	return err == nil
}
