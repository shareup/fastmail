package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var (
	verbose         bool
	noHeader        bool
	account         string
	tokenFlag       string
	usernameFlag    string
	appPasswordFlag string
)

// rootCmd represents the base command when called without any subcommands.
var rootCmd = &cobra.Command{
	Use:   "fastmail",
	Short: "A CLI for accessing Fastmail email, calendar, todos, and contacts",
	Long: `fastmail is a command-line interface for accessing Fastmail email,
calendar, todos, and contacts via JMAP and CalDAV.

It allows you to read and manage your email, calendar events, todos, and contacts—all
from the terminal. Designed for both humans and AI agents.`,
	SilenceErrors: true,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() error {
	return rootCmd.Execute()
}

// NewRootCmd returns the root command for testing purposes.
func NewRootCmd() *cobra.Command {
	return rootCmd
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "suppress non-error output")
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "auto", "output format: auto, plain, table, json, jsonl")
	rootCmd.PersistentFlags().StringVar(&colorFlag, "color", "auto", "color output: always, never, auto")
	rootCmd.PersistentFlags().BoolVar(&noHeader, "no-header", false, "suppress table header row")
	rootCmd.PersistentFlags().StringVar(&account, "account", "", "account name to use (default: default account)")
	rootCmd.PersistentFlags().StringVar(&tokenFlag, "token", "", "API token (overrides config file)")
	rootCmd.PersistentFlags().StringVar(&usernameFlag, "username", "", "username (overrides config file)")
	rootCmd.PersistentFlags().StringVar(&appPasswordFlag, "app-password", "", "app password for CalDAV (overrides config file)")
}

// Verbose returns whether verbose mode is enabled.
func Verbose() bool {
	return verbose
}

func init() {
	rootCmd.SetOut(os.Stdout)
	rootCmd.SetErr(os.Stderr)
	rootCmd.SetHelpCommand(&cobra.Command{Hidden: true})
}
