package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var helpCmd = &cobra.Command{
	Use:                "help [command...]",
	Short:              "Show help for a command",
	Long:               `Show help for any command. Equivalent to running the command with --help.`,
	DisableFlagParsing: true,
	SilenceErrors:      true,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Filter out flag-like args so "help email show --html" resolves "email show"
		var cmdArgs []string
		for _, a := range args {
			if !strings.HasPrefix(a, "-") {
				cmdArgs = append(cmdArgs, a)
			}
		}

		target, _, err := rootCmd.Find(cmdArgs)
		if err != nil || (len(cmdArgs) > 0 && target == rootCmd) {
			return fmt.Errorf("unknown command: %s", strings.Join(cmdArgs, " "))
		}
		target.InitDefaultHelpFlag()
		return target.Help()
	},
}

func init() {
	rootCmd.AddCommand(helpCmd)
}
