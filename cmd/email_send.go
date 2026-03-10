package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/shareup/fastmail/internal/jmap"
	"github.com/spf13/cobra"
)

// emailSendOptions holds options for the email send command.
type emailSendOptions struct {
	to        []string
	cc        []string
	bcc       []string
	subject   string
	body      string
	from      string
	inputJSON string
	dryRun    bool
	attach    []string
}

var emailSendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send an email",
	Long:  `Compose and send an email.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		if schema, _ := cmd.Flags().GetBool("schema"); schema {
			fmt.Fprintln(cmd.OutOrStdout(), emailSendSchema)
			return nil
		}
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		to, _ := cmd.Flags().GetStringSlice("to")
		cc, _ := cmd.Flags().GetStringSlice("cc")
		bcc, _ := cmd.Flags().GetStringSlice("bcc")
		subject, _ := cmd.Flags().GetString("subject")
		body, _ := cmd.Flags().GetString("body")
		inputJSON, _ := cmd.Flags().GetString("input-json")
		if body == "" && inputJSON == "" && !isStdinTerminal() {
			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				return fmt.Errorf("failed to read body from stdin: %w", err)
			}
			body = strings.TrimRight(string(data), "\n")
		}
		from, _ := cmd.Flags().GetString("from")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		attach, _ := cmd.Flags().GetStringSlice("attach")
		opts := emailSendOptions{
			to:        to,
			cc:        cc,
			bcc:       bcc,
			subject:   subject,
			body:      body,
			from:      from,
			inputJSON: inputJSON,
			dryRun:    dryRun,
			attach:    attach,
		}
		return runEmailSend(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
	},
}

// runEmailSend is the testable implementation of email send.
func runEmailSend(client JMAPClient, out, stderr io.Writer, opts emailSendOptions) error {
	var email jmap.EmailForSend

	if opts.inputJSON != "" {
		if err := json.Unmarshal([]byte(opts.inputJSON), &email); err != nil {
			return fmt.Errorf("invalid --input-json: %w", err)
		}
	} else {
		if len(opts.to) == 0 {
			return fmt.Errorf("at least one --to recipient is required")
		}
		if opts.subject == "" {
			return fmt.Errorf("--subject is required")
		}

		email.To = parseAddressList(opts.to)
		email.CC = parseAddressList(opts.cc)
		email.BCC = parseAddressList(opts.bcc)
		email.Subject = opts.subject

		if opts.body != "" {
			email.TextBody = []jmap.BodyPart{{PartID: "body", Type: "text/plain"}}
			email.BodyValues = map[string]jmap.BodyValue{
				"body": {Value: opts.body},
			}
		}
	}

	// Resolve identity
	identityID, err := resolveIdentity(client, opts.from)
	if err != nil {
		return err
	}

	// Set from address from identity if not already set
	if len(email.From) == 0 {
		identities, err := client.GetIdentities()
		if err == nil {
			for _, id := range identities {
				if id.ID == identityID {
					email.From = []jmap.EmailAddress{{Name: id.Name, Email: id.Email}}
					break
				}
			}
		}
	}

	// Upload attachments
	if len(opts.attach) > 0 {
		if opts.dryRun {
			fmt.Fprintln(stderr, "Would send email:")
			fmt.Fprintf(stderr, "  To: %s\n", formatAddresses(email.To))
			if len(email.CC) > 0 {
				fmt.Fprintf(stderr, "  Cc: %s\n", formatAddresses(email.CC))
			}
			fmt.Fprintf(stderr, "  Subject: %s\n", email.Subject)
			fmt.Fprintf(stderr, "  Identity: %s\n", identityID)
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
		fmt.Fprintln(stderr, "Would send email:")
		fmt.Fprintf(stderr, "  To: %s\n", formatAddresses(email.To))
		if len(email.CC) > 0 {
			fmt.Fprintf(stderr, "  Cc: %s\n", formatAddresses(email.CC))
		}
		fmt.Fprintf(stderr, "  Subject: %s\n", email.Subject)
		fmt.Fprintf(stderr, "  Identity: %s\n", identityID)
		return nil
	}

	sentID, err := client.SendEmail(email, identityID)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	fmt.Fprintln(out, sentID)
	return nil
}

// parseAddressList parses a list of email address strings into EmailAddress structs.
func parseAddressList(addrs []string) []jmap.EmailAddress {
	if len(addrs) == 0 {
		return nil
	}
	var result []jmap.EmailAddress
	for _, addr := range addrs {
		addr = strings.TrimSpace(addr)
		if addr == "" {
			continue
		}
		// Simple parsing: "Name <email>" or just "email"
		if idx := strings.LastIndex(addr, "<"); idx >= 0 {
			name := strings.TrimSpace(addr[:idx])
			email := strings.TrimRight(strings.TrimSpace(addr[idx+1:]), ">")
			result = append(result, jmap.EmailAddress{Name: name, Email: email})
		} else {
			result = append(result, jmap.EmailAddress{Email: addr})
		}
	}
	return result
}

// resolveIdentity finds the identity ID to use for sending.
// If fromEmail is specified, matches against identity emails.
// Otherwise uses the first identity.
func resolveIdentity(client JMAPClient, fromEmail string) (string, error) {
	identities, err := client.GetIdentities()
	if err != nil {
		return "", fmt.Errorf("failed to get identities: %w", err)
	}

	if len(identities) == 0 {
		return "", fmt.Errorf("no sender identities configured")
	}

	if fromEmail != "" {
		fromEmail = strings.ToLower(fromEmail)
		for _, id := range identities {
			if strings.ToLower(id.Email) == fromEmail {
				return id.ID, nil
			}
		}
		return "", fmt.Errorf("no identity found matching %q", fromEmail)
	}

	return identities[0].ID, nil
}

// emailSendSchema is the JSON schema for --input-json.
var emailSendSchema = `{
  "type": "object",
  "properties": {
    "to": {
      "type": "array",
      "items": {"type": "object", "properties": {"name": {"type": "string"}, "email": {"type": "string"}}, "required": ["email"]}
    },
    "cc": {
      "type": "array",
      "items": {"type": "object", "properties": {"name": {"type": "string"}, "email": {"type": "string"}}, "required": ["email"]}
    },
    "bcc": {
      "type": "array",
      "items": {"type": "object", "properties": {"name": {"type": "string"}, "email": {"type": "string"}}, "required": ["email"]}
    },
    "subject": {"type": "string"},
    "textBody": {
      "type": "array",
      "items": {"type": "object", "properties": {"partId": {"type": "string"}, "type": {"type": "string"}}}
    },
    "bodyValues": {
      "type": "object",
      "additionalProperties": {"type": "object", "properties": {"value": {"type": "string"}}}
    },
    "from": {
      "type": "array",
      "items": {"type": "object", "properties": {"name": {"type": "string"}, "email": {"type": "string"}}, "required": ["email"]}
    },
    "inReplyTo": {"type": "array", "items": {"type": "string"}},
    "references": {"type": "array", "items": {"type": "string"}},
    "attachments": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "blobId": {"type": "string"},
          "type": {"type": "string"},
          "name": {"type": "string"},
          "size": {"type": "integer"}
        },
        "required": ["blobId", "type"]
      }
    }
  },
  "required": ["to", "subject"]
}`

func init() {
	emailSendCmd.Flags().StringSlice("to", nil, "recipient email address (repeatable)")
	emailSendCmd.Flags().StringSlice("cc", nil, "CC recipient (repeatable)")
	emailSendCmd.Flags().StringSlice("bcc", nil, "BCC recipient (repeatable)")
	emailSendCmd.Flags().String("subject", "", "email subject")
	emailSendCmd.Flags().String("body", "", "email body text")
	emailSendCmd.Flags().String("from", "", "sender identity (email address)")
	emailSendCmd.Flags().String("input-json", "", "full email as JSON")
	emailSendCmd.Flags().Bool("schema", false, "print JSON schema and exit")
	emailSendCmd.Flags().Bool("dry-run", false, "show what would be sent without sending")
	emailSendCmd.Flags().StringSlice("attach", nil, "attach file (repeatable)")
	emailCmd.AddCommand(emailSendCmd)
}
