package cmd

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

var eventExportCmd = &cobra.Command{
	Use:   "export <uid>",
	Short: "Export an event as iCalendar",
	Long:  `Export a calendar event as iCalendar (.ics) data to stdout.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		calendar, _ := cmd.Flags().GetString("calendar")
		return runEventExport(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], calendar)
	},
}

// runEventExport is the testable implementation of event export.
func runEventExport(client CalDAVClient, out, stderr io.Writer, uid, calendar string) error {
	var calPath string
	if calendar != "" {
		path, err := resolveCalendarPath(client, calendar)
		if err != nil {
			return err
		}
		calPath = path
	}

	data, err := client.ExportICS(calPath, uid)
	if err != nil {
		return fmt.Errorf("failed to export event: %w", err)
	}

	_, err = out.Write(data)
	return err
}

func init() {
	eventExportCmd.Flags().String("calendar", "", "calendar name or path")
	eventCmd.AddCommand(eventExportCmd)
}
