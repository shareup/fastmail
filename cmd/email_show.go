package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/shareup/fastmail/internal/jmap"
	"github.com/spf13/cobra"
)

// emailShowOptions holds options for the email show command.
type emailShowOptions struct {
	format OutputFormat
	fields []string
	raw    bool
	html   bool
}

var emailShowCmd = &cobra.Command{
	Use:   "show <id>",
	Short: "Show an email",
	Long:  `Show the full contents of an email.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		fieldsStr, _ := cmd.Flags().GetString("fields")
		raw, _ := cmd.Flags().GetBool("raw")
		html, _ := cmd.Flags().GetBool("html")
		opts := emailShowOptions{
			format: resolveFormat(outputFormat, isStdoutTerminal),
			raw:    raw,
			html:   html,
		}
		if fieldsStr != "" {
			fields, err := parseFields(fieldsStr, emailListFields)
			if err != nil {
				return err
			}
			opts.fields = fields
		}
		return runEmailShow(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
	},
}

// runEmailShow is the testable implementation of email show.
func runEmailShow(client JMAPClient, out, stderr io.Writer, id string, opts emailShowOptions) error {
	email, err := client.GetEmail(id, nil)
	if err != nil {
		return fmt.Errorf("failed to get email: %w", err)
	}
	if email == nil {
		return fmt.Errorf("email %s not found", id)
	}

	if opts.raw {
		return writeJSON(out, email)
	}

	if opts.html {
		htmlBody := getEmailHTMLBody(email)
		if htmlBody == "" {
			fmt.Fprintln(stderr, "No HTML body available, falling back to text")
			htmlBody = getEmailBody(email)
		}
		switch opts.format {
		case FormatJSON, FormatJSONL:
			obj := map[string]interface{}{
				"id":       email.ID,
				"subject":  email.Subject,
				"htmlBody": htmlBody,
			}
			if opts.format == FormatJSONL {
				return writeJSONLine(out, obj)
			}
			return writeJSON(out, obj)
		default:
			fmt.Fprint(out, htmlBody)
			return nil
		}
	}

	switch opts.format {
	case FormatJSON:
		return writeEmailShowJSON(out, email, opts.fields)
	case FormatJSONL:
		return writeEmailShowJSONL(out, email, opts.fields)
	default:
		return writeEmailShowText(out, stderr, email, opts.fields)
	}
}

func writeEmailShowText(out, stderr io.Writer, email *jmap.Email, fields []string) error {
	if fields != nil {
		for _, f := range fields {
			v := emailFieldValue(*email, f)
			switch val := v.(type) {
			case []string:
				fmt.Fprintf(out, "%s: %s\n", f, strings.Join(val, ", "))
			default:
				fmt.Fprintf(out, "%s: %v\n", f, v)
			}
		}
		return nil
	}

	// Headers
	fmt.Fprintf(out, "From: %s\n", formatAddresses(email.From))
	fmt.Fprintf(out, "To: %s\n", formatAddresses(email.To))
	if len(email.CC) > 0 {
		fmt.Fprintf(out, "Cc: %s\n", formatAddresses(email.CC))
	}
	fmt.Fprintf(out, "Subject: %s\n", email.Subject)
	fmt.Fprintf(out, "Date: %s\n", email.ReceivedAt.Format("Mon, 02 Jan 2006 15:04:05 -0700"))
	fmt.Fprintf(out, "ID: %s\n", email.ID)

	// Status flags
	var flags []string
	if email.IsUnread() {
		flags = append(flags, "unread")
	}
	if email.IsFlagged() {
		flags = append(flags, "flagged")
	}
	if email.IsDraft() {
		flags = append(flags, "draft")
	}
	if len(flags) > 0 {
		fmt.Fprintf(out, "Flags: %s\n", strings.Join(flags, ", "))
	}

	fmt.Fprintln(out)

	// Body
	body := getEmailBody(email)

	// Check if body came from preview fallback and email has HTML parts
	hasTextBodyValue := false
	for _, part := range email.TextBody {
		if _, ok := email.BodyValues[part.PartID]; ok {
			hasTextBodyValue = true
			break
		}
	}
	if !hasTextBodyValue && len(email.HTMLBody) > 0 {
		fmt.Fprintln(stderr, "Note: this email has no plain text body. Use --html to view the full content.")
	}

	if body != "" {
		fmt.Fprintln(out, body)
	}

	// Attachments (includes inline non-text parts)
	parts := getDownloadableParts(email)
	if len(parts) > 0 {
		fmt.Fprintln(out)
		fmt.Fprintf(out, "Attachments (%d):\n", len(parts))
		for _, att := range parts {
			name := "(unnamed)"
			if att.Name != nil {
				name = *att.Name
			}
			fmt.Fprintf(out, "  - %s (%s, %d bytes)\n", name, att.Type, att.Size)
		}
	}

	return nil
}

func writeEmailShowJSON(out io.Writer, email *jmap.Email, fields []string) error {
	if fields == nil {
		return writeJSON(out, email)
	}

	obj := make(map[string]interface{})
	for _, f := range fields {
		obj[f] = emailFieldValue(*email, f)
	}
	return writeJSON(out, obj)
}

func writeEmailShowJSONL(out io.Writer, email *jmap.Email, fields []string) error {
	if fields == nil {
		return writeJSONLine(out, email)
	}

	obj := make(map[string]interface{})
	for _, f := range fields {
		obj[f] = emailFieldValue(*email, f)
	}
	return writeJSONLine(out, obj)
}

// getEmailHTMLBody extracts the HTML body from an email.
func getEmailHTMLBody(email *jmap.Email) string {
	for _, part := range email.HTMLBody {
		if bv, ok := email.BodyValues[part.PartID]; ok {
			return bv.Value
		}
	}
	return ""
}

// getEmailBody extracts the text body from an email.
func getEmailBody(email *jmap.Email) string {
	// Try textBody parts first
	for _, part := range email.TextBody {
		if bv, ok := email.BodyValues[part.PartID]; ok {
			return bv.Value
		}
	}
	return email.Preview
}

func init() {
	emailShowCmd.Flags().Bool("raw", false, "output raw JMAP JSON")
	emailShowCmd.Flags().Bool("html", false, "output HTML body instead of text")
	emailShowCmd.Flags().StringP("fields", "f", "", "comma-separated list of fields (available: "+strings.Join(emailListFields, ", ")+")")
	emailCmd.AddCommand(emailShowCmd)
}
