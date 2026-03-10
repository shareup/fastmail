package auth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigFrom_NonExistent(t *testing.T) {
	cfg, err := LoadConfigFrom("/nonexistent/path/config.toml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Default != "" {
		t.Errorf("expected empty default, got %q", cfg.Default)
	}
	if len(cfg.Accounts) != 0 {
		t.Errorf("expected empty accounts, got %d", len(cfg.Accounts))
	}
}

func TestSaveAndLoadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	cfg := &Config{
		Default: "personal",
		Accounts: map[string]*Account{
			"personal": {Token: "fmu1-xxx", Username: "me@fastmail.com"},
			"work":     {Token: "fmu1-yyy", Username: "me@company.com"},
		},
	}

	if err := SaveConfigTo(cfg, path); err != nil {
		t.Fatalf("failed to save: %v", err)
	}

	// Verify file permissions
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("failed to stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("expected 0600 permissions, got %04o", perm)
	}

	loaded, err := LoadConfigFrom(path)
	if err != nil {
		t.Fatalf("failed to load: %v", err)
	}

	if loaded.Default != "personal" {
		t.Errorf("default = %q, want %q", loaded.Default, "personal")
	}
	if len(loaded.Accounts) != 2 {
		t.Fatalf("expected 2 accounts, got %d", len(loaded.Accounts))
	}
	if loaded.Accounts["personal"].Token != "fmu1-xxx" {
		t.Errorf("personal token = %q, want %q", loaded.Accounts["personal"].Token, "fmu1-xxx")
	}
	if loaded.Accounts["work"].Username != "me@company.com" {
		t.Errorf("work username = %q, want %q", loaded.Accounts["work"].Username, "me@company.com")
	}
}

func TestSaveConfigTo_ResetsExistingFilePermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	if err := os.WriteFile(path, []byte("default = \"old\"\n"), 0644); err != nil {
		t.Fatalf("failed to write initial config: %v", err)
	}

	cfg := &Config{
		Default: "personal",
		Accounts: map[string]*Account{
			"personal": {Token: "fmu1-xxx", Username: "me@fastmail.com"},
		},
	}

	if err := SaveConfigTo(cfg, path); err != nil {
		t.Fatalf("failed to save: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("failed to stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("expected 0600 permissions, got %04o", perm)
	}
}

func TestLoadConfigFromWithWarnings_InsecurePermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	if err := os.WriteFile(path, []byte("default = \"test\"\n"), 0644); err != nil {
		t.Fatalf("failed to write: %v", err)
	}

	cfg, warnings, err := LoadConfigFromWithWarnings(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Default != "test" {
		t.Errorf("default = %q, want %q", cfg.Default, "test")
	}
	if len(warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d: %v", len(warnings), warnings)
	}
	if !strings.Contains(warnings[0], "insecure permissions") {
		t.Errorf("warning should mention insecure permissions, got: %v", warnings)
	}
}

func TestGetAccount_Default(t *testing.T) {
	cfg := &Config{
		Default: "personal",
		Accounts: map[string]*Account{
			"personal": {Token: "tok", Username: "user"},
		},
	}

	acct, name, err := cfg.GetAccount("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "personal" {
		t.Errorf("name = %q, want %q", name, "personal")
	}
	if acct.Token != "tok" {
		t.Errorf("token = %q, want %q", acct.Token, "tok")
	}
}

func TestGetAccount_Named(t *testing.T) {
	cfg := &Config{
		Default: "personal",
		Accounts: map[string]*Account{
			"personal": {Token: "tok1", Username: "user1"},
			"work":     {Token: "tok2", Username: "user2"},
		},
	}

	acct, name, err := cfg.GetAccount("work")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "work" {
		t.Errorf("name = %q, want %q", name, "work")
	}
	if acct.Token != "tok2" {
		t.Errorf("token = %q, want %q", acct.Token, "tok2")
	}
}

func TestGetAccount_NotFound(t *testing.T) {
	cfg := &Config{
		Default:  "personal",
		Accounts: map[string]*Account{},
	}

	_, _, err := cfg.GetAccount("missing")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error should mention not found, got: %v", err)
	}
}

func TestGetAccount_NoDefault(t *testing.T) {
	cfg := &Config{
		Accounts: map[string]*Account{},
	}

	_, _, err := cfg.GetAccount("")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "no account specified") {
		t.Errorf("error should mention no account, got: %v", err)
	}
}

func TestSetAccount_FirstBecomesDefault(t *testing.T) {
	cfg := &Config{}
	cfg.SetAccount("work", &Account{Token: "tok", Username: "user"})

	if cfg.Default != "work" {
		t.Errorf("default = %q, want %q", cfg.Default, "work")
	}
}

func TestSetAccount_SecondDoesNotOverrideDefault(t *testing.T) {
	cfg := &Config{}
	cfg.SetAccount("personal", &Account{Token: "tok1", Username: "user1"})
	cfg.SetAccount("work", &Account{Token: "tok2", Username: "user2"})

	if cfg.Default != "personal" {
		t.Errorf("default = %q, want %q", cfg.Default, "personal")
	}
}

func TestRemoveAccount(t *testing.T) {
	cfg := &Config{
		Default: "personal",
		Accounts: map[string]*Account{
			"personal": {Token: "tok1", Username: "user1"},
			"work":     {Token: "tok2", Username: "user2"},
		},
	}

	if err := cfg.RemoveAccount("personal"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, ok := cfg.Accounts["personal"]; ok {
		t.Error("personal account should be removed")
	}
	// Default should switch to remaining account
	if cfg.Default != "work" {
		t.Errorf("default = %q, want %q", cfg.Default, "work")
	}
}

func TestRemoveAccount_NotFound(t *testing.T) {
	cfg := &Config{
		Accounts: map[string]*Account{},
	}

	err := cfg.RemoveAccount("missing")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestSetDefault(t *testing.T) {
	cfg := &Config{
		Default: "user1@fastmail.com",
		Accounts: map[string]*Account{
			"user1@fastmail.com": {Token: "tok1", Username: "user1@fastmail.com"},
			"user2@company.com":  {Token: "tok2", Username: "user2@company.com"},
		},
	}

	if err := cfg.SetDefault("user2@company.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Default != "user2@company.com" {
		t.Errorf("default = %q, want %q", cfg.Default, "user2@company.com")
	}
}

func TestSetDefault_NotFound(t *testing.T) {
	cfg := &Config{
		Default:  "user1@fastmail.com",
		Accounts: map[string]*Account{"user1@fastmail.com": {Token: "tok1", Username: "user1@fastmail.com"}},
	}

	err := cfg.SetDefault("missing@example.com")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error should mention not found, got: %v", err)
	}
	// Default should not have changed
	if cfg.Default != "user1@fastmail.com" {
		t.Errorf("default should not have changed, got %q", cfg.Default)
	}
}

func TestRemoveAccount_LastAccount(t *testing.T) {
	cfg := &Config{
		Default: "only",
		Accounts: map[string]*Account{
			"only": {Token: "tok", Username: "user"},
		},
	}

	if err := cfg.RemoveAccount("only"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Default != "" {
		t.Errorf("default should be empty, got %q", cfg.Default)
	}
	if len(cfg.Accounts) != 0 {
		t.Errorf("expected 0 accounts, got %d", len(cfg.Accounts))
	}
}

func TestResolveCredentials_AllowsFlagTokenWithoutConfiguredAccount(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("FASTMAIL_TOKEN", "")
	t.Setenv("FASTMAIL_USERNAME", "")

	token, username, accountName, warnings, err := ResolveCredentials("fmu1-flag-token", "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "fmu1-flag-token" {
		t.Errorf("token = %q, want %q", token, "fmu1-flag-token")
	}
	if username != "" {
		t.Errorf("username = %q, want empty", username)
	}
	if accountName != "" {
		t.Errorf("accountName = %q, want empty", accountName)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
}

func TestResolveCredentials_AllowsEnvTokenWithoutConfiguredAccount(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("FASTMAIL_TOKEN", "fmu1-env-token")
	t.Setenv("FASTMAIL_USERNAME", "")

	token, username, accountName, warnings, err := ResolveCredentials("", "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "fmu1-env-token" {
		t.Errorf("token = %q, want %q", token, "fmu1-env-token")
	}
	if username != "" {
		t.Errorf("username = %q, want empty", username)
	}
	if accountName != "" {
		t.Errorf("accountName = %q, want empty", accountName)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
}

func TestResolveCredentials_IgnoresConfigErrorsWhenTokenAlreadyProvided(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("FASTMAIL_TOKEN", "")
	t.Setenv("FASTMAIL_USERNAME", "")

	path, err := ConfigPath()
	if err != nil {
		t.Fatalf("failed to get config path: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatalf("failed to create config dir: %v", err)
	}
	if err := os.WriteFile(path, []byte("not = [valid toml"), 0600); err != nil {
		t.Fatalf("failed to write invalid config: %v", err)
	}

	token, username, accountName, warnings, err := ResolveCredentials("fmu1-flag-token", "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "fmu1-flag-token" {
		t.Errorf("token = %q, want %q", token, "fmu1-flag-token")
	}
	if username != "" {
		t.Errorf("username = %q, want empty", username)
	}
	if accountName != "" {
		t.Errorf("accountName = %q, want empty", accountName)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
}

func TestResolveCredentials_UsesConfigWhenTokenMissing(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("FASTMAIL_TOKEN", "")
	t.Setenv("FASTMAIL_USERNAME", "")

	cfg := &Config{
		Default: "me@fastmail.com",
		Accounts: map[string]*Account{
			"me@fastmail.com": {Token: "fmu1-config-token", Username: "me@fastmail.com"},
		},
	}
	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	token, username, accountName, warnings, err := ResolveCredentials("", "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "fmu1-config-token" {
		t.Errorf("token = %q, want %q", token, "fmu1-config-token")
	}
	if username != "me@fastmail.com" {
		t.Errorf("username = %q, want %q", username, "me@fastmail.com")
	}
	if accountName != "me@fastmail.com" {
		t.Errorf("accountName = %q, want %q", accountName, "me@fastmail.com")
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
}
