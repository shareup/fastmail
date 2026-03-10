package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/shareup/fastmail/internal/jmap"
	"github.com/spf13/cobra"
)

var emailForwardCmd = &cobra.Command{
	Use:   "forward <id>",
	Short: "Forward an email",
	Long:  `Forward an email to new recipients.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		to, _ := cmd.Flags().GetStringSlice("to")
		body, _ := cmd.Flags().GetString("body")
		if body == "" && !isStdinTerminal() {
			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				return fmt.Errorf("failed to read body from stdin: %w", err)
			}
			body = strings.TrimRight(string(data), "\n")
		}
		from, _ := cmd.Flags().GetString("from")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		subject, _ := cmd.Flags().GetString("subject")
		attach, _ := cmd.Flags().GetStringSlice("attach")
		opts := emailForwardOptions{to: to, body: body, from: from, subject: subject, dryRun: dryRun, attach: attach}
		return runEmailForward(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
	},
}

// emailForwardOptions holds options for the email forward command.
type emailForwardOptions struct {
	to      []string
	body    string
	from    string
	subject string
	dryRun  bool
	attach  []string
}

// buildForwardEmail builds a forward EmailForSend from the original.
// Does NOT resolve identity or set From — caller handles that.
func buildForwardEmail(original *jmap.Email, to []jmap.EmailAddress, body, subject string) jmap.EmailForSend {
	var email jmap.EmailForSend
	email.To = to

	// Subject: use override if provided, otherwise Fwd: prefix
	if subject != "" {
		email.Subject = subject
	} else {
		email.Subject = original.Subject
		if !strings.HasPrefix(strings.ToLower(email.Subject), "fwd:") {
			email.Subject = "Fwd: " + email.Subject
		}
	}

	// Body: include original as quote
	originalBody := getEmailBody(original)
	forwardHeader := fmt.Sprintf("---------- Forwarded message ----------\nFrom: %s\nDate: %s\nSubject: %s\nTo: %s\n\n",
		formatAddresses(original.From),
		original.ReceivedAt.Format("Mon, 02 Jan 2006 15:04:05 -0700"),
		original.Subject,
		formatAddresses(original.To),
	)

	if body != "" {
		body = body + "\n\n" + forwardHeader + originalBody
	} else {
		body = "\n\n" + forwardHeader + originalBody
	}

	email.TextBody = []jmap.BodyPart{{PartID: "body", Type: "text/plain"}}
	email.BodyValues = map[string]jmap.BodyValue{
		"body": {Value: body},
	}

	return email
}

// runEmailForward is the testable implementation of email forward.
func runEmailForward(client JMAPClient, out, stderr io.Writer, originalID string, opts emailForwardOptions) error {
	if len(opts.to) == 0 {
		return fmt.Errorf("at least one --to recipient is required")
	}

	// Fetch the original email
	original, err := client.GetEmail(originalID, nil)
	if err != nil {
		return fmt.Errorf("failed to get original email: %w", err)
	}
	if original == nil {
		return fmt.Errorf("email %s not found", originalID)
	}

	email := buildForwardEmail(original, parseAddressList(opts.to), opts.body, opts.subject)

	// Resolve identity
	identityID, err := resolveIdentity(client, opts.from)
	if err != nil {
		return err
	}

	// Set from address
	identities, err := client.GetIdentities()
	if err == nil {
		for _, id := range identities {
			if id.ID == identityID {
				email.From = []jmap.EmailAddress{{Name: id.Name, Email: id.Email}}
				break
			}
		}
	}

	// Upload attachments
	if len(opts.attach) > 0 {
		if opts.dryRun {
			fmt.Fprintln(stderr, "Would forward email:")
			fmt.Fprintf(stderr, "  To: %s\n", formatAddresses(email.To))
			fmt.Fprintf(stderr, "  Subject: %s\n", email.Subject)
			fmt.Fprintf(stderr, "  Attachments: %s\n", strings.Join(opts.attach, ", "))
			return nil
		}
		atts, err := uploadAttachments(client, opts.attach)
		if err != nil {
			return fmt.Errorf("failed to upload attachments: %w", err)
		}
		email.Attachments = append(email.Attachments, atts...)
	}

	if opts.dryRun {
		fmt.Fprintln(stderr, "Would forward email:")
		fmt.Fprintf(stderr, "  To: %s\n", formatAddresses(email.To))
		fmt.Fprintf(stderr, "  Subject: %s\n", email.Subject)
		return nil
	}

	sentID, err := client.SendEmail(email, identityID)
	if err != nil {
		return fmt.Errorf("failed to forward email: %w", err)
	}

	// Best-effort: mark original as forwarded
	if err := client.SetEmailKeywords([]string{originalID}, map[string]bool{"$forwarded": true}); err != nil {
		fmt.Fprintf(stderr, "Warning: failed to mark original as forwarded: %v\n", err)
	}

	fmt.Fprintln(out, sentID)
	return nil
}

func init() {
	emailForwardCmd.Flags().StringSlice("to", nil, "recipient email address (repeatable, required)")
	emailForwardCmd.Flags().String("body", "", "additional text to include")
	emailForwardCmd.Flags().String("subject", "", "override the forwarded subject line")
	emailForwardCmd.Flags().String("from", "", "sender identity (email address)")
	emailForwardCmd.Flags().Bool("dry-run", false, "show what would be sent without sending")
	emailForwardCmd.Flags().StringSlice("attach", nil, "attach file (repeatable)")
	emailCmd.AddCommand(emailForwardCmd)
}
