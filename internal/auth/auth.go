package auth

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config represents the full auth configuration file.
type Config struct {
	Default  string              `toml:"default"`
	Accounts map[string]*Account `toml:"accounts"`
}

// Account represents a single Fastmail account's credentials.
type Account struct {
	Token    string `toml:"token"`
	Username string `toml:"username"`
}

// DefaultConfigDir returns the default config directory (~/.fastmail).
func DefaultConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, ".fastmail"), nil
}

// ConfigPath returns the full path to the config file.
func ConfigPath() (string, error) {
	dir, err := DefaultConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

// LoadConfig reads the config from the default path.
// Returns an empty config if the file doesn't exist.
func LoadConfig() (*Config, error) {
	cfg, _, err := LoadConfigWithWarnings()
	return cfg, err
}

// LoadConfigWithWarnings reads the config from the default path and returns
// any non-fatal warnings encountered while loading.
func LoadConfigWithWarnings() (*Config, []string, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, nil, err
	}
	return LoadConfigFromWithWarnings(path)
}

// LoadConfigFrom reads the config from the specified path.
// Returns an empty config if the file doesn't exist.
func LoadConfigFrom(path string) (*Config, error) {
	cfg, _, err := LoadConfigFromWithWarnings(path)
	return cfg, err
}

// LoadConfigFromWithWarnings reads the config from the specified path and
// returns any non-fatal warnings encountered while loading.
func LoadConfigFromWithWarnings(path string) (*Config, []string, error) {
	cfg := &Config{
		Accounts: make(map[string]*Account),
	}
	var warnings []string

	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		return cfg, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("failed to stat config: %w", err)
	}

	// Check permissions
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to stat config: %w", err)
	}
	perm := info.Mode().Perm()
	if perm&0077 != 0 {
		warnings = append(warnings, fmt.Sprintf("Warning: config file %s has insecure permissions %04o (should be 0600)", path, perm))
	}

	if _, err := toml.DecodeFile(path, cfg); err != nil {
		return nil, nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if cfg.Accounts == nil {
		cfg.Accounts = make(map[string]*Account)
	}

	return cfg, warnings, nil
}

// SaveConfig writes the config to the default path.
func SaveConfig(cfg *Config) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	return SaveConfigTo(cfg, path)
}

// SaveConfigTo writes the config to the specified path.
func SaveConfigTo(cfg *Config, path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("failed to open config for writing: %w", err)
	}
	defer f.Close()
	if err := f.Chmod(0600); err != nil {
		return fmt.Errorf("failed to set config permissions: %w", err)
	}

	enc := toml.NewEncoder(f)
	if err := enc.Encode(cfg); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// GetAccount returns the account for the given name, or the default account
// if name is empty. Returns an error if no account is found.
func (c *Config) GetAccount(name string) (*Account, string, error) {
	if name == "" {
		name = c.Default
	}
	if name == "" {
		return nil, "", fmt.Errorf("no account specified and no default account configured")
	}

	acct, ok := c.Accounts[name]
	if !ok {
		return nil, "", fmt.Errorf("account %q not found", name)
	}

	return acct, name, nil
}

// SetAccount stores an account in the config. If it's the first account,
// it becomes the default.
func (c *Config) SetAccount(name string, acct *Account) {
	if c.Accounts == nil {
		c.Accounts = make(map[string]*Account)
	}
	c.Accounts[name] = acct
	if c.Default == "" || len(c.Accounts) == 1 {
		c.Default = name
	}
}

// SetDefault sets the default account. Returns an error if the account doesn't exist.
func (c *Config) SetDefault(name string) error {
	if _, ok := c.Accounts[name]; !ok {
		return fmt.Errorf("account %q not found", name)
	}
	c.Default = name
	return nil
}

// RemoveAccount removes an account from the config.
// If the removed account was the default, the default is cleared.
func (c *Config) RemoveAccount(name string) error {
	if _, ok := c.Accounts[name]; !ok {
		return fmt.Errorf("account %q not found", name)
	}
	delete(c.Accounts, name)
	if c.Default == name {
		c.Default = ""
		// If there's exactly one account left, make it the default
		for remaining := range c.Accounts {
			c.Default = remaining
			break
		}
	}
	return nil
}

// ResolveCredentials returns the token and username to use, applying
// the precedence: flags > env vars > config file.
func ResolveCredentials(flagToken, flagUsername, flagAccount string) (token, username, accountName string, warnings []string, err error) {
	// 1. Command-line flags
	token = flagToken
	username = flagUsername

	// 2. Environment variables
	if token == "" {
		token = os.Getenv("FASTMAIL_TOKEN")
	}
	if username == "" {
		username = os.Getenv("FASTMAIL_USERNAME")
	}

	// 3. Config file
	if token == "" || username == "" || flagAccount != "" {
		cfg, loadWarnings, loadErr := LoadConfigWithWarnings()
		warnings = append(warnings, loadWarnings...)
		if loadErr != nil {
			if token == "" {
				err = fmt.Errorf("failed to load config: %w", loadErr)
				return
			}
			// Have enough from flags/env, ignore config error
		} else {
			acct, name, acctErr := cfg.GetAccount(flagAccount)
			if acctErr == nil {
				accountName = name
				if token == "" {
					token = acct.Token
				}
				if username == "" {
					username = acct.Username
				}
			} else if token == "" {
				err = acctErr
				return
			}
		}
	}

	if token == "" {
		err = fmt.Errorf("no API token configured\nHint: run 'fastmail auth login' or set FASTMAIL_TOKEN")
		return
	}

	return
}
