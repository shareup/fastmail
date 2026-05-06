package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

var calendarRenameCmd = &cobra.Command{
	Use:   "rename <name-or-path> <new-name>",
	Short: "Rename a calendar",
	Long:  `Rename a calendar. The calendar can be specified by name or path.`,
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return runCalendarRename(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], args[1], true)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runCalendarRename(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], args[1], dryRun)
	},
}

// runCalendarRename is the testable implementation of calendar rename.
func runCalendarRename(client CalDAVClient, out, stderr io.Writer, nameOrPath, newName string, dryRun bool) error {
	newName = strings.TrimSpace(newName)
	if newName == "" {
		return fmt.Errorf("new calendar name cannot be empty")
	}

	if dryRun {
		fmt.Fprintf(stderr, "Would rename calendar %q to %q\n", nameOrPath, newName)
		return nil
	}

	path, err := resolveCalendarPath(client, nameOrPath)
	if err != nil {
		return err
	}

	if err := client.RenameCalendar(path, newName); err != nil {
		return fmt.Errorf("failed to rename calendar: %w", err)
	}

	fmt.Fprintf(stderr, "Renamed calendar to %q\n", newName)
	return nil
}

func init() {
	calendarRenameCmd.Flags().Bool("dry-run", false, "show what would be done without executing")
	calendarCmd.AddCommand(calendarRenameCmd)
}
