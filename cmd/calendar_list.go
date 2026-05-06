package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/shareup/fastmail/internal/caldav"
	"github.com/spf13/cobra"
)

// calendarListFields are the available fields for calendar list output.
var calendarListFields = []string{"name", "path", "description"}

// calendarListOptions holds options for the calendar list command.
type calendarListOptions struct {
	format OutputFormat
	fields []string
	quiet  bool
}

var calendarListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all calendars",
	Long:  `List all calendars in your Fastmail account.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		fieldsStr, _ := cmd.Flags().GetString("fields")
		fields, err := parseFields(fieldsStr, calendarListFields)
		if err != nil {
			return err
		}
		opts := calendarListOptions{
			format: resolveFormat(outputFormat, isStdoutTerminal),
			fields: fields,
			quiet:  quiet,
		}
		return runCalendarList(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
	},
}

// runCalendarList is the testable implementation of calendar list.
func runCalendarList(client CalDAVClient, out, stderr io.Writer, opts calendarListOptions) error {
	calendars, err := client.GetCalendars()
	if err != nil {
		return fmt.Errorf("failed to list calendars: %w", err)
	}

	if len(calendars) == 0 {
		fmt.Fprintln(stderr, "No calendars found")
		return nil
	}

	if opts.quiet {
		for _, cal := range calendars {
			fmt.Fprintln(out, cal.Path)
		}
		return nil
	}

	fields := opts.fields
	if fields == nil {
		fields = []string{"name", "description"}
	}

	switch opts.format {
	case FormatJSON:
		return writeCalendarJSON(out, calendars, fields)
	case FormatJSONL:
		return writeCalendarJSONL(out, calendars, fields)
	case FormatTable:
		return writeCalendarTable(out, calendars, fields)
	default: // plain
		return writeCalendarPlain(out, calendars, fields)
	}
}

func calendarFieldValue(cal caldav.Calendar, field string) interface{} {
	switch field {
	case "name":
		return cal.Name
	case "path":
		return cal.Path
	case "description":
		return cal.Description
	default:
		return ""
	}
}

func writeCalendarPlain(out io.Writer, calendars []caldav.Calendar, fields []string) error {
	var rows [][]string
	for _, cal := range calendars {
		var row []string
		for _, f := range fields {
			row = append(row, outputValueString(calendarFieldValue(cal, f)))
		}
		rows = append(rows, row)
	}
	return writePlain(out, rows)
}

func writeCalendarTable(out io.Writer, calendars []caldav.Calendar, fields []string) error {
	var rows [][]string
	for _, cal := range calendars {
		var row []string
		for _, f := range fields {
			row = append(row, outputValueString(calendarFieldValue(cal, f)))
		}
		rows = append(rows, row)
	}
	return writeTable(out, fields, rows)
}

func writeCalendarJSON(out io.Writer, calendars []caldav.Calendar, fields []string) error {
	result := make([]map[string]interface{}, 0, len(calendars))
	for _, cal := range calendars {
		obj := make(map[string]interface{})
		for _, f := range fields {
			obj[f] = calendarFieldValue(cal, f)
		}
		result = append(result, obj)
	}
	return writeJSON(out, result)
}

func writeCalendarJSONL(out io.Writer, calendars []caldav.Calendar, fields []string) error {
	items := make([]map[string]interface{}, 0, len(calendars))
	for _, cal := range calendars {
		obj := make(map[string]interface{})
		for _, f := range fields {
			obj[f] = calendarFieldValue(cal, f)
		}
		items = append(items, obj)
	}
	return writeJSONL(out, items)
}

func init() {
	calendarListCmd.Flags().StringP("fields", "f", "", "comma-separated list of fields (available: "+strings.Join(calendarListFields, ", ")+")")
	calendarCmd.AddCommand(calendarListCmd)
}
