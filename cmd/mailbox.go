package cmd

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/shareup/fastmail/internal/jmap"
	"github.com/spf13/cobra"
)

// mailboxListFields are the available fields for mailbox list output.
var mailboxListFields = []string{"id", "name", "role", "parent", "total", "unread", "sort-order"}

// mailboxListOptions holds options for the mailbox list command.
type mailboxListOptions struct {
	format OutputFormat
	fields []string
	quiet  bool
}

var mailboxCmd = &cobra.Command{
	Use:     "mailbox",
	Aliases: []string{"folder"},
	Short:   "Manage mailboxes",
	Long:    `List, create, and delete Fastmail mailboxes (folders).`,
}

var mailboxListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all mailboxes",
	Long:  `List all mailboxes with message counts.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		fieldsStr, _ := cmd.Flags().GetString("fields")
		fields, err := parseFields(fieldsStr, mailboxListFields)
		if err != nil {
			return err
		}
		opts := mailboxListOptions{
			format: resolveFormat(outputFormat, isStdoutTerminal),
			fields: fields,
			quiet:  quiet,
		}
		return runMailboxList(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
	},
}

var mailboxCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a mailbox",
	Long:  `Create a new mailbox (folder).`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		parent, _ := cmd.Flags().GetString("parent")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		var parentID *string
		if parent != "" {
			parentID = &parent
		}
		return runMailboxCreate(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], parentID, dryRun)
	},
}

var mailboxDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a mailbox",
	Long:  `Delete a mailbox and optionally all its emails.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		force, _ := cmd.Flags().GetBool("force")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		return runMailboxDelete(client, os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], force, dryRun, isStdinTerminal)
	},
}

// runMailboxList is the testable implementation of mailbox list.
func runMailboxList(client JMAPClient, out, stderr io.Writer, opts mailboxListOptions) error {
	mailboxes, err := client.GetMailboxes()
	if err != nil {
		return fmt.Errorf("failed to list mailboxes: %w", err)
	}

	if len(mailboxes) == 0 {
		fmt.Fprintln(stderr, "No mailboxes found")
		return nil
	}

	// Sort by sort order then name
	sort.Slice(mailboxes, func(i, j int) bool {
		if mailboxes[i].SortOrder != mailboxes[j].SortOrder {
			return mailboxes[i].SortOrder < mailboxes[j].SortOrder
		}
		return mailboxes[i].Name < mailboxes[j].Name
	})

	if opts.quiet {
		for _, mb := range mailboxes {
			fmt.Fprintln(out, mb.ID)
		}
		return nil
	}

	fields := opts.fields
	if fields == nil {
		fields = []string{"name", "role", "unread", "total"}
	}

	// Build parent map for name lookup
	parentMap := make(map[string]string)
	for _, mb := range mailboxes {
		parentMap[mb.ID] = mb.Name
	}

	switch opts.format {
	case FormatJSON:
		return writeMailboxJSON(out, mailboxes, fields, parentMap)
	case FormatJSONL:
		return writeMailboxJSONL(out, mailboxes, fields, parentMap)
	case FormatTable:
		return writeMailboxTable(out, mailboxes, fields, parentMap)
	default: // plain
		return writeMailboxPlain(out, mailboxes, fields, parentMap)
	}
}

func mailboxFieldString(mb jmap.Mailbox, field string, parentMap map[string]string) string {
	return outputValueString(mailboxFieldValue(mb, field, parentMap))
}

func mailboxFieldValue(mb jmap.Mailbox, field string, parentMap map[string]string) interface{} {
	switch field {
	case "id":
		return mb.ID
	case "name":
		return mb.Name
	case "role":
		if mb.Role != nil {
			return *mb.Role
		}
		return ""
	case "parent":
		if mb.ParentID != nil {
			if name, ok := parentMap[*mb.ParentID]; ok {
				return name
			}
			return *mb.ParentID
		}
		return ""
	case "total":
		return mb.TotalEmails
	case "unread":
		return mb.UnreadEmails
	case "sort-order":
		return mb.SortOrder
	default:
		return ""
	}
}

func writeMailboxPlain(out io.Writer, mailboxes []jmap.Mailbox, fields []string, parentMap map[string]string) error {
	var rows [][]string
	for _, mb := range mailboxes {
		var row []string
		for _, f := range fields {
			row = append(row, mailboxFieldString(mb, f, parentMap))
		}
		rows = append(rows, row)
	}
	return writePlain(out, rows)
}

func writeMailboxTable(out io.Writer, mailboxes []jmap.Mailbox, fields []string, parentMap map[string]string) error {
	var rows [][]string
	for _, mb := range mailboxes {
		var row []string
		for _, f := range fields {
			row = append(row, mailboxFieldString(mb, f, parentMap))
		}
		rows = append(rows, row)
	}
	return writeTable(out, fields, rows)
}

func writeMailboxJSON(out io.Writer, mailboxes []jmap.Mailbox, fields []string, parentMap map[string]string) error {
	result := make([]map[string]interface{}, 0, len(mailboxes))
	for _, mb := range mailboxes {
		obj := make(map[string]interface{})
		for _, f := range fields {
			obj[f] = mailboxFieldValue(mb, f, parentMap)
		}
		result = append(result, obj)
	}
	return writeJSON(out, result)
}

func writeMailboxJSONL(out io.Writer, mailboxes []jmap.Mailbox, fields []string, parentMap map[string]string) error {
	items := make([]map[string]interface{}, 0, len(mailboxes))
	for _, mb := range mailboxes {
		obj := make(map[string]interface{})
		for _, f := range fields {
			obj[f] = mailboxFieldValue(mb, f, parentMap)
		}
		items = append(items, obj)
	}
	return writeJSONL(out, items)
}

// runMailboxCreate is the testable implementation of mailbox create.
func runMailboxCreate(client JMAPClient, out, stderr io.Writer, name string, parentID *string, dryRun bool) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("mailbox name cannot be empty")
	}

	if dryRun {
		fmt.Fprintf(stderr, "Would create mailbox %q\n", name)
		return nil
	}

	id, err := client.CreateMailbox(name, parentID)
	if err != nil {
		return fmt.Errorf("failed to create mailbox: %w", err)
	}

	fmt.Fprintln(out, id)
	return nil
}

// runMailboxDelete is the testable implementation of mailbox delete.
func runMailboxDelete(client JMAPClient, stdin io.Reader, out, stderr io.Writer, id string, force, dryRun bool, isTerminal func() bool) error {
	if dryRun {
		fmt.Fprintf(stderr, "Would delete mailbox %s\n", id)
		return nil
	}

	if !force {
		fmt.Fprintf(stderr, "Delete mailbox %s and all its emails?\n", id)
		if err := requireConfirmation(stdin, stderr, isTerminal); err != nil {
			return err
		}
	}

	if err := client.DestroyMailbox(id); err != nil {
		return fmt.Errorf("failed to delete mailbox: %w", err)
	}

	fmt.Fprintf(stderr, "Deleted mailbox %s\n", id)
	return nil
}

var mailboxRenameCmd = &cobra.Command{
	Use:   "rename <id-or-name> <new-name>",
	Short: "Rename a mailbox",
	Long:  `Rename a mailbox. The mailbox can be specified by name, role, or ID.`,
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		return runMailboxRename(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], args[1], dryRun)
	},
}

// runMailboxRename is the testable implementation of mailbox rename.
func runMailboxRename(client JMAPClient, out, stderr io.Writer, nameOrID, newName string, dryRun bool) error {
	newName = strings.TrimSpace(newName)
	if newName == "" {
		return fmt.Errorf("new mailbox name cannot be empty")
	}

	id, err := resolveMailboxID(client, nameOrID)
	if err != nil {
		return err
	}

	if dryRun {
		fmt.Fprintf(stderr, "Would rename mailbox %s to %q\n", nameOrID, newName)
		return nil
	}

	if err := client.RenameMailbox(id, newName); err != nil {
		return fmt.Errorf("failed to rename mailbox: %w", err)
	}

	fmt.Fprintf(stderr, "Renamed mailbox to %q\n", newName)
	return nil
}

func init() {
	mailboxListCmd.Flags().StringP("fields", "f", "", "comma-separated list of fields (available: "+strings.Join(mailboxListFields, ", ")+")")
	mailboxCreateCmd.Flags().String("parent", "", "parent mailbox ID")
	mailboxCreateCmd.Flags().Bool("dry-run", false, "show what would be created without executing")
	mailboxDeleteCmd.Flags().BoolP("force", "f", false, "skip confirmation prompt")
	mailboxDeleteCmd.Flags().Bool("dry-run", false, "show what would be deleted without executing")
	mailboxRenameCmd.Flags().Bool("dry-run", false, "show what would be done without executing")
	mailboxCmd.AddCommand(mailboxListCmd)
	mailboxCmd.AddCommand(mailboxCreateCmd)
	mailboxCmd.AddCommand(mailboxDeleteCmd)
	mailboxCmd.AddCommand(mailboxRenameCmd)
	rootCmd.AddCommand(mailboxCmd)
}

// resolveMailboxID resolves a mailbox name or role to its ID.
// It first checks if the input is already a valid ID, then tries to match
// by name (case-insensitive) or role.
func resolveMailboxID(client JMAPClient, nameOrID string) (string, error) {
	mailboxes, err := client.GetMailboxes()
	if err != nil {
		return "", fmt.Errorf("failed to list mailboxes: %w", err)
	}

	nameOrIDLower := strings.ToLower(nameOrID)

	// First pass: exact ID match
	for _, mb := range mailboxes {
		if mb.ID == nameOrID {
			return mb.ID, nil
		}
	}

	// Second pass: name match (case-insensitive)
	for _, mb := range mailboxes {
		if strings.ToLower(mb.Name) == nameOrIDLower {
			return mb.ID, nil
		}
	}

	// Third pass: role match
	for _, mb := range mailboxes {
		if mb.Role != nil && strings.ToLower(*mb.Role) == nameOrIDLower {
			return mb.ID, nil
		}
	}

	return "", fmt.Errorf("mailbox %q not found", nameOrID)
}
