package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/shareup/fastmail/internal/auth"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type stdinFile interface {
	Fd() uintptr
}

var readSecret = defaultReadSecret

func defaultReadSecret(stdin io.Reader) (string, error) {
	fd, ok := stdin.(stdinFile)
	if !ok {
		return "", fmt.Errorf("stdin does not support hidden input")
	}

	secret, err := term.ReadPassword(int(fd.Fd()))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(secret)), nil
}

func readRequiredLine(reader *bufio.Reader, missingErr string) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil && (err != io.EOF || line == "") {
		return "", errors.New(missingErr)
	}
	return strings.TrimSpace(line), nil
}

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication",
	Long:  `Store, view, and remove Fastmail API credentials.`,
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Store API token",
	Long: `Store a Fastmail API token for authentication.

Generate a token at https://app.fastmail.com/settings/security/tokens`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		return runAuthLogin(os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr(), account, isStdinTerminal)
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show authentication status",
	Long:  `Show the current authentication status for all configured accounts.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		return runAuthStatus(cmd.OutOrStdout(), cmd.ErrOrStderr())
	},
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove stored credentials",
	Long:  `Remove stored credentials for an account.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		return runAuthLogout(cmd.OutOrStdout(), cmd.ErrOrStderr(), account)
	},
}

func runAuthLogin(stdin io.Reader, stdout, stderr io.Writer, accountName string, isTerminal func() bool) error {
	cfg, warnings, err := auth.LoadConfigWithWarnings()
	printWarnings(stderr, warnings)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	var token, username string

	// Create a buffered reader for non-interactive mode (reused for all reads)
	var reader *bufio.Reader
	if !isTerminal() {
		reader = bufio.NewReader(stdin)
	}

	if isTerminal() {
		fmt.Fprint(stderr, "Username (email): ")
		lineReader := bufio.NewReader(stdin)
		line, err := lineReader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("failed to read username: %w", err)
		}
		username = strings.TrimSpace(line)

		fmt.Fprint(stderr, "API token: ")
		token, err = readSecret(stdin)
		if stderr != nil {
			fmt.Fprintln(stderr)
		}
		if err != nil {
			return fmt.Errorf("failed to read token: %w", err)
		}
	} else {
		// Non-interactive: read from stdin, one line at a time
		line, err := readRequiredLine(reader, "expected username on first line of stdin")
		if err != nil {
			return err
		}
		username = line

		line, err = readRequiredLine(reader, "expected token on second line of stdin")
		if err != nil {
			return err
		}
		token = line
	}

	if username == "" {
		return fmt.Errorf("username is required")
	}
	if token == "" {
		return fmt.Errorf("token is required")
	}

	// Prompt for app password (optional, for CalDAV/CardDAV)
	var appPassword string
	if isTerminal() {
		fmt.Fprint(stderr, "App password (for CalDAV/CardDAV, Enter to skip): ")
		appPassword, err = readSecret(stdin)
		if stderr != nil {
			fmt.Fprintln(stderr)
		}
		if err != nil {
			return fmt.Errorf("failed to read app password: %w", err)
		}
	} else {
		// Non-interactive: optional third line for app password (reuse same reader)
		line, readErr := reader.ReadString('\n')
		if readErr == nil || (readErr != nil && line != "") {
			appPassword = strings.TrimSpace(line)
		}
	}

	// Use email as account key unless --account was explicitly set
	if accountName == "" {
		accountName = username
	}

	cfg.SetAccount(accountName, &auth.Account{
		Token:       token,
		Username:    username,
		AppPassword: appPassword,
	})

	if err := auth.SaveConfig(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Fprintf(stderr, "Logged in as %s (account: %s)\n", username, accountName)
	return nil
}

func runAuthStatus(stdout, stderr io.Writer) error {
	cfg, warnings, err := auth.LoadConfigWithWarnings()
	printWarnings(stderr, warnings)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if len(cfg.Accounts) == 0 {
		fmt.Fprintln(stderr, "No accounts configured")
		fmt.Fprintln(stderr, "Run 'fastmail auth login' to get started")
		return nil
	}

	for name, acct := range cfg.Accounts {
		marker := " "
		if name == cfg.Default {
			marker = "*"
		}
		caldavStatus := "not configured"
		if acct.AppPassword != "" {
			caldavStatus = "configured"
		}
		if name != acct.Username {
			fmt.Fprintf(stdout, "%s %s (account: %s) (CalDAV: %s)\n", marker, acct.Username, name, caldavStatus)
		} else {
			fmt.Fprintf(stdout, "%s %s (CalDAV: %s)\n", marker, acct.Username, caldavStatus)
		}
	}
	return nil
}

func runAuthLogout(stdout, stderr io.Writer, accountName string) error {
	cfg, warnings, err := auth.LoadConfigWithWarnings()
	printWarnings(stderr, warnings)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if accountName == "" {
		accountName = cfg.Default
	}
	if accountName == "" {
		return fmt.Errorf("no account specified and no default account configured")
	}

	acct, resolvedName, err := cfg.GetAccount(accountName)
	if err != nil {
		return err
	}

	if err := cfg.RemoveAccount(resolvedName); err != nil {
		return err
	}

	if err := auth.SaveConfig(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Fprintf(stderr, "Logged out %s (account: %s)\n", acct.Username, resolvedName)
	return nil
}

var authDefaultCmd = &cobra.Command{
	Use:   "default [email]",
	Short: "Show or set the default account",
	Long:  `Show or set the default account used when --account is not specified.`,
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		var email string
		if len(args) > 0 {
			email = args[0]
		}
		return runAuthDefault(cmd.OutOrStdout(), cmd.ErrOrStderr(), email)
	},
}

func runAuthDefault(stdout, stderr io.Writer, email string) error {
	cfg, warnings, err := auth.LoadConfigWithWarnings()
	printWarnings(stderr, warnings)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if email == "" {
		if cfg.Default == "" {
			fmt.Fprintln(stderr, "No default account configured")
			return nil
		}
		acct, name, err := cfg.GetAccount("")
		if err != nil {
			return err
		}
		if name != acct.Username {
			fmt.Fprintf(stdout, "%s (account: %s)\n", acct.Username, name)
		} else {
			fmt.Fprintln(stdout, acct.Username)
		}
		return nil
	}

	if err := cfg.SetDefault(email); err != nil {
		return err
	}

	if err := auth.SaveConfig(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	acct, name, _ := cfg.GetAccount("")
	if name != acct.Username {
		fmt.Fprintf(stderr, "Default account set to %s (account: %s)\n", acct.Username, name)
	} else {
		fmt.Fprintf(stderr, "Default account set to %s\n", acct.Username)
	}
	return nil
}

var authSetAppPasswordCmd = &cobra.Command{
	Use:   "set-app-password",
	Short: "Set app password for CalDAV/CardDAV",
	Long: `Set or update the app password for CalDAV/CardDAV access.

Generate an app password at https://app.fastmail.com/settings/security/devicekeys`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		return runAuthSetAppPassword(os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr(), account, isStdinTerminal)
	},
}

func runAuthSetAppPassword(stdin io.Reader, stdout, stderr io.Writer, accountName string, isTerminal func() bool) error {
	cfg, warnings, err := auth.LoadConfigWithWarnings()
	printWarnings(stderr, warnings)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if accountName == "" {
		accountName = cfg.Default
	}
	if accountName == "" {
		return fmt.Errorf("no account specified and no default account configured\nHint: run 'fastmail auth login' first")
	}

	acct, resolvedName, err := cfg.GetAccount(accountName)
	if err != nil {
		return err
	}

	var appPassword string
	if isTerminal() {
		fmt.Fprint(stderr, "App password: ")
		appPassword, err = readSecret(stdin)
		if stderr != nil {
			fmt.Fprintln(stderr)
		}
		if err != nil {
			return fmt.Errorf("failed to read app password: %w", err)
		}
	} else {
		reader := bufio.NewReader(stdin)
		line, readErr := readRequiredLine(reader, "expected app password on stdin")
		if readErr != nil {
			return readErr
		}
		appPassword = line
	}

	if appPassword == "" {
		return fmt.Errorf("app password is required")
	}

	acct.AppPassword = appPassword
	if err := auth.SaveConfig(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Fprintf(stderr, "App password set for %s\n", resolvedName)
	return nil
}

func init() {
	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authStatusCmd)
	authCmd.AddCommand(authLogoutCmd)
	authCmd.AddCommand(authDefaultCmd)
	authCmd.AddCommand(authSetAppPasswordCmd)
	rootCmd.AddCommand(authCmd)
}
