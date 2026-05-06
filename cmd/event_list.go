package cmd

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/shareup/fastmail/internal/caldav"
	"github.com/spf13/cobra"
)

// eventListFields are the available fields for event list output.
var eventListFields = []string{"uid", "summary", "start", "end", "location", "status", "allDay", "recurring", "recurrenceId", "recurRule", "recurrence", "path"}

// eventListOptions holds options for the event list command.
type eventListOptions struct {
	format    OutputFormat
	fields    []string
	quiet     bool
	calendar  string
	after     string
	before    string
	limit     int
	ascending bool
	summary   string
	location  string
	status    string
}

var eventListCmd = &cobra.Command{
	Use:   "list",
	Short: "List events",
	Long:  `List calendar events. Defaults to the next 30 days.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		fieldsStr, _ := cmd.Flags().GetString("fields")
		fields, err := parseFields(fieldsStr, eventListFields)
		if err != nil {
			return err
		}
		calendar, _ := cmd.Flags().GetString("calendar")
		after, _ := cmd.Flags().GetString("after")
		before, _ := cmd.Flags().GetString("before")
		limit, _ := cmd.Flags().GetInt("limit")
		ascending, _ := cmd.Flags().GetBool("ascending")
		summary, _ := cmd.Flags().GetString("summary")
		location, _ := cmd.Flags().GetString("location")
		status, _ := cmd.Flags().GetString("status")
		opts := eventListOptions{
			format:    resolveFormat(outputFormat, isStdoutTerminal),
			fields:    fields,
			quiet:     quiet,
			calendar:  calendar,
			after:     after,
			before:    before,
			limit:     limit,
			ascending: ascending,
			summary:   summary,
			location:  location,
			status:    status,
		}
		return runEventList(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
	},
}

// runEventList is the testable implementation of event list.
func runEventList(client CalDAVClient, out, stderr io.Writer, opts eventListOptions) error {
	// Resolve calendar
	var calPath string
	if opts.calendar != "" {
		path, err := resolveCalendarPath(client, opts.calendar)
		if err != nil {
			return err
		}
		calPath = path
	}

	// Build event filter
	var filter caldav.EventFilter
	if opts.after != "" {
		t, err := parseDateTime(opts.after)
		if err != nil {
			return fmt.Errorf("invalid --after value: %w", err)
		}
		filter.Start = &t
	}
	if opts.before != "" {
		t, err := parseDateTime(opts.before)
		if err != nil {
			return fmt.Errorf("invalid --before value: %w", err)
		}
		filter.End = &t
	}

	// Default to next 30 days if no time range specified
	if filter.Start == nil && filter.End == nil {
		now := time.Now().Truncate(24 * time.Hour)
		future := now.AddDate(0, 0, 30)
		filter.Start = &now
		filter.End = &future
	}

	filter.Summary = opts.summary
	filter.Location = opts.location
	filter.Status = opts.status

	var allEvents []caldav.Event

	if calPath != "" {
		events, err := client.ListEvents(calPath, filter)
		if err != nil {
			return fmt.Errorf("failed to list events: %w", err)
		}
		allEvents = events
	} else {
		// Search all calendars
		calendars, err := client.GetCalendars()
		if err != nil {
			return fmt.Errorf("failed to list calendars: %w", err)
		}
		for _, cal := range calendars {
			events, err := client.ListEvents(cal.Path, filter)
			if err != nil {
				continue
			}
			allEvents = append(allEvents, events...)
		}
	}

	// Sort by start time
	sort.Slice(allEvents, func(i, j int) bool {
		if opts.ascending {
			return allEvents[i].Start.Before(allEvents[j].Start)
		}
		return allEvents[i].Start.After(allEvents[j].Start)
	})

	// Apply limit
	if opts.limit > 0 && len(allEvents) > opts.limit {
		allEvents = allEvents[:opts.limit]
	}

	if len(allEvents) == 0 {
		fmt.Fprintln(stderr, "No events found")
		return nil
	}

	if opts.quiet {
		for _, ev := range allEvents {
			fmt.Fprintln(out, ev.UID)
		}
		return nil
	}

	fields := opts.fields
	if fields == nil {
		fields = []string{"uid", "summary", "start", "end", "location"}
	}

	switch opts.format {
	case FormatJSON:
		return writeEventJSON(out, allEvents, fields)
	case FormatJSONL:
		return writeEventJSONL(out, allEvents, fields)
	case FormatTable:
		return writeEventTable(out, allEvents, fields)
	default: // plain
		return writeEventPlain(out, allEvents, fields)
	}
}

func eventFieldValue(ev caldav.Event, field string) interface{} {
	switch field {
	case "uid":
		return ev.UID
	case "summary":
		return ev.Summary
	case "start":
		if ev.AllDay {
			return ev.Start.Format("2006-01-02")
		}
		return ev.Start.Format(time.RFC3339)
	case "end":
		if ev.AllDay {
			return ev.End.Format("2006-01-02")
		}
		return ev.End.Format(time.RFC3339)
	case "location":
		return ev.Location
	case "status":
		return ev.Status
	case "allDay":
		return ev.AllDay
	case "recurring":
		return ev.Recurring
	case "recurrenceId":
		return ev.RecurrenceID
	case "recurRule", "recurrence":
		return ev.RecurRule
	case "path":
		return ev.Path
	default:
		return ""
	}
}

func writeEventPlain(out io.Writer, events []caldav.Event, fields []string) error {
	var rows [][]string
	for _, ev := range events {
		var row []string
		for _, f := range fields {
			row = append(row, outputValueString(eventFieldValue(ev, f)))
		}
		rows = append(rows, row)
	}
	return writePlain(out, rows)
}

func writeEventTable(out io.Writer, events []caldav.Event, fields []string) error {
	var rows [][]string
	for _, ev := range events {
		var row []string
		for _, f := range fields {
			row = append(row, outputValueString(eventFieldValue(ev, f)))
		}
		rows = append(rows, row)
	}
	return writeTable(out, fields, rows)
}

func writeEventJSON(out io.Writer, events []caldav.Event, fields []string) error {
	result := make([]map[string]interface{}, 0, len(events))
	for _, ev := range events {
		obj := make(map[string]interface{})
		for _, f := range fields {
			obj[f] = eventFieldValue(ev, f)
		}
		result = append(result, obj)
	}
	return writeJSON(out, result)
}

func writeEventJSONL(out io.Writer, events []caldav.Event, fields []string) error {
	items := make([]map[string]interface{}, 0, len(events))
	for _, ev := range events {
		obj := make(map[string]interface{})
		for _, f := range fields {
			obj[f] = eventFieldValue(ev, f)
		}
		items = append(items, obj)
	}
	return writeJSONL(out, items)
}

// parseDateTime parses a date/time string with an ISO 8601 cascade.
func parseDateTime(s string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse %q (expected YYYY-MM-DD, YYYY-MM-DDThh:mm:ss, or RFC3339)", s)
}

func init() {
	eventListCmd.Flags().String("calendar", "", "filter by calendar name or path")
	eventListCmd.Flags().String("after", "", "show events after date (YYYY-MM-DD or RFC3339)")
	eventListCmd.Flags().String("before", "", "show events before date (YYYY-MM-DD or RFC3339)")
	eventListCmd.Flags().Int("limit", 0, "maximum number of results")
	eventListCmd.Flags().Bool("ascending", false, "sort oldest first")
	eventListCmd.Flags().String("summary", "", "filter by summary (substring match)")
	eventListCmd.Flags().String("location", "", "filter by location (substring match)")
	eventListCmd.Flags().String("status", "", "filter by status (substring match)")
	eventListCmd.Flags().StringP("fields", "f", "", "comma-separated list of fields (available: "+strings.Join(eventListFields, ", ")+")")
	eventCmd.AddCommand(eventListCmd)
}
