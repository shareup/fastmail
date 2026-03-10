package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/shareup/fastmail/internal/jmap"
	"github.com/spf13/cobra"
)

var emailReplyCmd = &cobra.Command{
	Use:   "reply <id>",
	Short: "Reply to an email",
	Long:  `Reply to an email. Fetches the original and sets reply headers.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		body, _ := cmd.Flags().GetString("body")
		if body == "" && !isStdinTerminal() {
			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				return fmt.Errorf("failed to read body from stdin: %w", err)
			}
			body = strings.TrimRight(string(data), "\n")
		}
		all, _ := cmd.Flags().GetBool("all")
		from, _ := cmd.Flags().GetString("from")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		attach, _ := cmd.Flags().GetStringSlice("attach")
		opts := emailReplyOptions{body: body, all: all, from: from, dryRun: dryRun, attach: attach}
		return runEmailReply(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
	},
}

// emailReplyOptions holds options for the email reply command.
type emailReplyOptions struct {
	body   string
	all    bool
	from   string
	dryRun bool
	attach []string
}

// buildReplyEmail builds a reply EmailForSend from the original.
// Does NOT resolve identity or set From — caller handles that.
func buildReplyEmail(original *jmap.Email, body string, replyAll bool) jmap.EmailForSend {
	var email jmap.EmailForSend

	// Set To: reply to sender
	if len(original.ReplyTo) > 0 {
		email.To = original.ReplyTo
	} else {
		email.To = original.From
	}

	// Reply-all: include original To and CC
	if replyAll {
		email.CC = append(email.CC, original.To...)
		email.CC = append(email.CC, original.CC...)
	}

	// Subject: Re: prefix
	email.Subject = original.Subject
	if !strings.HasPrefix(strings.ToLower(email.Subject), "re:") {
		email.Subject = "Re: " + email.Subject
	}

	// References and In-Reply-To
	if len(original.MessageID) > 0 {
		email.InReplyTo = original.MessageID
		email.References = append(original.References, original.MessageID...)
	}

	// Body: quote the original
	originalBody := getEmailBody(original)
	if originalBody != "" {
		quotedBody := quoteText(originalBody)
		if body != "" {
			body = body + "\n\n" + quotedBody
		} else {
			body = "\n\n" + quotedBody
		}
	}

	if body != "" {
		email.TextBody = []jmap.BodyPart{{PartID: "body", Type: "text/plain"}}
		email.BodyValues = map[string]jmap.BodyValue{
			"body": {Value: body},
		}
	}

	return email
}

// runEmailReply is the testable implementation of email reply.
func runEmailReply(client JMAPClient, out, stderr io.Writer, originalID string, opts emailReplyOptions) error {
	// Fetch the original email
	original, err := client.GetEmail(originalID, nil)
	if err != nil {
		return fmt.Errorf("failed to get original email: %w", err)
	}
	if original == nil {
		return fmt.Errorf("email %s not found", originalID)
	}

	email := buildReplyEmail(original, opts.body, opts.all)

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
	if opts.all {
		senderEmail := ""
		if len(email.From) > 0 {
			senderEmail = email.From[0].Email
		}
		email.CC = normalizeReplyAllRecipients(email.To, email.CC, senderEmail)
	}

	// Upload attachments
	if len(opts.attach) > 0 {
		if opts.dryRun {
			fmt.Fprintln(stderr, "Would send reply:")
			fmt.Fprintf(stderr, "  To: %s\n", formatAddresses(email.To))
			if len(email.CC) > 0 {
				fmt.Fprintf(stderr, "  Cc: %s\n", formatAddresses(email.CC))
			}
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
		fmt.Fprintln(stderr, "Would send reply:")
		fmt.Fprintf(stderr, "  To: %s\n", formatAddresses(email.To))
		if len(email.CC) > 0 {
			fmt.Fprintf(stderr, "  Cc: %s\n", formatAddresses(email.CC))
		}
		fmt.Fprintf(stderr, "  Subject: %s\n", email.Subject)
		return nil
	}

	sentID, err := client.SendEmail(email, identityID)
	if err != nil {
		return fmt.Errorf("failed to send reply: %w", err)
	}

	// Best-effort: mark original as answered
	if err := client.SetEmailKeywords([]string{originalID}, map[string]bool{"$answered": true}); err != nil {
		fmt.Fprintf(stderr, "Warning: failed to mark original as answered: %v\n", err)
	}

	fmt.Fprintln(out, sentID)
	return nil
}

// quoteText prefixes each line with "> ".
func quoteText(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = "> " + line
	}
	return strings.Join(lines, "\n")
}

func normalizeReplyAllRecipients(to, cc []jmap.EmailAddress, senderEmail string) []jmap.EmailAddress {
	seen := make(map[string]bool, len(to)+1)
	for _, addr := range to {
		key := strings.ToLower(addr.Email)
		if key == "" {
			continue
		}
		seen[key] = true
	}
	if senderEmail != "" {
		seen[strings.ToLower(senderEmail)] = true
	}

	var normalized []jmap.EmailAddress
	for _, addr := range cc {
		key := strings.ToLower(addr.Email)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		normalized = append(normalized, addr)
	}
	return normalized
}

func init() {
	emailReplyCmd.Flags().String("body", "", "reply body text")
	emailReplyCmd.Flags().Bool("all", false, "reply to all recipients")
	emailReplyCmd.Flags().String("from", "", "sender identity (email address)")
	emailReplyCmd.Flags().Bool("dry-run", false, "show what would be sent without sending")
	emailReplyCmd.Flags().StringSlice("attach", nil, "attach file (repeatable)")
	emailCmd.AddCommand(emailReplyCmd)
}
