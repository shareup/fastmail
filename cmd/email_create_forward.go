package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// emailCreateForwardOptions holds options for the email create forward command.
type emailCreateForwardOptions struct {
	to      []string
	body    string
	subject string
	from    string
	dryRun  bool
	attach  []string
}

var emailCreateForwardCmd = &cobra.Command{
	Use:   "forward <id>",
	Short: "Create a draft forward",
	Long:  `Create a draft forward of an email without sending it.`,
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
		subject, _ := cmd.Flags().GetString("subject")
		from, _ := cmd.Flags().GetString("from")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		attach, _ := cmd.Flags().GetStringSlice("attach")
		opts := emailCreateForwardOptions{to: to, body: body, subject: subject, from: from, dryRun: dryRun, attach: attach}
		return runEmailCreateForward(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
	},
}

// runEmailCreateForward is the testable implementation of email create forward.
func runEmailCreateForward(client JMAPClient, out, stderr io.Writer, originalID string, opts emailCreateForwardOptions) error {
	if len(opts.to) == 0 {
		return fmt.Errorf("at least one --to recipient is required")
	}

	original, err := client.GetEmail(originalID, nil)
	if err != nil {
		return fmt.Errorf("failed to get original email: %w", err)
	}
	if original == nil {
		return fmt.Errorf("email %s not found", originalID)
	}

	email := buildForwardEmail(original, parseAddressList(opts.to), opts.body, opts.subject)

	// Set From as raw address (no identity resolution)
	if opts.from != "" {
		email.From = parseAddressList([]string{opts.from})
	}

	// Upload attachments
	if len(opts.attach) > 0 {
		if opts.dryRun {
			fmt.Fprintln(stderr, "Would create draft forward:")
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
		fmt.Fprintln(stderr, "Would create draft forward:")
		fmt.Fprintf(stderr, "  To: %s\n", formatAddresses(email.To))
		fmt.Fprintf(stderr, "  Subject: %s\n", email.Subject)
		return nil
	}

	draftID, err := client.CreateDraft(email)
	if err != nil {
		return fmt.Errorf("failed to create draft forward: %w", err)
	}

	fmt.Fprintln(out, draftID)
	return nil
}

func init() {
	emailCreateForwardCmd.Flags().StringSlice("to", nil, "recipient email address (repeatable, required)")
	emailCreateForwardCmd.Flags().String("body", "", "additional text to include")
	emailCreateForwardCmd.Flags().String("subject", "", "override the forwarded subject line")
	emailCreateForwardCmd.Flags().String("from", "", "sender address")
	emailCreateForwardCmd.Flags().Bool("dry-run", false, "show what would be created without executing")
	emailCreateForwardCmd.Flags().StringSlice("attach", nil, "attach file (repeatable)")
	emailCreateCmd.AddCommand(emailCreateForwardCmd)
}
