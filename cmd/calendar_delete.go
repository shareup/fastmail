package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

var calendarDeleteCmd = &cobra.Command{
	Use:   "delete <name-or-path>",
	Short: "Delete a calendar",
	Long:  `Delete a calendar and all its events.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		force, _ := cmd.Flags().GetBool("force")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return runCalendarDelete(nil, os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], force, true, isStdinTerminal)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runCalendarDelete(client, os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], force, dryRun, isStdinTerminal)
	},
}

// runCalendarDelete is the testable implementation of calendar delete.
func runCalendarDelete(client CalDAVClient, stdin io.Reader, out, stderr io.Writer, nameOrPath string, force, dryRun bool, isTerminal func() bool) error {
	if dryRun {
		fmt.Fprintf(stderr, "Would delete calendar %s\n", nameOrPath)
		return nil
	}

	path, err := resolveCalendarPath(client, nameOrPath)
	if err != nil {
		return err
	}

	if !force {
		fmt.Fprintf(stderr, "Delete calendar %q and all its events?\n", nameOrPath)
		if err := requireConfirmation(stdin, stderr, isTerminal); err != nil {
			return err
		}
	}

	if err := client.DeleteCalendar(path); err != nil {
		return fmt.Errorf("failed to delete calendar: %w", err)
	}

	fmt.Fprintf(stderr, "Deleted calendar %q\n", nameOrPath)
	return nil
}

func init() {
	calendarDeleteCmd.Flags().BoolP("force", "f", false, "skip confirmation prompt")
	calendarDeleteCmd.Flags().Bool("dry-run", false, "show what would be deleted without executing")
	calendarCmd.AddCommand(calendarDeleteCmd)
}
