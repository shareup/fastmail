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

	if isTerminal() {
		fmt.Fprint(stderr, "Username (email): ")
		reader := bufio.NewReader(stdin)
		line, err := reader.ReadString('\n')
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
		reader := bufio.NewReader(stdin)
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

	// Use email as account key unless --account was explicitly set
	if accountName == "" {
		accountName = username
	}

	cfg.SetAccount(accountName, &auth.Account{
		Token:    token,
		Username: username,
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
		fmt.Fprintf(stdout, "%s %s\n", marker, acct.Username)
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

	acct, _, err := cfg.GetAccount(accountName)
	if err != nil {
		return err
	}

	if err := cfg.RemoveAccount(accountName); err != nil {
		return err
	}

	if err := auth.SaveConfig(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Fprintf(stderr, "Logged out %s (account: %s)\n", acct.Username, accountName)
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
		fmt.Fprintln(stdout, cfg.Default)
		return nil
	}

	if err := cfg.SetDefault(email); err != nil {
		return err
	}

	if err := auth.SaveConfig(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Fprintf(stderr, "Default account set to %s\n", email)
	return nil
}

func init() {
	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authStatusCmd)
	authCmd.AddCommand(authLogoutCmd)
	authCmd.AddCommand(authDefaultCmd)
	rootCmd.AddCommand(authCmd)
}
