package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// emailCreateReplyOptions holds options for the email create reply command.
type emailCreateReplyOptions struct {
	body   string
	all    bool
	from   string
	dryRun bool
	attach []string
}

var emailCreateReplyCmd = &cobra.Command{
	Use:   "reply <id>",
	Short: "Create a draft reply",
	Long:  `Create a draft reply to an email without sending it.`,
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
		opts := emailCreateReplyOptions{body: body, all: all, from: from, dryRun: dryRun, attach: attach}
		return runEmailCreateReply(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
	},
}

// runEmailCreateReply is the testable implementation of email create reply.
func runEmailCreateReply(client JMAPClient, out, stderr io.Writer, originalID string, opts emailCreateReplyOptions) error {
	original, err := client.GetEmail(originalID, nil)
	if err != nil {
		return fmt.Errorf("failed to get original email: %w", err)
	}
	if original == nil {
		return fmt.Errorf("email %s not found", originalID)
	}

	email := buildReplyEmail(original, opts.body, opts.all)

	// Set From as raw address (no identity resolution)
	if opts.from != "" {
		email.From = parseAddressList([]string{opts.from})
	}

	// Upload attachments
	if len(opts.attach) > 0 {
		if opts.dryRun {
			fmt.Fprintln(stderr, "Would create draft reply:")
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
		fmt.Fprintln(stderr, "Would create draft reply:")
		fmt.Fprintf(stderr, "  To: %s\n", formatAddresses(email.To))
		if len(email.CC) > 0 {
			fmt.Fprintf(stderr, "  Cc: %s\n", formatAddresses(email.CC))
		}
		fmt.Fprintf(stderr, "  Subject: %s\n", email.Subject)
		return nil
	}

	draftID, err := client.CreateDraft(email)
	if err != nil {
		return fmt.Errorf("failed to create draft reply: %w", err)
	}

	fmt.Fprintln(out, draftID)
	return nil
}

func init() {
	emailCreateReplyCmd.Flags().String("body", "", "reply body text")
	emailCreateReplyCmd.Flags().Bool("all", false, "reply to all recipients")
	emailCreateReplyCmd.Flags().String("from", "", "sender address")
	emailCreateReplyCmd.Flags().Bool("dry-run", false, "show what would be created without executing")
	emailCreateReplyCmd.Flags().StringSlice("attach", nil, "attach file (repeatable)")
	emailCreateCmd.AddCommand(emailCreateReplyCmd)
}
