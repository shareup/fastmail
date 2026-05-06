package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var calendarCmd = &cobra.Command{
	Use:     "calendar",
	Aliases: []string{"cal"},
	Short:   "Manage calendars",
	Long:    `List, create, delete, and rename Fastmail calendars.`,
}

func init() {
	rootCmd.AddCommand(calendarCmd)
}

// resolveCalendarPath resolves a calendar name or path to its path.
// It first checks for an exact path match, then tries name (case-insensitive,
// trimmed) to handle whitespace differences from CalDAV server responses.
func resolveCalendarPath(client CalDAVClient, nameOrPath string) (string, error) {
	calendars, err := client.GetCalendars()
	if err != nil {
		return "", fmt.Errorf("failed to list calendars: %w", err)
	}

	nameOrPathLower := strings.ToLower(strings.TrimSpace(nameOrPath))

	// First pass: exact path match
	for _, cal := range calendars {
		if cal.Path == nameOrPath {
			return cal.Path, nil
		}
	}

	// Second pass: name match (case-insensitive, trimmed)
	for _, cal := range calendars {
		if strings.ToLower(strings.TrimSpace(cal.Name)) == nameOrPathLower {
			return cal.Path, nil
		}
	}

	names := make([]string, len(calendars))
	for i, cal := range calendars {
		names[i] = cal.Name
	}
	return "", fmt.Errorf("calendar %q not found (available: %s)", nameOrPath, strings.Join(names, ", "))
}

// defaultCalendarPath returns the path of the default calendar.
// It prefers calendars named "Personal" or "Default", otherwise returns the first one.
func defaultCalendarPath(client CalDAVClient) (string, error) {
	calendars, err := client.GetCalendars()
	if err != nil {
		return "", fmt.Errorf("failed to list calendars: %w", err)
	}
	if len(calendars) == 0 {
		return "", fmt.Errorf("no calendars found")
	}

	for _, cal := range calendars {
		lower := strings.ToLower(cal.Name)
		if lower == "personal" || lower == "default" {
			return cal.Path, nil
		}
	}

	return calendars[0].Path, nil
}
