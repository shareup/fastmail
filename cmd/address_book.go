package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	"github.com/shareup/fastmail/internal/caldav"
	"github.com/spf13/cobra"
)

var addressBookCmd = &cobra.Command{
	Use:     "address-book",
	Aliases: []string{"ab"},
	Short:   "Manage address books",
	Long:    `List, create, delete, and rename Fastmail CardDAV address books.`,
}

var addressBookListFields = []string{"id", "name", "path", "description"}

type addressBookListOptions struct {
	format OutputFormat
	fields []string
	quiet  bool
}

var addressBookListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all address books",
	Long:  `List all CardDAV address books in your Fastmail account.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		fieldsStr, _ := cmd.Flags().GetString("fields")
		fields, err := parseFields(fieldsStr, addressBookListFields)
		if err != nil {
			return err
		}
		return runAddressBookList(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), addressBookListOptions{
			format: resolveFormat(outputFormat, isStdoutTerminal),
			fields: fields,
			quiet:  quiet,
		})
	},
}

var addressBookCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create an address book",
	Long:  `Create a new CardDAV address book.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return runAddressBookCreate(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], true)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runAddressBookCreate(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], false)
	},
}

var addressBookRenameCmd = &cobra.Command{
	Use:   "rename <id-or-path-or-name> <new-name>",
	Short: "Rename an address book",
	Long:  `Rename an address book. The address book can be specified by path, name, or path identifier.`,
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return runAddressBookRename(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], args[1], true)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runAddressBookRename(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], args[1], false)
	},
}

var addressBookDeleteCmd = &cobra.Command{
	Use:   "delete <id-or-path-or-name>",
	Short: "Delete an address book",
	Long:  `Delete an address book and all contacts in it.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		force, _ := cmd.Flags().GetBool("force")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return runAddressBookDelete(nil, os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], force, true, isStdinTerminal)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runAddressBookDelete(client, os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], force, false, isStdinTerminal)
	},
}

func runAddressBookList(client CalDAVClient, out, stderr io.Writer, opts addressBookListOptions) error {
	books, err := client.GetAddressBooks()
	if err != nil {
		return fmt.Errorf("failed to list address books: %w", err)
	}
	if len(books) == 0 {
		fmt.Fprintln(stderr, "No address books found")
		return nil
	}
	if opts.quiet {
		for _, book := range books {
			fmt.Fprintln(out, book.Path)
		}
		return nil
	}

	fields := opts.fields
	if fields == nil {
		fields = []string{"name", "path", "description"}
	}
	switch opts.format {
	case FormatJSON:
		return writeAddressBookJSON(out, books, fields)
	case FormatJSONL:
		return writeAddressBookJSONL(out, books, fields)
	case FormatTable:
		return writeAddressBookTable(out, books, fields)
	default:
		return writeAddressBookPlain(out, books, fields)
	}
}

func runAddressBookCreate(client CalDAVClient, out, stderr io.Writer, name string, dryRun bool) error {
	displayName, _, err := caldav.NormalizeAddressBookCreateName(name)
	if err != nil {
		return err
	}
	if dryRun {
		fmt.Fprintf(stderr, "Would create address book %q\n", displayName)
		return nil
	}
	path, err := client.CreateAddressBook(displayName)
	if err != nil {
		return fmt.Errorf("failed to create address book: %w", err)
	}
	fmt.Fprintln(out, path)
	return nil
}

func runAddressBookRename(client CalDAVClient, out, stderr io.Writer, nameOrPath, newName string, dryRun bool) error {
	if err := validateAddressBookTarget(nameOrPath); err != nil {
		return err
	}
	displayName, err := normalizeAddressBookDisplayName(newName)
	if err != nil {
		return err
	}
	if dryRun {
		fmt.Fprintf(stderr, "Would rename address book %q to %q\n", nameOrPath, displayName)
		return nil
	}
	path, err := resolveAddressBookPath(client, nameOrPath)
	if err != nil {
		return err
	}
	if err := client.RenameAddressBook(path, displayName); err != nil {
		return fmt.Errorf("failed to rename address book: %w", err)
	}
	fmt.Fprintf(stderr, "Renamed address book to %q\n", displayName)
	return nil
}

func runAddressBookDelete(client CalDAVClient, stdin io.Reader, out, stderr io.Writer, nameOrPath string, force, dryRun bool, isTerminal func() bool) error {
	if err := validateAddressBookTarget(nameOrPath); err != nil {
		return err
	}
	if dryRun {
		fmt.Fprintf(stderr, "Would delete address book %s\n", nameOrPath)
		return nil
	}
	path, err := resolveAddressBookPath(client, nameOrPath)
	if err != nil {
		return err
	}
	if !force {
		fmt.Fprintf(stderr, "Delete address book %q and all its contacts?\n", nameOrPath)
		if err := requireConfirmation(stdin, stderr, isTerminal); err != nil {
			return err
		}
	}
	if err := client.DeleteAddressBook(path); err != nil {
		return fmt.Errorf("failed to delete address book: %w", err)
	}
	fmt.Fprintf(stderr, "Deleted address book %q\n", nameOrPath)
	return nil
}

func addressBookFieldValue(book caldav.AddressBook, field string) interface{} {
	switch field {
	case "id":
		return addressBookPathID(book.Path)
	case "name":
		return book.Name
	case "path":
		return book.Path
	case "description":
		return book.Description
	default:
		return ""
	}
}

func writeAddressBookPlain(out io.Writer, books []caldav.AddressBook, fields []string) error {
	rows := make([][]string, 0, len(books))
	for _, book := range books {
		row := make([]string, 0, len(fields))
		for _, field := range fields {
			row = append(row, outputValueString(addressBookFieldValue(book, field)))
		}
		rows = append(rows, row)
	}
	return writePlain(out, rows)
}

func writeAddressBookTable(out io.Writer, books []caldav.AddressBook, fields []string) error {
	rows := make([][]string, 0, len(books))
	for _, book := range books {
		row := make([]string, 0, len(fields))
		for _, field := range fields {
			row = append(row, outputValueString(addressBookFieldValue(book, field)))
		}
		rows = append(rows, row)
	}
	return writeTable(out, fields, rows)
}

func writeAddressBookJSON(out io.Writer, books []caldav.AddressBook, fields []string) error {
	result := make([]map[string]interface{}, 0, len(books))
	for _, book := range books {
		obj := make(map[string]interface{})
		for _, field := range fields {
			obj[field] = addressBookFieldValue(book, field)
		}
		result = append(result, obj)
	}
	return writeJSON(out, result)
}

func writeAddressBookJSONL(out io.Writer, books []caldav.AddressBook, fields []string) error {
	items := make([]map[string]interface{}, 0, len(books))
	for _, book := range books {
		obj := make(map[string]interface{})
		for _, field := range fields {
			obj[field] = addressBookFieldValue(book, field)
		}
		items = append(items, obj)
	}
	return writeJSONL(out, items)
}

func normalizeAddressBookDisplayName(name string) (string, error) {
	displayName, _, err := caldav.NormalizeAddressBookCreateName(name)
	return displayName, err
}

func validateAddressBookTarget(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("address book identifier or path cannot be empty")
	}
	if strings.Contains(value, "..") || strings.ContainsAny(value, `\%?#`) {
		return fmt.Errorf("address book identifier or path %q contains reserved path characters", value)
	}
	if strings.IndexFunc(value, func(r rune) bool { return unicode.IsControl(r) }) >= 0 {
		return fmt.Errorf("address book identifier or path %q contains control characters", value)
	}
	return nil
}

func addressBookPathID(path string) string {
	path = strings.TrimSuffix(path, "/")
	if idx := strings.LastIndex(path, "/"); idx >= 0 {
		return path[idx+1:]
	}
	return path
}

func init() {
	addressBookListCmd.Flags().StringP("fields", "f", "", "comma-separated list of fields (available: "+strings.Join(addressBookListFields, ", ")+")")
	addressBookCreateCmd.Flags().Bool("dry-run", false, "show what would be created without executing")
	addressBookRenameCmd.Flags().Bool("dry-run", false, "show what would be done without executing")
	addressBookDeleteCmd.Flags().BoolP("force", "f", false, "skip confirmation prompt")
	addressBookDeleteCmd.Flags().Bool("dry-run", false, "show what would be deleted without executing")
	addressBookCmd.AddCommand(addressBookListCmd)
	addressBookCmd.AddCommand(addressBookCreateCmd)
	addressBookCmd.AddCommand(addressBookRenameCmd)
	addressBookCmd.AddCommand(addressBookDeleteCmd)
	rootCmd.AddCommand(addressBookCmd)
}
