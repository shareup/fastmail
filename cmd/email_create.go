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

// emailCreateOptions holds options for the email create command.
type emailCreateOptions struct {
	to        []string
	cc        []string
	bcc       []string
	subject   string
	body      string
	from      string
	mailbox   string
	inputJSON string
	dryRun    bool
	attach    []string
}

var emailCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a draft email",
	Long:  `Create a draft email without sending it.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		if schema, _ := cmd.Flags().GetBool("schema"); schema {
			fmt.Fprintln(cmd.OutOrStdout(), emailCreateSchema)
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
		mailbox, _ := cmd.Flags().GetString("mailbox")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		attach, _ := cmd.Flags().GetStringSlice("attach")
		opts := emailCreateOptions{
			to:        to,
			cc:        cc,
			bcc:       bcc,
			subject:   subject,
			body:      body,
			from:      from,
			mailbox:   mailbox,
			inputJSON: inputJSON,
			dryRun:    dryRun,
			attach:    attach,
		}
		return runEmailCreate(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
	},
}

// runEmailCreate is the testable implementation of email create.
func runEmailCreate(client JMAPClient, out, stderr io.Writer, opts emailCreateOptions) error {
	var email jmap.EmailForSend

	if opts.inputJSON != "" {
		if err := json.Unmarshal([]byte(opts.inputJSON), &email); err != nil {
			return fmt.Errorf("invalid --input-json: %w", err)
		}
	} else {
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

	// Set From as raw address (no identity resolution)
	if opts.from != "" {
		email.From = parseAddressList([]string{opts.from})
	}

	// Resolve mailbox if specified
	if opts.mailbox != "" {
		mbID, err := resolveMailboxID(client, opts.mailbox)
		if err != nil {
			return err
		}
		email.MailboxIDs = map[string]bool{mbID: true}
	}

	// Upload attachments
	if len(opts.attach) > 0 {
		if opts.dryRun {
			fmt.Fprintln(stderr, "Would create draft:")
			if len(email.To) > 0 {
				fmt.Fprintf(stderr, "  To: %s\n", formatAddresses(email.To))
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
		fmt.Fprintln(stderr, "Would create draft:")
		if len(email.To) > 0 {
			fmt.Fprintf(stderr, "  To: %s\n", formatAddresses(email.To))
		}
		fmt.Fprintf(stderr, "  Subject: %s\n", email.Subject)
		return nil
	}

	draftID, err := client.CreateDraft(email)
	if err != nil {
		return fmt.Errorf("failed to create draft: %w", err)
	}

	fmt.Fprintln(out, draftID)
	return nil
}

var emailCreateSchema = `{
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
    "mailboxIds": {
      "type": "object",
      "additionalProperties": {"type": "boolean"}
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
  }
}`

func init() {
	emailCreateCmd.Flags().StringSlice("to", nil, "recipient email address (repeatable)")
	emailCreateCmd.Flags().StringSlice("cc", nil, "CC recipient (repeatable)")
	emailCreateCmd.Flags().StringSlice("bcc", nil, "BCC recipient (repeatable)")
	emailCreateCmd.Flags().String("subject", "", "email subject")
	emailCreateCmd.Flags().String("body", "", "email body text")
	emailCreateCmd.Flags().String("from", "", "sender address")
	emailCreateCmd.Flags().String("mailbox", "", "target mailbox name, role, or ID")
	emailCreateCmd.Flags().String("input-json", "", "full email as JSON")
	emailCreateCmd.Flags().Bool("schema", false, "print JSON schema and exit")
	emailCreateCmd.Flags().Bool("dry-run", false, "show what would be created without executing")
	emailCreateCmd.Flags().StringSlice("attach", nil, "attach file (repeatable)")
	emailCmd.AddCommand(emailCreateCmd)
}
