package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/shareup/fastmail/internal/caldav"
	"github.com/spf13/cobra"
)

var eventImportCmd = &cobra.Command{
	Use:   "import <file.ics>",
	Short: "Import an iCalendar file",
	Long:  `Import an .ics (iCalendar) file into a calendar.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		calendar, _ := cmd.Flags().GetString("calendar")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return runEventImport(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], calendar, true)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runEventImport(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], calendar, dryRun)
	},
}

// runEventImport is the testable implementation of event import.
func runEventImport(client CalDAVClient, out, stderr io.Writer, file, calendar string, dryRun bool) error {
	if strings.Contains(file, "..") {
		return fmt.Errorf("invalid file path: %q", file)
	}

	if dryRun {
		data, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read %q: %w", file, err)
		}
		if _, err := caldav.DecodeCalendar(data); err != nil {
			return fmt.Errorf("failed to parse %q: %w", file, err)
		}
		fmt.Fprintf(stderr, "Would import %s into %s\n", file, describeCalendarTarget(calendar))
		return nil
	}

	// Resolve calendar
	var calPath string
	if calendar != "" {
		path, err := resolveCalendarPath(client, calendar)
		if err != nil {
			return err
		}
		calPath = path
	} else {
		path, err := defaultCalendarPath(client)
		if err != nil {
			return err
		}
		calPath = path
	}

	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read %q: %w", file, err)
	}

	uid, err := client.ImportICS(calPath, data)
	if err != nil {
		return fmt.Errorf("failed to import %q: %w", file, err)
	}

	fmt.Fprintf(stderr, "Imported %s\n", file)
	fmt.Fprintln(out, uid)
	return nil
}

func init() {
	eventImportCmd.Flags().String("calendar", "", "target calendar name or path")
	eventImportCmd.Flags().Bool("dry-run", false, "show what would be done without executing")
	eventCmd.AddCommand(eventImportCmd)
}
