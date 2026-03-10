package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var schemaCmd = &cobra.Command{
	Use:                "schema <command...>",
	Short:              "Show JSON schema for a command",
	Long:               `Show the JSON schema for a command's --input-json flag. Equivalent to running the command with --schema.`,
	DisableFlagParsing: true,
	SilenceErrors:      true,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true

		// Filter out flag-like args
		var cmdArgs []string
		for _, a := range args {
			if !strings.HasPrefix(a, "-") {
				cmdArgs = append(cmdArgs, a)
			}
		}

		if len(cmdArgs) == 0 {
			return fmt.Errorf("usage: fastmail schema <command...>")
		}

		target, _, err := rootCmd.Find(cmdArgs)
		if err != nil || target == rootCmd {
			return fmt.Errorf("unknown command: %s", strings.Join(cmdArgs, " "))
		}

		schemaFlag := target.Flags().Lookup("schema")
		if schemaFlag == nil {
			return fmt.Errorf("%s does not support --schema", strings.Join(cmdArgs, " "))
		}

		// Set the flag and execute the target's RunE directly
		schemaFlag.Value.Set("true")
		schemaFlag.Changed = true
		target.SetOut(cmd.OutOrStdout())
		target.SetErr(cmd.ErrOrStderr())
		return target.RunE(target, nil)
	},
}

func init() {
	rootCmd.AddCommand(schemaCmd)
}
