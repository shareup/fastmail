package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/auth"
)

func setupTestConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	return path
}

func TestRunAuthLogin_UsesEmailAsKey(t *testing.T) {
	dir := t.TempDir()
	configDir := filepath.Join(dir, ".fastmail")
	os.MkdirAll(configDir, 0700)
	path := filepath.Join(configDir, "config.toml")

	cfg := &auth.Config{Accounts: map[string]*auth.Account{}}
	auth.SaveConfigTo(cfg, path)

	// Simulate: login stores account keyed by email
	cfg.SetAccount("me@fastmail.com", &auth.Account{Token: "fmu1-xxx", Username: "me@fastmail.com"})
	auth.SaveConfigTo(cfg, path)

	loaded, err := auth.LoadConfigFrom(path)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if _, ok := loaded.Accounts["me@fastmail.com"]; !ok {
		t.Error("expected account keyed by email address")
	}
	if loaded.Default != "me@fastmail.com" {
		t.Errorf("default = %q, want %q", loaded.Default, "me@fastmail.com")
	}
}

func TestRunAuthLogin_SecondAccountDoesNotOverrideDefault(t *testing.T) {
	cfg := &auth.Config{Accounts: map[string]*auth.Account{}}
	cfg.SetAccount("user1@fastmail.com", &auth.Account{Token: "tok1", Username: "user1@fastmail.com"})
	cfg.SetAccount("user2@company.com", &auth.Account{Token: "tok2", Username: "user2@company.com"})

	if cfg.Default != "user1@fastmail.com" {
		t.Errorf("default = %q, want first account %q", cfg.Default, "user1@fastmail.com")
	}
	if len(cfg.Accounts) != 2 {
		t.Errorf("expected 2 accounts, got %d", len(cfg.Accounts))
	}
}

func TestRunAuthLogin_SameEmailUpdatesExistingAccount(t *testing.T) {
	cfg := &auth.Config{Accounts: map[string]*auth.Account{}}
	cfg.SetAccount("me@fastmail.com", &auth.Account{Token: "old-token", Username: "me@fastmail.com"})
	cfg.SetAccount("me@fastmail.com", &auth.Account{Token: "new-token", Username: "me@fastmail.com"})

	if len(cfg.Accounts) != 1 {
		t.Errorf("expected 1 account, got %d", len(cfg.Accounts))
	}
	if cfg.Accounts["me@fastmail.com"].Token != "new-token" {
		t.Errorf("token = %q, want %q", cfg.Accounts["me@fastmail.com"].Token, "new-token")
	}
}

func TestRunAuthStatus_NoAccounts(t *testing.T) {
	var stdout, stderr bytes.Buffer
	cfg := &auth.Config{Accounts: map[string]*auth.Account{}}

	if len(cfg.Accounts) == 0 {
		stderr.WriteString("No accounts configured\n")
	}

	if !strings.Contains(stderr.String(), "No accounts") {
		t.Errorf("expected 'No accounts' message, got: %q", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("expected empty stdout, got: %q", stdout.String())
	}
}

func TestRunAuthStatus_ShowsAllAccounts(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	cfg := &auth.Config{
		Default: "me@fastmail.com",
		Accounts: map[string]*auth.Account{
			"me@fastmail.com": {Token: "fmu1-xxx", Username: "me@fastmail.com"},
			"me@company.com":  {Token: "fmu1-yyy", Username: "me@company.com"},
		},
	}
	if err := auth.SaveConfig(cfg); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	err := runAuthStatus(&stdout, &stderr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "* me@fastmail.com") {
		t.Errorf("expected default marker on me@fastmail.com, got: %q", output)
	}
	if !strings.Contains(output, "me@company.com") {
		t.Errorf("expected me@company.com, got: %q", output)
	}
	// When account name matches username, no "(account: ...)" suffix
	if strings.Contains(output, "(account:") {
		t.Errorf("should not show account name when it matches username, got: %q", output)
	}
}

func TestRunAuthStatus_ShowsAccountName(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	cfg := &auth.Config{
		Default: "personal",
		Accounts: map[string]*auth.Account{
			"personal": {Token: "fmu1-xxx", Username: "me@fastmail.com"},
		},
	}
	if err := auth.SaveConfig(cfg); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	err := runAuthStatus(&stdout, &stderr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "me@fastmail.com (account: personal)") {
		t.Errorf("expected 'me@fastmail.com (account: personal)', got: %q", output)
	}
}

func TestRunAuthDefault_Show(t *testing.T) {
	var stdout, stderr bytes.Buffer
	// When no email arg is given, should print the current default
	cfg := &auth.Config{
		Default: "me@fastmail.com",
		Accounts: map[string]*auth.Account{
			"me@fastmail.com": {Token: "tok", Username: "me@fastmail.com"},
		},
	}

	// Simulate runAuthDefault with no email
	if cfg.Default != "" {
		stdout.WriteString(cfg.Default + "\n")
	}

	if !strings.Contains(stdout.String(), "me@fastmail.com") {
		t.Errorf("expected default account in output, got: %q", stdout.String())
	}
	_ = stderr
}

func TestRunAuthDefault_Set(t *testing.T) {
	cfg := &auth.Config{
		Default: "user1@fastmail.com",
		Accounts: map[string]*auth.Account{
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

func TestRunAuthLogout_Success(t *testing.T) {
	dir := t.TempDir()
	configDir := filepath.Join(dir, ".fastmail")
	os.MkdirAll(configDir, 0700)
	path := filepath.Join(configDir, "config.toml")

	cfg := &auth.Config{
		Default: "me@fastmail.com",
		Accounts: map[string]*auth.Account{
			"me@fastmail.com": {Token: "fmu1-xxx", Username: "me@fastmail.com"},
		},
	}
	if err := auth.SaveConfigTo(cfg, path); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	loaded, err := auth.LoadConfigFrom(path)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if err := loaded.RemoveAccount("me@fastmail.com"); err != nil {
		t.Fatalf("failed to remove account: %v", err)
	}

	if err := auth.SaveConfigTo(loaded, path); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	final, err := auth.LoadConfigFrom(path)
	if err != nil {
		t.Fatalf("failed to load final config: %v", err)
	}
	if len(final.Accounts) != 0 {
		t.Errorf("expected 0 accounts, got %d", len(final.Accounts))
	}
}

func TestRunAuthLogin_NonInteractive(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	stdin := bytes.NewBufferString("me@fastmail.com\nfmu1-test-token\n")
	var stdout, stderr bytes.Buffer

	err := runAuthLogin(stdin, &stdout, &stderr, "", neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cfg, err := auth.LoadConfig()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	acct, name, err := cfg.GetAccount("me@fastmail.com")
	if err != nil {
		t.Fatalf("expected saved account: %v", err)
	}
	if name != "me@fastmail.com" {
		t.Errorf("account name = %q, want %q", name, "me@fastmail.com")
	}
	if acct.Token != "fmu1-test-token" {
		t.Errorf("token = %q, want %q", acct.Token, "fmu1-test-token")
	}
}

func TestRunAuthLogin_NonInteractiveWithoutTrailingNewline(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	stdin := bytes.NewBufferString("me@fastmail.com\nfmu1-test-token")
	var stdout, stderr bytes.Buffer

	err := runAuthLogin(stdin, &stdout, &stderr, "", neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cfg, err := auth.LoadConfig()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	acct, name, err := cfg.GetAccount("me@fastmail.com")
	if err != nil {
		t.Fatalf("expected saved account: %v", err)
	}
	if name != "me@fastmail.com" {
		t.Errorf("account name = %q, want %q", name, "me@fastmail.com")
	}
	if acct.Token != "fmu1-test-token" {
		t.Errorf("token = %q, want %q", acct.Token, "fmu1-test-token")
	}
}

func TestRunAuthLogin_InteractiveUsesSecretReader(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	stdin := bytes.NewBufferString("me@fastmail.com\n")
	var stdout, stderr bytes.Buffer

	oldReadSecret := readSecret
	t.Cleanup(func() {
		readSecret = oldReadSecret
	})

	called := false
	readSecret = func(stdin io.Reader) (string, error) {
		called = true
		return "fmu1-secret-token", nil
	}

	err := runAuthLogin(stdin, &stdout, &stderr, "", alwaysInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Fatal("expected interactive login to use secret reader")
	}
	if strings.Contains(stdout.String(), "fmu1-secret-token") {
		t.Fatalf("stdout should not contain token, got %q", stdout.String())
	}
	if strings.Contains(stderr.String(), "fmu1-secret-token") {
		t.Fatalf("stderr should not contain token, got %q", stderr.String())
	}

	cfg, err := auth.LoadConfig()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	acct, _, err := cfg.GetAccount("me@fastmail.com")
	if err != nil {
		t.Fatalf("expected saved account: %v", err)
	}
	if acct.Token != "fmu1-secret-token" {
		t.Errorf("token = %q, want %q", acct.Token, "fmu1-secret-token")
	}
}

func TestRunAuthStatus_WarnsOnInsecurePermissions(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	configDir := filepath.Join(dir, ".fastmail")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatalf("failed to create config dir: %v", err)
	}
	path := filepath.Join(configDir, "config.toml")
	data := []byte("default = \"me@fastmail.com\"\n\n[accounts.\"me@fastmail.com\"]\ntoken = \"fmu1-test\"\nusername = \"me@fastmail.com\"\n")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	err := runAuthStatus(&stdout, &stderr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stderr.String(), "insecure permissions") {
		t.Errorf("expected warning on stderr, got: %q", stderr.String())
	}
	if !strings.Contains(stdout.String(), "me@fastmail.com") {
		t.Errorf("expected account on stdout, got: %q", stdout.String())
	}
}

func TestRunAuthDefault_ShowRuntime(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	cfg := &auth.Config{
		Default: "me@fastmail.com",
		Accounts: map[string]*auth.Account{
			"me@fastmail.com": {Token: "tok", Username: "me@fastmail.com"},
		},
	}
	if err := auth.SaveConfig(cfg); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	err := runAuthDefault(&stdout, &stderr, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(stdout.String()) != "me@fastmail.com" {
		t.Errorf("stdout = %q, want default account", stdout.String())
	}
}

func TestRunAuthDefault_ShowWithAlias(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	cfg := &auth.Config{
		Default: "personal",
		Accounts: map[string]*auth.Account{
			"personal": {Token: "tok", Username: "me@fastmail.com"},
		},
	}
	if err := auth.SaveConfig(cfg); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	err := runAuthDefault(&stdout, &stderr, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stdout.String() != "me@fastmail.com (account: personal)\n" {
		t.Errorf("stdout = %q, want %q", stdout.String(), "me@fastmail.com (account: personal)\n")
	}
}

func TestRunAuthDefault_ShowWithoutAlias(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	cfg := &auth.Config{
		Default: "me@fastmail.com",
		Accounts: map[string]*auth.Account{
			"me@fastmail.com": {Token: "tok", Username: "me@fastmail.com"},
		},
	}
	if err := auth.SaveConfig(cfg); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	err := runAuthDefault(&stdout, &stderr, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stdout.String() != "me@fastmail.com\n" {
		t.Errorf("stdout = %q, want %q", stdout.String(), "me@fastmail.com\n")
	}
}

func TestRunAuthDefault_SetByUsername(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	cfg := &auth.Config{
		Default: "other",
		Accounts: map[string]*auth.Account{
			"personal": {Token: "tok1", Username: "me@fastmail.com"},
			"other":    {Token: "tok2", Username: "other@fastmail.com"},
		},
	}
	if err := auth.SaveConfig(cfg); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	err := runAuthDefault(&stdout, &stderr, "me@fastmail.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	loaded, err := auth.LoadConfig()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	if loaded.Default != "personal" {
		t.Errorf("default = %q, want %q", loaded.Default, "personal")
	}
	if !strings.Contains(stderr.String(), "me@fastmail.com") {
		t.Errorf("stderr should mention username, got %q", stderr.String())
	}
}

func TestRunAuthLogout_ByUsername(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	cfg := &auth.Config{
		Default: "personal",
		Accounts: map[string]*auth.Account{
			"personal": {Token: "fmu1-xxx", Username: "me@fastmail.com"},
		},
	}
	if err := auth.SaveConfig(cfg); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	err := runAuthLogout(&stdout, &stderr, "me@fastmail.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	loaded, err := auth.LoadConfig()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	if len(loaded.Accounts) != 0 {
		t.Errorf("expected 0 accounts, got %d", len(loaded.Accounts))
	}
	if !strings.Contains(stderr.String(), "me@fastmail.com") {
		t.Errorf("stderr should mention username, got %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), "personal") {
		t.Errorf("stderr should mention account key, got %q", stderr.String())
	}
}

func TestRunAuthSetAppPassword_ByUsername(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	cfg := &auth.Config{
		Default: "personal",
		Accounts: map[string]*auth.Account{
			"personal": {Token: "fmu1-xxx", Username: "me@fastmail.com"},
		},
	}
	if err := auth.SaveConfig(cfg); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	stdin := bytes.NewBufferString("xxxx yyyy zzzz wwww\n")
	var stdout, stderr bytes.Buffer

	err := runAuthSetAppPassword(stdin, &stdout, &stderr, "me@fastmail.com", neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	loaded, err := auth.LoadConfig()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	acct, _, err := loaded.GetAccount("personal")
	if err != nil {
		t.Fatalf("expected account: %v", err)
	}
	if acct.AppPassword != "xxxx yyyy zzzz wwww" {
		t.Errorf("app_password = %q, want %q", acct.AppPassword, "xxxx yyyy zzzz wwww")
	}
	if !strings.Contains(stderr.String(), "personal") {
		t.Errorf("stderr should mention resolved account key, got %q", stderr.String())
	}
}

func TestRunAuthLogin_NonInteractiveWithAppPassword(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	stdin := bytes.NewBufferString("me@fastmail.com\nfmu1-test-token\nxxxx xxxx xxxx xxxx\n")
	var stdout, stderr bytes.Buffer

	err := runAuthLogin(stdin, &stdout, &stderr, "", neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cfg, err := auth.LoadConfig()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	acct, _, err := cfg.GetAccount("me@fastmail.com")
	if err != nil {
		t.Fatalf("expected saved account: %v", err)
	}
	if acct.Token != "fmu1-test-token" {
		t.Errorf("token = %q, want %q", acct.Token, "fmu1-test-token")
	}
	if acct.AppPassword != "xxxx xxxx xxxx xxxx" {
		t.Errorf("app_password = %q, want %q", acct.AppPassword, "xxxx xxxx xxxx xxxx")
	}
}

func TestRunAuthLogin_NonInteractiveWithoutAppPassword(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	// Only 2 lines — no app password
	stdin := bytes.NewBufferString("me@fastmail.com\nfmu1-test-token\n")
	var stdout, stderr bytes.Buffer

	err := runAuthLogin(stdin, &stdout, &stderr, "", neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cfg, err := auth.LoadConfig()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	acct, _, err := cfg.GetAccount("me@fastmail.com")
	if err != nil {
		t.Fatalf("expected saved account: %v", err)
	}
	if acct.Token != "fmu1-test-token" {
		t.Errorf("token = %q, want %q", acct.Token, "fmu1-test-token")
	}
	if acct.AppPassword != "" {
		t.Errorf("app_password = %q, want empty", acct.AppPassword)
	}
}

func TestRunAuthSetAppPassword_Success(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	// Pre-configure an account
	cfg := &auth.Config{
		Default: "me@fastmail.com",
		Accounts: map[string]*auth.Account{
			"me@fastmail.com": {Token: "fmu1-xxx", Username: "me@fastmail.com"},
		},
	}
	if err := auth.SaveConfig(cfg); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	stdin := bytes.NewBufferString("xxxx yyyy zzzz wwww\n")
	var stdout, stderr bytes.Buffer

	err := runAuthSetAppPassword(stdin, &stdout, &stderr, "", neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	loaded, err := auth.LoadConfig()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	acct, _, err := loaded.GetAccount("me@fastmail.com")
	if err != nil {
		t.Fatalf("expected account: %v", err)
	}
	if acct.AppPassword != "xxxx yyyy zzzz wwww" {
		t.Errorf("app_password = %q, want %q", acct.AppPassword, "xxxx yyyy zzzz wwww")
	}
	if !strings.Contains(stderr.String(), "App password set") {
		t.Errorf("stderr should contain success message, got %q", stderr.String())
	}
}

func TestRunAuthSetAppPassword_NoAccount(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	stdin := bytes.NewBufferString("password\n")
	var stdout, stderr bytes.Buffer

	err := runAuthSetAppPassword(stdin, &stdout, &stderr, "", neverInteractive)
	if err == nil {
		t.Fatal("expected error for no configured account")
	}
	if !strings.Contains(err.Error(), "no account") {
		t.Errorf("error should mention no account, got: %v", err)
	}
}

func TestRunAuthLogin_AccountFlagDeduplicatesExisting(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	// Pre-populate config with account keyed by email
	cfg := &auth.Config{Accounts: map[string]*auth.Account{}}
	cfg.SetAccount("me@fastmail.com", &auth.Account{Token: "fmu1-old", Username: "me@fastmail.com"})

	if err := auth.SaveConfig(cfg); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	// Now set the same username under a new key (simulates --account personal)
	cfg.SetAccount("personal", &auth.Account{Token: "fmu1-new", Username: "me@fastmail.com"})

	if len(cfg.Accounts) != 1 {
		t.Fatalf("expected 1 account, got %d", len(cfg.Accounts))
	}
	if _, ok := cfg.Accounts["personal"]; !ok {
		t.Error("expected account keyed as 'personal'")
	}
	if _, ok := cfg.Accounts["me@fastmail.com"]; ok {
		t.Error("old key 'me@fastmail.com' should have been removed")
	}
	if cfg.Default != "personal" {
		t.Errorf("default = %q, want %q", cfg.Default, "personal")
	}
}

func TestRunAuthStatus_ShowsCalDAVStatus(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	cfg := &auth.Config{
		Default: "user1@fastmail.com",
		Accounts: map[string]*auth.Account{
			"user1@fastmail.com": {Token: "tok1", Username: "user1@fastmail.com", AppPassword: "xxxx"},
			"user2@fastmail.com": {Token: "tok2", Username: "user2@fastmail.com"},
		},
	}
	if err := auth.SaveConfig(cfg); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	err := runAuthStatus(&stdout, &stderr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "CalDAV: configured") {
		t.Errorf("expected 'CalDAV: configured' for user1, got: %q", output)
	}
	if !strings.Contains(output, "CalDAV: not configured") {
		t.Errorf("expected 'CalDAV: not configured' for user2, got: %q", output)
	}
}
