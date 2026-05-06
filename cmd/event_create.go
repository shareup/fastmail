package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// eventCreateOptions holds options for the event create command.
type eventCreateOptions struct {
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

var eventCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an event",
	Long:  `Create a new calendar event.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		if schema, _ := cmd.Flags().GetBool("schema"); schema {
			fmt.Fprintln(cmd.OutOrStdout(), eventCreateSchema)
			return nil
		}
		summary, _ := cmd.Flags().GetString("summary")
		start, _ := cmd.Flags().GetString("start")
		end, _ := cmd.Flags().GetString("end")
		location, _ := cmd.Flags().GetString("location")
		description, _ := cmd.Flags().GetString("description")
		inputJSON, _ := cmd.Flags().GetString("input-json")
		if description == "" && inputJSON == "" && !isStdinTerminal() {
			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				return fmt.Errorf("failed to read description from stdin: %w", err)
			}
			description = strings.TrimRight(string(data), "\n")
		}
		status, _ := cmd.Flags().GetString("status")
		allDay, _ := cmd.Flags().GetBool("all-day")
		calendar, _ := cmd.Flags().GetString("calendar")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		opts := eventCreateOptions{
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
			return runEventCreate(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runEventCreate(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
	},
}

// runEventCreate is the testable implementation of event create.
func runEventCreate(client CalDAVClient, out, stderr io.Writer, opts eventCreateOptions) error {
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

	data, err := normalizeEventInput(input, true)
	if err != nil {
		return err
	}

	if opts.dryRun {
		fmt.Fprintln(stderr, "Would create event:")
		fmt.Fprintf(stderr, "  Calendar: %s\n", describeCalendarTarget(opts.calendar))
		fmt.Fprintf(stderr, "  Summary: %s\n", data.Summary)
		if !data.Start.IsZero() {
			fmt.Fprintf(stderr, "  Start: %s\n", data.Start.Format("2006-01-02T15:04:05Z07:00"))
		}
		if !data.End.IsZero() {
			fmt.Fprintf(stderr, "  End: %s\n", data.End.Format("2006-01-02T15:04:05Z07:00"))
		}
		if data.Location != "" {
			fmt.Fprintf(stderr, "  Location: %s\n", data.Location)
		}
		return nil
	}

	// Resolve calendar
	var calPath string
	if opts.calendar != "" {
		path, err := resolveCalendarPath(client, opts.calendar)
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

	uid, err := client.CreateEvent(calPath, data)
	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}

	fmt.Fprintln(out, uid)
	return nil
}

var eventCreateSchema = `{
  "type": "object",
  "properties": {
    "summary": {"type": "string", "description": "Event title"},
    "description": {"type": "string", "description": "Event description"},
    "location": {"type": "string", "description": "Event location"},
    "status": {"type": "string", "enum": ["TENTATIVE", "CONFIRMED", "CANCELLED"]},
    "start": {"type": "string", "description": "Start time (RFC3339, YYYY-MM-DDThh:mm:ss, or YYYY-MM-DD)"},
    "end": {"type": "string", "description": "End time (RFC3339, YYYY-MM-DDThh:mm:ss, or YYYY-MM-DD)"},
    "allDay": {"type": "boolean", "description": "All-day event (typically use YYYY-MM-DD for start/end)"},
    "attendees": {"type": "array", "items": {"type": "string"}, "description": "Attendee email addresses"}
  },
  "required": ["summary", "start", "end"]
}`

func init() {
	eventCreateCmd.Flags().String("summary", "", "event summary/title (required)")
	eventCreateCmd.Flags().String("start", "", "start time (required, YYYY-MM-DD or ISO 8601)")
	eventCreateCmd.Flags().String("end", "", "end time (required, YYYY-MM-DD or ISO 8601)")
	eventCreateCmd.Flags().String("location", "", "event location")
	eventCreateCmd.Flags().String("description", "", "event description")
	eventCreateCmd.Flags().String("status", "", "event status (TENTATIVE, CONFIRMED, CANCELLED)")
	eventCreateCmd.Flags().Bool("all-day", false, "create an all-day event")
	eventCreateCmd.Flags().String("calendar", "", "target calendar name or path")
	eventCreateCmd.Flags().String("input-json", "", "full event as JSON")
	eventCreateCmd.Flags().Bool("schema", false, "print JSON schema and exit")
	eventCreateCmd.Flags().Bool("dry-run", false, "show what would be created without executing")
	eventCmd.AddCommand(eventCreateCmd)
}
