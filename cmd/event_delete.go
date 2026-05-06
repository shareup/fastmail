package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

var eventDeleteCmd = &cobra.Command{
	Use:   "delete <uid...>",
	Short: "Delete events",
	Long:  `Delete one or more calendar events by UID.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		calendar, _ := cmd.Flags().GetString("calendar")
		force, _ := cmd.Flags().GetBool("force")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return runEventDelete(nil, os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr(), args, calendar, force, true, isStdinTerminal)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runEventDelete(client, os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr(), args, calendar, force, dryRun, isStdinTerminal)
	},
}

// runEventDelete is the testable implementation of event delete.
func runEventDelete(client CalDAVClient, stdin io.Reader, out, stderr io.Writer, uids []string, calendar string, force, dryRun bool, isTerminal func() bool) error {
	if dryRun {
		for _, uid := range uids {
			fmt.Fprintf(stderr, "Would delete event %s\n", uid)
		}
		if calendar != "" {
			fmt.Fprintf(stderr, "Calendar: %s\n", describeCalendarTarget(calendar))
		}
		return nil
	}

	var calPath string
	if calendar != "" {
		path, err := resolveCalendarPath(client, calendar)
		if err != nil {
			return err
		}
		calPath = path
	}

	if !force {
		fmt.Fprintf(stderr, "Delete %d event(s)?\n", len(uids))
		for _, uid := range uids {
			fmt.Fprintf(stderr, "  - %s\n", uid)
		}
		if err := requireConfirmation(stdin, stderr, isTerminal); err != nil {
			return err
		}
	}

	for _, uid := range uids {
		if err := client.DeleteEvent(calPath, uid); err != nil {
			return fmt.Errorf("failed to delete event %s: %w", uid, err)
		}
		fmt.Fprintf(stderr, "Deleted event %s\n", uid)
	}

	return nil
}

func init() {
	eventDeleteCmd.Flags().String("calendar", "", "calendar name or path")
	eventDeleteCmd.Flags().BoolP("force", "f", false, "skip confirmation prompt")
	eventDeleteCmd.Flags().Bool("dry-run", false, "show what would be deleted without executing")
	eventCmd.AddCommand(eventDeleteCmd)
}
