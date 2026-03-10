package cmd

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/shareup/fastmail/internal/jmap"
	"github.com/spf13/cobra"
)

// emailListFields are the available fields for email list output.
var emailListFields = []string{
	"id", "threadId", "from", "to", "cc", "subject", "receivedAt", "sentAt",
	"size", "preview", "hasAttachment", "unread", "flagged", "draft", "mailboxIds",
}

// emailListOptions holds options for the email list command.
type emailListOptions struct {
	format        OutputFormat
	fields        []string
	quiet         bool
	mailbox       string
	from          string
	to            string
	cc            string
	bcc           string
	subject       string
	text          string
	after         string
	before        string
	unread        *bool
	flagged       *bool
	hasAttachment *bool
	limit         int
	offset        int
	sort          string
	ascending     bool
}

var emailListCmd = &cobra.Command{
	Use:   "list",
	Short: "List emails",
	Long:  `List and filter emails from your Fastmail account.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		fieldsStr, _ := cmd.Flags().GetString("fields")
		fields, err := parseFields(fieldsStr, emailListFields)
		if err != nil {
			return err
		}
		mailbox, _ := cmd.Flags().GetString("mailbox")
		from, _ := cmd.Flags().GetString("from")
		to, _ := cmd.Flags().GetString("to")
		cc, _ := cmd.Flags().GetString("cc")
		bcc, _ := cmd.Flags().GetString("bcc")
		subject, _ := cmd.Flags().GetString("subject")
		text, _ := cmd.Flags().GetString("text")
		after, _ := cmd.Flags().GetString("after")
		before, _ := cmd.Flags().GetString("before")
		limit, _ := cmd.Flags().GetInt("limit")
		offset, _ := cmd.Flags().GetInt("offset")
		sortStr, _ := cmd.Flags().GetString("sort")
		ascending, _ := cmd.Flags().GetBool("ascending")
		var unread, flagged *bool
		if cmd.Flags().Changed("unread") {
			v, _ := cmd.Flags().GetBool("unread")
			unread = &v
		}
		if cmd.Flags().Changed("flagged") {
			v, _ := cmd.Flags().GetBool("flagged")
			flagged = &v
		}
		var hasAttachment *bool
		if cmd.Flags().Changed("has-attachment") {
			v, _ := cmd.Flags().GetBool("has-attachment")
			hasAttachment = &v
		}
		opts := emailListOptions{
			format:        resolveFormat(outputFormat, isStdoutTerminal),
			fields:        fields,
			quiet:         quiet,
			mailbox:       mailbox,
			from:          from,
			to:            to,
			cc:            cc,
			bcc:           bcc,
			subject:       subject,
			text:          text,
			after:         after,
			before:        before,
			unread:        unread,
			flagged:       flagged,
			hasAttachment: hasAttachment,
			limit:         limit,
			offset:        offset,
			sort:          sortStr,
			ascending:     ascending,
		}
		return runEmailList(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
	},
}

// runEmailList is the testable implementation of email list.
func runEmailList(client JMAPClient, out, stderr io.Writer, opts emailListOptions) error {
	queryOpts := jmap.EmailQueryOptions{
		AccountID:     client.AccountID(),
		From:          opts.from,
		To:            opts.to,
		CC:            opts.cc,
		BCC:           opts.bcc,
		Subject:       opts.subject,
		Text:          opts.text,
		Limit:         opts.limit,
		Offset:        opts.offset,
		Unread:        opts.unread,
		Flagged:       opts.flagged,
		HasAttachment: opts.hasAttachment,
	}

	if opts.sort != "" {
		queryOpts.SortField = opts.sort
	}

	if opts.ascending {
		queryOpts.SortAsc = true
	}

	if opts.after != "" {
		t, err := time.Parse("2006-01-02", opts.after)
		if err != nil {
			return fmt.Errorf("invalid --after date (expected YYYY-MM-DD): %w", err)
		}
		queryOpts.After = &t
	}
	if opts.before != "" {
		t, err := time.Parse("2006-01-02", opts.before)
		if err != nil {
			return fmt.Errorf("invalid --before date (expected YYYY-MM-DD): %w", err)
		}
		queryOpts.Before = &t
	}

	// Resolve mailbox name to ID
	if opts.mailbox != "" {
		mbID, err := resolveMailboxID(client, opts.mailbox)
		if err != nil {
			return err
		}
		queryOpts.MailboxID = mbID
	}

	ids, _, err := client.QueryEmails(queryOpts)
	if err != nil {
		return fmt.Errorf("failed to query emails: %w", err)
	}

	if len(ids) == 0 {
		fmt.Fprintln(stderr, "No emails found")
		return nil
	}

	if opts.quiet {
		for _, id := range ids {
			fmt.Fprintln(out, id)
		}
		return nil
	}

	// Determine which properties to fetch
	fields := opts.fields
	if fields == nil {
		fields = []string{"id", "from", "subject", "receivedAt", "unread"}
	}

	props := emailFieldsToProperties(fields)
	emails, err := client.GetEmails(ids, props)
	if err != nil {
		return fmt.Errorf("failed to get emails: %w", err)
	}

	if err := validateFetchedEmails(ids, emails); err != nil {
		return err
	}

	// Build ID→index map for ordering
	idOrder := make(map[string]int)
	for i, id := range ids {
		idOrder[id] = i
	}

	// Sort emails by query order
	sorted := make([]jmap.Email, len(emails))
	copy(sorted, emails)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if idOrder[sorted[i].ID] > idOrder[sorted[j].ID] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	switch opts.format {
	case FormatJSON:
		return writeEmailJSON(out, sorted, fields)
	case FormatJSONL:
		return writeEmailJSONL(out, sorted, fields)
	case FormatTable:
		return writeEmailTable(out, sorted, fields)
	default: // plain
		return writeEmailPlain(out, sorted, fields)
	}
}

func emailFieldsToProperties(fields []string) []string {
	propMap := map[string]string{
		"id":            "id",
		"threadId":      "threadId",
		"from":          "from",
		"to":            "to",
		"cc":            "cc",
		"subject":       "subject",
		"receivedAt":    "receivedAt",
		"sentAt":        "sentAt",
		"size":          "size",
		"preview":       "preview",
		"hasAttachment": "hasAttachment",
		"unread":        "keywords",
		"flagged":       "keywords",
		"draft":         "keywords",
		"mailboxIds":    "mailboxIds",
	}

	seen := make(map[string]bool)
	var props []string
	for _, f := range fields {
		if p, ok := propMap[f]; ok && !seen[p] {
			seen[p] = true
			props = append(props, p)
		}
	}
	return props
}

func validateFetchedEmails(ids []string, emails []jmap.Email) error {
	if len(emails) != len(ids) {
		return fmt.Errorf("email list mismatch: query returned %d ids but Email/get returned %d emails", len(ids), len(emails))
	}

	expected := make(map[string]bool, len(ids))
	for _, id := range ids {
		expected[id] = true
	}

	seen := make(map[string]bool, len(emails))
	for _, email := range emails {
		if !expected[email.ID] {
			return fmt.Errorf("email list mismatch: Email/get returned unexpected id %q", email.ID)
		}
		if seen[email.ID] {
			return fmt.Errorf("email list mismatch: Email/get returned duplicate id %q", email.ID)
		}
		seen[email.ID] = true
	}

	for _, id := range ids {
		if !seen[id] {
			return fmt.Errorf("email list mismatch: Email/get did not return id %q", id)
		}
	}

	return nil
}

func emailFieldValue(e jmap.Email, field string) interface{} {
	switch field {
	case "id":
		return e.ID
	case "threadId":
		return e.ThreadID
	case "from":
		return formatAddresses(e.From)
	case "to":
		return formatAddresses(e.To)
	case "cc":
		return formatAddresses(e.CC)
	case "subject":
		return e.Subject
	case "receivedAt":
		return e.ReceivedAt.Format(time.RFC3339)
	case "sentAt":
		if e.SentAt != nil {
			return e.SentAt.Format(time.RFC3339)
		}
		return ""
	case "size":
		return e.Size
	case "preview":
		return e.Preview
	case "hasAttachment":
		return e.HasAttachment
	case "unread":
		return e.IsUnread()
	case "flagged":
		return e.IsFlagged()
	case "draft":
		return e.IsDraft()
	case "mailboxIds":
		var ids []string
		for id := range e.MailboxIDs {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		return ids
	default:
		return ""
	}
}

func formatAddresses(addrs []jmap.EmailAddress) string {
	if len(addrs) == 0 {
		return ""
	}
	var parts []string
	for _, a := range addrs {
		parts = append(parts, a.String())
	}
	return strings.Join(parts, ", ")
}

func writeEmailPlain(out io.Writer, emails []jmap.Email, fields []string) error {
	var rows [][]string
	for _, e := range emails {
		var row []string
		for _, f := range fields {
			row = append(row, outputValueString(emailFieldValue(e, f)))
		}
		rows = append(rows, row)
	}
	return writePlain(out, rows)
}

func writeEmailTable(out io.Writer, emails []jmap.Email, fields []string) error {
	var rows [][]string
	for _, e := range emails {
		var row []string
		for _, f := range fields {
			row = append(row, outputValueString(emailFieldValue(e, f)))
		}
		rows = append(rows, row)
	}
	return writeTable(out, fields, rows)
}

func writeEmailJSON(out io.Writer, emails []jmap.Email, fields []string) error {
	result := make([]map[string]interface{}, 0, len(emails))
	for _, e := range emails {
		obj := make(map[string]interface{})
		for _, f := range fields {
			obj[f] = emailFieldValue(e, f)
		}
		result = append(result, obj)
	}
	return writeJSON(out, result)
}

func writeEmailJSONL(out io.Writer, emails []jmap.Email, fields []string) error {
	items := make([]map[string]interface{}, 0, len(emails))
	for _, e := range emails {
		obj := make(map[string]interface{})
		for _, f := range fields {
			obj[f] = emailFieldValue(e, f)
		}
		items = append(items, obj)
	}
	return writeJSONL(out, items)
}

func init() {
	emailListCmd.Flags().String("mailbox", "", "filter by mailbox name, role, or ID")
	emailListCmd.Flags().String("from", "", "filter by sender")
	emailListCmd.Flags().String("to", "", "filter by recipient")
	emailListCmd.Flags().String("cc", "", "filter by CC recipient")
	emailListCmd.Flags().String("bcc", "", "filter by BCC recipient")
	emailListCmd.Flags().String("subject", "", "filter by subject")
	emailListCmd.Flags().String("text", "", "full-text search")
	emailListCmd.Flags().String("after", "", "filter emails after date (YYYY-MM-DD)")
	emailListCmd.Flags().String("before", "", "filter emails before date (YYYY-MM-DD)")
	emailListCmd.Flags().Bool("unread", false, "filter unread emails only")
	emailListCmd.Flags().Bool("flagged", false, "filter flagged emails only")
	emailListCmd.Flags().Bool("has-attachment", false, "filter emails with attachments")
	emailListCmd.Flags().Int("limit", 20, "maximum number of results")
	emailListCmd.Flags().Int("offset", 0, "number of results to skip")
	emailListCmd.Flags().String("sort", "receivedAt", "sort field")
	emailListCmd.Flags().Bool("ascending", false, "sort in ascending order")
	emailListCmd.Flags().StringP("fields", "f", "", "comma-separated list of fields (available: "+strings.Join(emailListFields, ", ")+")")
	emailCmd.AddCommand(emailListCmd)
}
