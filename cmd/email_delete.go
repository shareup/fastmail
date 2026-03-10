package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

var emailDeleteCmd = &cobra.Command{
	Use:   "delete <id...>",
	Short: "Delete emails",
	Long: `Delete one or more emails by moving them to Trash.

Use --permanent to permanently destroy emails (requires confirmation).`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		permanent, _ := cmd.Flags().GetBool("permanent")
		force, _ := cmd.Flags().GetBool("force")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		return runEmailDelete(client, os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr(), args, permanent, force, dryRun, isStdinTerminal)
	},
}

// runEmailDelete is the testable implementation of email delete.
func runEmailDelete(client JMAPClient, stdin io.Reader, out, stderr io.Writer, ids []string, permanent, force, dryRun bool, isTerminal func() bool) error {
	if permanent {
		return runEmailDeletePermanent(client, stdin, out, stderr, ids, force, dryRun, isTerminal)
	}
	return runEmailDeleteToTrash(client, out, stderr, ids, dryRun)
}

func runEmailDeleteToTrash(client JMAPClient, out, stderr io.Writer, ids []string, dryRun bool) error {
	if dryRun {
		for _, id := range ids {
			fmt.Fprintf(stderr, "Would move %s to Trash\n", id)
		}
		return nil
	}

	// Find the Trash mailbox
	trashID, err := resolveMailboxID(client, "trash")
	if err != nil {
		return fmt.Errorf("failed to find Trash mailbox: %w", err)
	}

	mailboxIDs := map[string]bool{trashID: true}
	if err := client.SetEmailMailboxes(ids, mailboxIDs); err != nil {
		return fmt.Errorf("failed to move emails to Trash: %w", err)
	}
	for _, id := range ids {
		fmt.Fprintf(stderr, "Moved %s to Trash\n", id)
	}

	return nil
}

func runEmailDeletePermanent(client JMAPClient, stdin io.Reader, out, stderr io.Writer, ids []string, force, dryRun bool, isTerminal func() bool) error {
	if dryRun {
		for _, id := range ids {
			fmt.Fprintf(stderr, "Would permanently delete %s\n", id)
		}
		return nil
	}

	if !force {
		fmt.Fprintf(stderr, "Permanently delete %d email(s)? This cannot be undone.\n", len(ids))
		for _, id := range ids {
			fmt.Fprintf(stderr, "  - %s\n", id)
		}
		if err := requireConfirmation(stdin, stderr, isTerminal); err != nil {
			return err
		}
	}

	if err := client.DestroyEmails(ids); err != nil {
		return fmt.Errorf("failed to permanently delete emails: %w", err)
	}

	for _, id := range ids {
		fmt.Fprintf(stderr, "Permanently deleted %s\n", id)
	}
	return nil
}

func init() {
	emailDeleteCmd.Flags().Bool("permanent", false, "permanently destroy emails (cannot be undone)")
	emailDeleteCmd.Flags().BoolP("force", "f", false, "skip confirmation prompt")
	emailDeleteCmd.Flags().Bool("dry-run", false, "show what would be done without executing")
	emailCmd.AddCommand(emailDeleteCmd)
}
