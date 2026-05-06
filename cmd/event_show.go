package cmd

import (
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"github.com/shareup/fastmail/internal/caldav"
	"github.com/spf13/cobra"
)

// recurrenceDisplay returns human-readable text for display.
func recurrenceDisplay(ev *caldav.Event) string {
	if ev.RecurRule != "" {
		return caldav.FormatRecurRule(ev.RecurRule)
	}
	if ev.Recurring {
		return "Yes (expanded occurrence)"
	}
	return ""
}

// eventShowFields are the available fields for event show output.
var eventShowFields = append(eventListFields, "description", "organizer", "attendees", "etag", "nextStart", "nextEnd")

// eventShowData holds the master event and optional next occurrence for display.
type eventShowData struct {
	event          *caldav.Event
	nextOccurrence *caldav.Event
}

// eventShowOptions holds options for the event show command.
type eventShowOptions struct {
	format   OutputFormat
	fields   []string
	calendar string
}

var eventShowCmd = &cobra.Command{
	Use:   "show <uid>",
	Short: "Show event details",
	Long:  `Show full details of a calendar event.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		fieldsStr, _ := cmd.Flags().GetString("fields")
		calendar, _ := cmd.Flags().GetString("calendar")
		opts := eventShowOptions{
			format:   resolveFormat(outputFormat, isStdoutTerminal),
			calendar: calendar,
		}
		if fieldsStr != "" {
			fields, err := parseFields(fieldsStr, eventShowFields)
			if err != nil {
				return err
			}
			opts.fields = fields
		}
		return runEventShow(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
	},
}

// runEventShow is the testable implementation of event show.
func runEventShow(client CalDAVClient, out, stderr io.Writer, uid string, opts eventShowOptions) error {
	var calPath string
	if opts.calendar != "" {
		path, err := resolveCalendarPath(client, opts.calendar)
		if err != nil {
			return err
		}
		calPath = path
	}

	ev, err := client.GetEvent(calPath, uid)
	if err != nil {
		return fmt.Errorf("failed to get event: %w", err)
	}
	if ev == nil {
		return fmt.Errorf("event %s not found", uid)
	}

	data := eventShowData{event: ev}

	// Fetch next occurrence for recurring events (non-fatal on error)
	if ev.RecurRule != "" {
		nextCalPath := path.Dir(ev.Path) + "/"
		next, err := client.GetNextOccurrence(nextCalPath, ev.UID)
		if err == nil && next != nil {
			data.nextOccurrence = next
		}
	}

	switch opts.format {
	case FormatJSON:
		return writeEventShowJSON(out, &data, opts.fields)
	case FormatJSONL:
		return writeEventShowJSONL(out, &data, opts.fields)
	default:
		return writeEventShowText(out, &data, opts.fields)
	}
}

func writeEventShowText(out io.Writer, data *eventShowData, fields []string) error {
	ev := data.event
	if fields != nil {
		for _, f := range fields {
			v := eventShowFieldValue(data, f)
			switch val := v.(type) {
			case []string:
				fmt.Fprintf(out, "%s: %s\n", f, strings.Join(val, ", "))
			default:
				fmt.Fprintf(out, "%s: %v\n", f, v)
			}
		}
		return nil
	}

	fmt.Fprintf(out, "UID: %s\n", ev.UID)
	fmt.Fprintf(out, "Summary: %s\n", ev.Summary)

	if ev.AllDay {
		fmt.Fprintf(out, "Start: %s (all day)\n", ev.Start.Format("2006-01-02"))
		fmt.Fprintf(out, "End: %s\n", ev.End.Format("2006-01-02"))
	} else {
		fmt.Fprintf(out, "Start: %s\n", ev.Start.Format(time.RFC3339))
		fmt.Fprintf(out, "End: %s\n", ev.End.Format(time.RFC3339))
	}

	if ev.Location != "" {
		fmt.Fprintf(out, "Location: %s\n", ev.Location)
	}
	if ev.Status != "" {
		fmt.Fprintf(out, "Status: %s\n", ev.Status)
	}
	if ev.Organizer != "" {
		fmt.Fprintf(out, "Organizer: %s\n", ev.Organizer)
	}
	if len(ev.Attendees) > 0 {
		fmt.Fprintf(out, "Attendees: %s\n", strings.Join(ev.Attendees, ", "))
	}
	if ev.RecurRule != "" {
		fmt.Fprintf(out, "Recurrence: %s\n", caldav.FormatRecurRule(ev.RecurRule))
	} else if ev.Recurring {
		fmt.Fprintln(out, "Recurrence: Yes (expanded occurrence)")
	}
	if next := data.nextOccurrence; next != nil {
		if next.AllDay {
			fmt.Fprintf(out, "Next: %s (all day)\n", next.Start.Format("2006-01-02"))
		} else {
			fmt.Fprintf(out, "Next: %s\n", next.Start.Format(time.RFC3339))
		}
	}
	if ev.Description != "" {
		fmt.Fprintln(out)
		fmt.Fprintln(out, ev.Description)
	}
	return nil
}

func eventShowFieldValue(data *eventShowData, field string) interface{} {
	ev := data.event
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
	case "path":
		return ev.Path
	case "description":
		return ev.Description
	case "organizer":
		return ev.Organizer
	case "attendees":
		return ev.Attendees
	case "recurring":
		return ev.Recurring
	case "recurrenceId":
		return ev.RecurrenceID
	case "recurRule", "recurrence":
		return ev.RecurRule
	case "etag":
		return ev.ETag
	case "nextStart":
		if next := data.nextOccurrence; next != nil {
			if next.AllDay {
				return next.Start.Format("2006-01-02")
			}
			return next.Start.Format(time.RFC3339)
		}
		return ""
	case "nextEnd":
		if next := data.nextOccurrence; next != nil {
			if next.AllDay {
				return next.End.Format("2006-01-02")
			}
			return next.End.Format(time.RFC3339)
		}
		return ""
	default:
		return ""
	}
}

func writeEventShowJSON(out io.Writer, data *eventShowData, fields []string) error {
	ev := data.event
	if fields == nil {
		obj := map[string]interface{}{
			"uid":          ev.UID,
			"summary":      ev.Summary,
			"start":        ev.Start.Format(time.RFC3339),
			"end":          ev.End.Format(time.RFC3339),
			"location":     ev.Location,
			"status":       ev.Status,
			"allDay":       ev.AllDay,
			"description":  ev.Description,
			"organizer":    ev.Organizer,
			"attendees":    ev.Attendees,
			"recurRule":    ev.RecurRule,
			"recurring":    ev.Recurring,
			"recurrenceId": ev.RecurrenceID,
			"path":         ev.Path,
			"etag":         ev.ETag,
		}
		if next := data.nextOccurrence; next != nil {
			obj["nextStart"] = next.Start.Format(time.RFC3339)
			obj["nextEnd"] = next.End.Format(time.RFC3339)
		}
		return writeJSON(out, obj)
	}

	obj := make(map[string]interface{})
	for _, f := range fields {
		obj[f] = eventShowFieldValue(data, f)
	}
	return writeJSON(out, obj)
}

func writeEventShowJSONL(out io.Writer, data *eventShowData, fields []string) error {
	ev := data.event
	if fields == nil {
		obj := map[string]interface{}{
			"uid":          ev.UID,
			"summary":      ev.Summary,
			"start":        ev.Start.Format(time.RFC3339),
			"end":          ev.End.Format(time.RFC3339),
			"location":     ev.Location,
			"status":       ev.Status,
			"allDay":       ev.AllDay,
			"description":  ev.Description,
			"organizer":    ev.Organizer,
			"attendees":    ev.Attendees,
			"recurRule":    ev.RecurRule,
			"recurring":    ev.Recurring,
			"recurrenceId": ev.RecurrenceID,
			"path":         ev.Path,
			"etag":         ev.ETag,
		}
		if next := data.nextOccurrence; next != nil {
			obj["nextStart"] = next.Start.Format(time.RFC3339)
			obj["nextEnd"] = next.End.Format(time.RFC3339)
		}
		return writeJSONLine(out, obj)
	}

	obj := make(map[string]interface{})
	for _, f := range fields {
		obj[f] = eventShowFieldValue(data, f)
	}
	return writeJSONLine(out, obj)
}

func init() {
	eventShowCmd.Flags().String("calendar", "", "calendar name or path (narrows search)")
	eventShowCmd.Flags().StringP("fields", "f", "", "comma-separated list of fields (available: "+strings.Join(eventShowFields, ", ")+")")
	eventCmd.AddCommand(eventShowCmd)
}
