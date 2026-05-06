package cmd

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// eventUpdateOptions holds options for the event update command.
type eventUpdateOptions struct {
	summary     string
	start       string
	end         string
	location    string
	description string
	status      string
	allDay      bool
	calendar    string
	inputJSON   string
	dryRun      bool
}

var eventUpdateCmd = &cobra.Command{
	Use:   "update <uid>",
	Short: "Update an event",
	Long:  `Update an existing calendar event. Only specified fields are changed.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		if schema, _ := cmd.Flags().GetBool("schema"); schema {
			fmt.Fprintln(cmd.OutOrStdout(), eventUpdateSchema)
			return nil
		}
		summary, _ := cmd.Flags().GetString("summary")
		start, _ := cmd.Flags().GetString("start")
		end, _ := cmd.Flags().GetString("end")
		location, _ := cmd.Flags().GetString("location")
		description, _ := cmd.Flags().GetString("description")
		status, _ := cmd.Flags().GetString("status")
		allDay, _ := cmd.Flags().GetBool("all-day")
		calendar, _ := cmd.Flags().GetString("calendar")
		inputJSON, _ := cmd.Flags().GetString("input-json")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		opts := eventUpdateOptions{
			summary:     summary,
			start:       start,
			end:         end,
			location:    location,
			description: description,
			status:      status,
			allDay:      allDay,
			calendar:    calendar,
			inputJSON:   inputJSON,
			dryRun:      dryRun,
		}
		if dryRun {
			return runEventUpdate(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runEventUpdate(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
	},
}

// runEventUpdate is the testable implementation of event update.
func runEventUpdate(client CalDAVClient, out, stderr io.Writer, uid string, opts eventUpdateOptions) error {
	input := eventInput{
		Summary:     opts.summary,
		Description: opts.description,
		Location:    opts.location,
		Status:      opts.status,
		Start:       opts.start,
		End:         opts.end,
		AllDay:      opts.allDay,
	}
	if opts.inputJSON != "" {
		decoded, err := decodeEventJSON(opts.inputJSON)
		if err != nil {
			return fmt.Errorf("invalid --input-json: %w", err)
		}
		input = decoded
	}

	data, err := normalizeEventInput(input, false)
	if err != nil {
		return err
	}

	if opts.dryRun {
		fmt.Fprintf(stderr, "Would update event %s\n", uid)
		if opts.calendar != "" {
			fmt.Fprintf(stderr, "  Calendar: %s\n", describeCalendarTarget(opts.calendar))
		}
		if data.Summary != "" {
			fmt.Fprintf(stderr, "  Summary: %s\n", data.Summary)
		}
		if !data.Start.IsZero() {
			fmt.Fprintf(stderr, "  Start: %s\n", data.Start.Format("2006-01-02T15:04:05Z07:00"))
		}
		if !data.End.IsZero() {
			fmt.Fprintf(stderr, "  End: %s\n", data.End.Format("2006-01-02T15:04:05Z07:00"))
		}
		return nil
	}

	var calPath string
	if opts.calendar != "" {
		path, err := resolveCalendarPath(client, opts.calendar)
		if err != nil {
			return err
		}
		calPath = path
	}

	if err := client.UpdateEvent(calPath, uid, data); err != nil {
		return fmt.Errorf("failed to update event: %w", err)
	}

	fmt.Fprintf(stderr, "Updated event %s\n", uid)
	return nil
}

var eventUpdateSchema = `{
  "type": "object",
  "description": "Partial update — only specified fields are changed",
  "properties": {
    "summary": {"type": "string", "description": "Event title"},
    "description": {"type": "string", "description": "Event description"},
    "location": {"type": "string", "description": "Event location"},
    "status": {"type": "string", "enum": ["TENTATIVE", "CONFIRMED", "CANCELLED"]},
    "start": {"type": "string", "description": "Start time (RFC3339, YYYY-MM-DDThh:mm:ss, or YYYY-MM-DD)"},
    "end": {"type": "string", "description": "End time (RFC3339, YYYY-MM-DDThh:mm:ss, or YYYY-MM-DD)"},
    "allDay": {"type": "boolean", "description": "All-day event (typically use YYYY-MM-DD for start/end)"},
    "attendees": {"type": "array", "items": {"type": "string"}, "description": "Attendee email addresses"}
  }
}`

func init() {
	eventUpdateCmd.Flags().String("summary", "", "event summary/title")
	eventUpdateCmd.Flags().String("start", "", "start time (YYYY-MM-DD or ISO 8601)")
	eventUpdateCmd.Flags().String("end", "", "end time (YYYY-MM-DD or ISO 8601)")
	eventUpdateCmd.Flags().String("location", "", "event location")
	eventUpdateCmd.Flags().String("description", "", "event description")
	eventUpdateCmd.Flags().String("status", "", "event status (TENTATIVE, CONFIRMED, CANCELLED)")
	eventUpdateCmd.Flags().Bool("all-day", false, "all-day event")
	eventUpdateCmd.Flags().String("calendar", "", "calendar name or path")
	eventUpdateCmd.Flags().String("input-json", "", "partial event update as JSON")
	eventUpdateCmd.Flags().Bool("schema", false, "print JSON schema and exit")
	eventUpdateCmd.Flags().Bool("dry-run", false, "show what would be changed without executing")
	eventCmd.AddCommand(eventUpdateCmd)
}
