package cmd

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

var emailMoveCmd = &cobra.Command{
	Use:   "move <id> <mailbox>",
	Short: "Move an email to a mailbox",
	Long:  `Move an email to a different mailbox. The mailbox can be specified by name, role, or ID.`,
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		return runEmailMove(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], args[1], dryRun)
	},
}

// runEmailMove is the testable implementation of email move.
func runEmailMove(client JMAPClient, out, stderr io.Writer, emailID, mailbox string, dryRun bool) error {
	mbID, err := resolveMailboxID(client, mailbox)
	if err != nil {
		return err
	}

	if dryRun {
		fmt.Fprintf(stderr, "Would move %s to %s\n", emailID, mailbox)
		return nil
	}

	mailboxIDs := map[string]bool{mbID: true}
	if err := client.SetEmailMailboxes([]string{emailID}, mailboxIDs); err != nil {
		return fmt.Errorf("failed to move email: %w", err)
	}

	fmt.Fprintf(stderr, "Moved %s to %s\n", emailID, mailbox)
	return nil
}

func init() {
	emailMoveCmd.Flags().Bool("dry-run", false, "show what would be done without executing")
	emailCmd.AddCommand(emailMoveCmd)
}
