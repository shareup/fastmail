package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// emailImportOptions holds options for the email import command.
type emailImportOptions struct {
	mailbox string
	dryRun  bool
	quiet   bool
}

var emailImportCmd = &cobra.Command{
	Use:   "import <file...>",
	Short: "Import email messages",
	Long:  `Import RFC 5322 (.eml) email messages into a mailbox.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		mailbox, _ := cmd.Flags().GetString("mailbox")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		opts := emailImportOptions{
			mailbox: mailbox,
			dryRun:  dryRun,
			quiet:   quiet,
		}
		return runEmailImport(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args, opts)
	},
}

// runEmailImport is the testable implementation of email import.
func runEmailImport(client JMAPClient, out, stderr io.Writer, files []string, opts emailImportOptions) error {
	// Resolve mailbox
	mailboxName := opts.mailbox
	if mailboxName == "" {
		mailboxName = "inbox"
	}

	mbID, err := resolveMailboxID(client, mailboxName)
	if err != nil {
		return err
	}

	mailboxIDs := map[string]bool{mbID: true}
	keywords := map[string]bool{"$seen": true}

	for _, file := range files {
		if strings.Contains(file, "..") {
			return fmt.Errorf("invalid file path: %q", file)
		}

		if opts.dryRun {
			fmt.Fprintf(stderr, "Would import %s into %s\n", file, mailboxName)
			continue
		}

		f, err := os.Open(file)
		if err != nil {
			return fmt.Errorf("failed to open %q: %w", file, err)
		}

		resp, err := client.UploadBlob(f, "message/rfc822")
		f.Close()
		if err != nil {
			return fmt.Errorf("failed to upload %q: %w", file, err)
		}

		emailID, err := client.ImportEmail(resp.BlobID, mailboxIDs, keywords)
		if err != nil {
			return fmt.Errorf("failed to import %q: %w", file, err)
		}

		if !opts.quiet {
			fmt.Fprintf(stderr, "Imported %s\n", file)
		}
		fmt.Fprintln(out, emailID)
	}

	return nil
}

func init() {
	emailImportCmd.Flags().String("mailbox", "inbox", "target mailbox name, role, or ID")
	emailImportCmd.Flags().Bool("dry-run", false, "show what would be done without executing")
	emailCmd.AddCommand(emailImportCmd)
}
