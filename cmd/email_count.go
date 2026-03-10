package cmd

import (
	"fmt"
	"io"
	"time"

	"github.com/shareup/fastmail/internal/jmap"
	"github.com/spf13/cobra"
)

var emailCountCmd = &cobra.Command{
	Use:   "count",
	Short: "Count emails matching filters",
	Long:  `Count emails matching the given filter criteria without fetching bodies.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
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
		var unread, flagged *bool
		if cmd.Flags().Changed("unread") {
			v, _ := cmd.Flags().GetBool("unread")
			unread = &v
		}
		if cmd.Flags().Changed("flagged") {
			v, _ := cmd.Flags().GetBool("flagged")
			flagged = &v
		}
		opts := emailCountOptions{
			mailbox: mailbox,
			from:    from,
			to:      to,
			cc:      cc,
			bcc:     bcc,
			subject: subject,
			text:    text,
			after:   after,
			before:  before,
			unread:  unread,
			flagged: flagged,
		}
		return runEmailCount(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
	},
}

// emailCountOptions holds options for the email count command.
type emailCountOptions struct {
	mailbox string
	from    string
	to      string
	cc      string
	bcc     string
	subject string
	text    string
	after   string
	before  string
	unread  *bool
	flagged *bool
}

// runEmailCount is the testable implementation of email count.
func runEmailCount(client JMAPClient, out, stderr io.Writer, opts emailCountOptions) error {
	queryOpts := jmap.EmailQueryOptions{
		AccountID: client.AccountID(),
		From:      opts.from,
		To:        opts.to,
		CC:        opts.cc,
		BCC:       opts.bcc,
		Subject:   opts.subject,
		Text:      opts.text,
		Limit:     0, // We only need the count
		Unread:    opts.unread,
		Flagged:   opts.flagged,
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

	if opts.mailbox != "" {
		mbID, err := resolveMailboxID(client, opts.mailbox)
		if err != nil {
			return err
		}
		queryOpts.MailboxID = mbID
	}

	_, total, err := client.QueryEmails(queryOpts)
	if err != nil {
		return fmt.Errorf("failed to count emails: %w", err)
	}

	fmt.Fprintln(out, total)
	return nil
}

func init() {
	emailCountCmd.Flags().String("mailbox", "", "filter by mailbox name, role, or ID")
	emailCountCmd.Flags().String("from", "", "filter by sender")
	emailCountCmd.Flags().String("to", "", "filter by recipient")
	emailCountCmd.Flags().String("cc", "", "filter by CC recipient")
	emailCountCmd.Flags().String("bcc", "", "filter by BCC recipient")
	emailCountCmd.Flags().String("subject", "", "filter by subject")
	emailCountCmd.Flags().String("text", "", "full-text search")
	emailCountCmd.Flags().String("after", "", "filter emails after date (YYYY-MM-DD)")
	emailCountCmd.Flags().String("before", "", "filter emails before date (YYYY-MM-DD)")
	emailCountCmd.Flags().Bool("unread", false, "count unread emails only")
	emailCountCmd.Flags().Bool("flagged", false, "count flagged emails only")
	emailCmd.AddCommand(emailCountCmd)
}
