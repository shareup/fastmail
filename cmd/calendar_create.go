package cmd

import (
	"fmt"
	"io"

	"github.com/shareup/fastmail/internal/caldav"
	"github.com/spf13/cobra"
)

var calendarCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a calendar",
	Long:  `Create a new calendar.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return runCalendarCreate(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], true)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runCalendarCreate(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], dryRun)
	},
}

// runCalendarCreate is the testable implementation of calendar create.
func runCalendarCreate(client CalDAVClient, out, stderr io.Writer, name string, dryRun bool) error {
	displayName, _, err := caldav.NormalizeCalendarCreateName(name)
	if err != nil {
		return err
	}

	if dryRun {
		fmt.Fprintf(stderr, "Would create calendar %q\n", displayName)
		return nil
	}

	path, err := client.CreateCalendar(displayName)
	if err != nil {
		return fmt.Errorf("failed to create calendar: %w", err)
	}

	fmt.Fprintln(out, path)
	return nil
}

func init() {
	calendarCreateCmd.Flags().Bool("dry-run", false, "show what would be created without executing")
	calendarCmd.AddCommand(calendarCreateCmd)
}
