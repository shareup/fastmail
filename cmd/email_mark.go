package cmd

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

var emailMarkReadCmd = &cobra.Command{
	Use:   "mark-read <id...>",
	Short: "Mark emails as read",
	Long:  `Mark one or more emails as read.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		return runEmailMarkRead(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args, dryRun)
	},
}

var emailMarkUnreadCmd = &cobra.Command{
	Use:   "mark-unread <id...>",
	Short: "Mark emails as unread",
	Long:  `Mark one or more emails as unread.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		return runEmailMarkUnread(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args, dryRun)
	},
}

var emailFlagCmd = &cobra.Command{
	Use:   "flag <id...>",
	Short: "Flag or unflag emails",
	Long:  `Flag one or more emails. Use --unflag to remove the flag.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		unflag, _ := cmd.Flags().GetBool("unflag")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		return runEmailFlag(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args, unflag, dryRun)
	},
}

// runEmailMarkRead is the testable implementation of email mark-read.
func runEmailMarkRead(client JMAPClient, out, stderr io.Writer, ids []string, dryRun bool) error {
	if dryRun {
		for _, id := range ids {
			fmt.Fprintf(stderr, "Would mark %s as read\n", id)
		}
		return nil
	}

	keywords := map[string]bool{"$seen": true}
	if err := client.SetEmailKeywords(ids, keywords); err != nil {
		return fmt.Errorf("failed to mark emails as read: %w", err)
	}

	for _, id := range ids {
		fmt.Fprintf(stderr, "Marked %s as read\n", id)
	}
	return nil
}

// runEmailMarkUnread is the testable implementation of email mark-unread.
func runEmailMarkUnread(client JMAPClient, out, stderr io.Writer, ids []string, dryRun bool) error {
	if dryRun {
		for _, id := range ids {
			fmt.Fprintf(stderr, "Would mark %s as unread\n", id)
		}
		return nil
	}

	// Remove $seen keyword to mark as unread
	keywords := map[string]bool{"$seen": false}
	if err := client.SetEmailKeywords(ids, keywords); err != nil {
		return fmt.Errorf("failed to mark emails as unread: %w", err)
	}

	for _, id := range ids {
		fmt.Fprintf(stderr, "Marked %s as unread\n", id)
	}
	return nil
}

// runEmailFlag is the testable implementation of email flag.
func runEmailFlag(client JMAPClient, out, stderr io.Writer, ids []string, unflag, dryRun bool) error {
	action := "flag"
	if unflag {
		action = "unflag"
	}

	if dryRun {
		for _, id := range ids {
			fmt.Fprintf(stderr, "Would %s %s\n", action, id)
		}
		return nil
	}

	keywords := map[string]bool{"$flagged": !unflag}
	if err := client.SetEmailKeywords(ids, keywords); err != nil {
		return fmt.Errorf("failed to %s emails: %w", action, err)
	}

	past := "Flagged"
	if unflag {
		past = "Unflagged"
	}
	for _, id := range ids {
		fmt.Fprintf(stderr, "%s %s\n", past, id)
	}
	return nil
}

func init() {
	emailMarkReadCmd.Flags().Bool("dry-run", false, "show what would be done without executing")
	emailMarkUnreadCmd.Flags().Bool("dry-run", false, "show what would be done without executing")
	emailFlagCmd.Flags().Bool("unflag", false, "remove flag instead of adding")
	emailFlagCmd.Flags().Bool("dry-run", false, "show what would be done without executing")
	emailCmd.AddCommand(emailMarkReadCmd)
	emailCmd.AddCommand(emailMarkUnreadCmd)
	emailCmd.AddCommand(emailFlagCmd)
}
