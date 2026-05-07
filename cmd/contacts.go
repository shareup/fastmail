package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"unicode"

	"github.com/shareup/fastmail/internal/caldav"
	"github.com/spf13/cobra"
)

var contactsCmd = &cobra.Command{
	Use:     "contacts",
	Aliases: []string{"contact"},
	Short:   "Manage contacts",
	Long:    `View, create, and manage Fastmail contacts via CardDAV vCard.`,
}

var contactsListFields = []string{"id", "fullName", "givenName", "familyName", "emails", "phones", "organization", "title", "path"}
var contactsShowFields = append(contactsListFields, "note", "etag")

type contactsListOptions struct {
	format      OutputFormat
	fields      []string
	quiet       bool
	addressBook string
}

type contactsShowOptions struct {
	format      OutputFormat
	fields      []string
	addressBook string
}

type contactsCreateOptions struct {
	fullName     string
	givenName    string
	familyName   string
	emails       []string
	phones       []string
	organization string
	title        string
	note         string
	inputJSON    string
	addressBook  string
	dryRun       bool
}

type contactsUpdateOptions struct {
	fullName     *string
	givenName    *string
	familyName   *string
	emails       *[]string
	phones       *[]string
	organization *string
	title        *string
	note         *string
	inputJSON    string
	addressBook  string
	dryRun       bool
}

type contactInput struct {
	FullName     string   `json:"fullName,omitempty"`
	GivenName    string   `json:"givenName,omitempty"`
	FamilyName   string   `json:"familyName,omitempty"`
	Emails       []string `json:"emails,omitempty"`
	Phones       []string `json:"phones,omitempty"`
	Organization string   `json:"organization,omitempty"`
	Title        string   `json:"title,omitempty"`
	Note         string   `json:"note,omitempty"`
}

type contactPatchInput struct {
	FullName     *string   `json:"fullName,omitempty"`
	GivenName    *string   `json:"givenName,omitempty"`
	FamilyName   *string   `json:"familyName,omitempty"`
	Emails       *[]string `json:"emails,omitempty"`
	Phones       *[]string `json:"phones,omitempty"`
	Organization *string   `json:"organization,omitempty"`
	Title        *string   `json:"title,omitempty"`
	Note         *string   `json:"note,omitempty"`
}

var contactsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List contacts",
	Long:  `List Fastmail contacts.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		fieldsStr, _ := cmd.Flags().GetString("fields")
		fields, err := parseFields(fieldsStr, contactsListFields)
		if err != nil {
			return err
		}
		addressBook, _ := cmd.Flags().GetString("address-book")
		return runContactsList(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), contactsListOptions{
			format:      resolveFormat(outputFormat, isStdoutTerminal),
			fields:      fields,
			quiet:       quiet,
			addressBook: addressBook,
		})
	},
}

func runContactsList(client CalDAVClient, out, stderr io.Writer, opts contactsListOptions) error {
	var addressBookPath string
	if opts.addressBook != "" {
		path, err := resolveAddressBookPath(client, opts.addressBook)
		if err != nil {
			return err
		}
		addressBookPath = path
	}

	contacts, err := client.ListContacts(addressBookPath)
	if err != nil {
		return fmt.Errorf("failed to list contacts: %w", err)
	}
	sort.SliceStable(contacts, func(i, j int) bool {
		left := strings.ToLower(contacts[i].FullName)
		right := strings.ToLower(contacts[j].FullName)
		if left != right {
			return left < right
		}
		return contacts[i].ID < contacts[j].ID
	})

	if len(contacts) == 0 {
		fmt.Fprintln(stderr, "No contacts found")
		return nil
	}
	if opts.quiet {
		for _, contact := range contacts {
			fmt.Fprintln(out, contact.ID)
		}
		return nil
	}

	fields := opts.fields
	if fields == nil {
		fields = []string{"id", "fullName", "emails", "phones"}
	}
	switch opts.format {
	case FormatJSON:
		return writeContactsJSON(out, contacts, fields)
	case FormatJSONL:
		return writeContactsJSONL(out, contacts, fields)
	case FormatTable:
		return writeContactsTable(out, contacts, fields)
	default:
		return writeContactsPlain(out, contacts, fields)
	}
}

var contactsShowCmd = &cobra.Command{
	Use:   "show <id-or-path>",
	Short: "Show contact details",
	Long:  `Show full details of a Fastmail contact.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		fieldsStr, _ := cmd.Flags().GetString("fields")
		var fields []string
		if fieldsStr != "" {
			fields, err = parseFields(fieldsStr, contactsShowFields)
			if err != nil {
				return err
			}
		}
		addressBook, _ := cmd.Flags().GetString("address-book")
		return runContactsShow(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], contactsShowOptions{
			format:      resolveFormat(outputFormat, isStdoutTerminal),
			fields:      fields,
			addressBook: addressBook,
		})
	},
}

func runContactsShow(client CalDAVClient, out, stderr io.Writer, idOrPath string, opts contactsShowOptions) error {
	if err := validateContactIdentifier(idOrPath); err != nil {
		return err
	}
	var addressBookPath string
	if opts.addressBook != "" {
		path, err := resolveAddressBookPath(client, opts.addressBook)
		if err != nil {
			return err
		}
		addressBookPath = path
	}
	contact, err := client.GetContact(addressBookPath, idOrPath)
	if err != nil {
		return fmt.Errorf("failed to get contact: %w", err)
	}
	if contact == nil {
		return fmt.Errorf("contact %s not found", idOrPath)
	}

	switch opts.format {
	case FormatJSON:
		return writeContactShowJSON(out, contact, opts.fields)
	case FormatJSONL:
		return writeContactShowJSONL(out, contact, opts.fields)
	default:
		return writeContactShowText(out, contact, opts.fields)
	}
}

var contactsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a contact",
	Long:  `Create a new Fastmail contact.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		if schema, _ := cmd.Flags().GetBool("schema"); schema {
			fmt.Fprintln(cmd.OutOrStdout(), contactsCreateSchema)
			return nil
		}
		opts := contactsCreateOptionsFromFlags(cmd)
		if opts.dryRun {
			return runContactsCreate(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runContactsCreate(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
	},
}

func runContactsCreate(client CalDAVClient, out, stderr io.Writer, opts contactsCreateOptions) error {
	data, err := contactDataFromCreateOptions(opts)
	if err != nil {
		return err
	}
	if err := validateContactDataStrings(data); err != nil {
		return err
	}
	if opts.dryRun {
		fmt.Fprintln(stderr, "Would create contact:")
		fmt.Fprintf(stderr, "  Address book: %s\n", describeAddressBookTarget(opts.addressBook))
		fmt.Fprintf(stderr, "  Name: %s\n", contactDisplayNameForData(data))
		if len(data.Emails) > 0 {
			fmt.Fprintf(stderr, "  Email: %s\n", strings.Join(data.Emails, ", "))
		}
		return nil
	}

	addressBookPath, err := contactTargetAddressBookPath(client, opts.addressBook)
	if err != nil {
		return err
	}
	id, err := client.CreateContact(addressBookPath, data)
	if err != nil {
		return fmt.Errorf("failed to create contact: %w", err)
	}
	fmt.Fprintln(out, id)
	return nil
}

func contactsCreateOptionsFromFlags(cmd *cobra.Command) contactsCreateOptions {
	fullName, _ := cmd.Flags().GetString("full-name")
	givenName, _ := cmd.Flags().GetString("given-name")
	familyName, _ := cmd.Flags().GetString("family-name")
	emails, _ := cmd.Flags().GetStringArray("email")
	phones, _ := cmd.Flags().GetStringArray("phone")
	organization, _ := cmd.Flags().GetString("organization")
	title, _ := cmd.Flags().GetString("title")
	note, _ := cmd.Flags().GetString("note")
	inputJSON, _ := cmd.Flags().GetString("input-json")
	addressBook, _ := cmd.Flags().GetString("address-book")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	return contactsCreateOptions{
		fullName:     fullName,
		givenName:    givenName,
		familyName:   familyName,
		emails:       emails,
		phones:       phones,
		organization: organization,
		title:        title,
		note:         note,
		inputJSON:    inputJSON,
		addressBook:  addressBook,
		dryRun:       dryRun,
	}
}

func contactDataFromCreateOptions(opts contactsCreateOptions) (caldav.ContactData, error) {
	input := contactInput{
		FullName:     opts.fullName,
		GivenName:    opts.givenName,
		FamilyName:   opts.familyName,
		Emails:       opts.emails,
		Phones:       opts.phones,
		Organization: opts.organization,
		Title:        opts.title,
		Note:         opts.note,
	}
	if opts.inputJSON != "" {
		decoded, err := decodeContactJSON(opts.inputJSON)
		if err != nil {
			return caldav.ContactData{}, fmt.Errorf("invalid --input-json: %w", err)
		}
		input = decoded
	}
	return caldav.ContactData{
		FullName:     input.FullName,
		GivenName:    input.GivenName,
		FamilyName:   input.FamilyName,
		Emails:       input.Emails,
		Phones:       input.Phones,
		Organization: input.Organization,
		Title:        input.Title,
		Note:         input.Note,
	}, nil
}

var contactsUpdateCmd = &cobra.Command{
	Use:   "update <id-or-path>",
	Short: "Update a contact",
	Long:  `Update an existing Fastmail contact. Only specified fields are changed.`,
	Args: func(cmd *cobra.Command, args []string) error {
		if schema, _ := cmd.Flags().GetBool("schema"); schema {
			return nil
		}
		return cobra.ExactArgs(1)(cmd, args)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		if schema, _ := cmd.Flags().GetBool("schema"); schema {
			fmt.Fprintln(cmd.OutOrStdout(), contactsUpdateSchema)
			return nil
		}
		opts := contactsUpdateOptionsFromFlags(cmd)
		if opts.dryRun {
			return runContactsUpdate(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runContactsUpdate(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
	},
}

func runContactsUpdate(client CalDAVClient, out, stderr io.Writer, idOrPath string, opts contactsUpdateOptions) error {
	if err := validateContactIdentifier(idOrPath); err != nil {
		return err
	}
	patch, err := contactPatchFromUpdateOptions(opts)
	if err != nil {
		return err
	}
	if err := validateContactPatchStrings(patch); err != nil {
		return err
	}
	if opts.dryRun {
		fmt.Fprintf(stderr, "Would update contact %s\n", idOrPath)
		if opts.addressBook != "" {
			fmt.Fprintf(stderr, "Address book: %s\n", describeAddressBookTarget(opts.addressBook))
		}
		return nil
	}
	var addressBookPath string
	if opts.addressBook != "" {
		path, err := resolveAddressBookPath(client, opts.addressBook)
		if err != nil {
			return err
		}
		addressBookPath = path
	}
	if err := client.UpdateContact(addressBookPath, idOrPath, patch); err != nil {
		return fmt.Errorf("failed to update contact: %w", err)
	}
	if !quiet {
		fmt.Fprintf(stderr, "Updated contact %s\n", idOrPath)
	}
	return nil
}

func contactsUpdateOptionsFromFlags(cmd *cobra.Command) contactsUpdateOptions {
	opts := contactsUpdateOptions{}
	if cmd.Flags().Changed("full-name") {
		v, _ := cmd.Flags().GetString("full-name")
		opts.fullName = &v
	}
	if cmd.Flags().Changed("given-name") {
		v, _ := cmd.Flags().GetString("given-name")
		opts.givenName = &v
	}
	if cmd.Flags().Changed("family-name") {
		v, _ := cmd.Flags().GetString("family-name")
		opts.familyName = &v
	}
	if cmd.Flags().Changed("email") {
		v, _ := cmd.Flags().GetStringArray("email")
		opts.emails = &v
	}
	if cmd.Flags().Changed("phone") {
		v, _ := cmd.Flags().GetStringArray("phone")
		opts.phones = &v
	}
	if cmd.Flags().Changed("organization") {
		v, _ := cmd.Flags().GetString("organization")
		opts.organization = &v
	}
	if cmd.Flags().Changed("title") {
		v, _ := cmd.Flags().GetString("title")
		opts.title = &v
	}
	if cmd.Flags().Changed("note") {
		v, _ := cmd.Flags().GetString("note")
		opts.note = &v
	}
	opts.inputJSON, _ = cmd.Flags().GetString("input-json")
	opts.addressBook, _ = cmd.Flags().GetString("address-book")
	opts.dryRun, _ = cmd.Flags().GetBool("dry-run")
	return opts
}

func contactPatchFromUpdateOptions(opts contactsUpdateOptions) (caldav.ContactPatch, error) {
	if opts.inputJSON != "" {
		decoded, err := decodeContactPatchJSON(opts.inputJSON)
		if err != nil {
			return caldav.ContactPatch{}, fmt.Errorf("invalid --input-json: %w", err)
		}
		return caldav.ContactPatch{
			FullName:     decoded.FullName,
			GivenName:    decoded.GivenName,
			FamilyName:   decoded.FamilyName,
			Emails:       decoded.Emails,
			Phones:       decoded.Phones,
			Organization: decoded.Organization,
			Title:        decoded.Title,
			Note:         decoded.Note,
		}, nil
	}
	return caldav.ContactPatch{
		FullName:     opts.fullName,
		GivenName:    opts.givenName,
		FamilyName:   opts.familyName,
		Emails:       opts.emails,
		Phones:       opts.phones,
		Organization: opts.organization,
		Title:        opts.title,
		Note:         opts.note,
	}, nil
}

var contactsDeleteCmd = &cobra.Command{
	Use:   "delete <id-or-path...>",
	Short: "Delete contacts",
	Long:  `Delete one or more Fastmail contacts by ID or path.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		addressBook, _ := cmd.Flags().GetString("address-book")
		force, _ := cmd.Flags().GetBool("force")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return runContactsDelete(nil, os.Stdin, cmd.ErrOrStderr(), args, addressBook, force, true, isStdinTerminal)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runContactsDelete(client, os.Stdin, cmd.ErrOrStderr(), args, addressBook, force, false, isStdinTerminal)
	},
}

func runContactsDelete(client CalDAVClient, stdin io.Reader, stderr io.Writer, ids []string, addressBook string, force, dryRun bool, isTerminal func() bool) error {
	for _, id := range ids {
		if err := validateContactIdentifier(id); err != nil {
			return err
		}
	}
	if dryRun {
		for _, id := range ids {
			fmt.Fprintf(stderr, "Would delete contact %s\n", id)
		}
		if addressBook != "" {
			fmt.Fprintf(stderr, "Address book: %s\n", describeAddressBookTarget(addressBook))
		}
		return nil
	}
	var addressBookPath string
	if addressBook != "" {
		path, err := resolveAddressBookPath(client, addressBook)
		if err != nil {
			return err
		}
		addressBookPath = path
	}
	if !force {
		fmt.Fprintf(stderr, "Delete %d contact(s)?\n", len(ids))
		for _, id := range ids {
			fmt.Fprintf(stderr, "  - %s\n", id)
		}
		if err := requireConfirmation(stdin, stderr, isTerminal); err != nil {
			return err
		}
	}
	for _, id := range ids {
		if err := client.DeleteContact(addressBookPath, id); err != nil {
			return fmt.Errorf("failed to delete contact %s: %w", id, err)
		}
		if !quiet {
			fmt.Fprintf(stderr, "Deleted contact %s\n", id)
		}
	}
	return nil
}

var contactsImportCmd = &cobra.Command{
	Use:   "import <file.vcf>",
	Short: "Import a vCard file",
	Long:  `Import a vCard .vcf file into an address book.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		addressBook, _ := cmd.Flags().GetString("address-book")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return runContactsImport(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], addressBook, true)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runContactsImport(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], addressBook, false)
	},
}

func runContactsImport(client CalDAVClient, out, stderr io.Writer, file, addressBook string, dryRun bool) error {
	if err := validateContactFilePath(file); err != nil {
		return err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read %q: %w", file, err)
	}
	if _, err := caldav.DecodeVCard(data); err != nil {
		return fmt.Errorf("failed to parse %q: %w", file, err)
	}
	if dryRun {
		fmt.Fprintf(stderr, "Would import %s into %s\n", file, describeAddressBookTarget(addressBook))
		return nil
	}
	addressBookPath, err := contactTargetAddressBookPath(client, addressBook)
	if err != nil {
		return err
	}
	id, err := client.ImportVCard(addressBookPath, data)
	if err != nil {
		return fmt.Errorf("failed to import %q: %w", file, err)
	}
	if !quiet {
		fmt.Fprintf(stderr, "Imported %s\n", file)
	}
	fmt.Fprintln(out, id)
	return nil
}

var contactsExportCmd = &cobra.Command{
	Use:   "export <id-or-path>",
	Short: "Export a contact as vCard",
	Long:  `Export a Fastmail contact as vCard (.vcf) data to stdout.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		addressBook, _ := cmd.Flags().GetString("address-book")
		return runContactsExport(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], addressBook)
	},
}

func runContactsExport(client CalDAVClient, out, stderr io.Writer, idOrPath, addressBook string) error {
	if err := validateContactIdentifier(idOrPath); err != nil {
		return err
	}
	var addressBookPath string
	if addressBook != "" {
		path, err := resolveAddressBookPath(client, addressBook)
		if err != nil {
			return err
		}
		addressBookPath = path
	}
	data, err := client.ExportVCard(addressBookPath, idOrPath)
	if err != nil {
		return fmt.Errorf("failed to export contact: %w", err)
	}
	_, err = out.Write(data)
	return err
}

func resolveAddressBookPath(client CalDAVClient, nameOrPath string) (string, error) {
	if err := validateAddressBookTarget(nameOrPath); err != nil {
		return "", err
	}
	books, err := client.GetAddressBooks()
	if err != nil {
		return "", fmt.Errorf("failed to list address books: %w", err)
	}
	nameOrPathLower := strings.ToLower(strings.TrimSpace(nameOrPath))
	for _, book := range books {
		if book.Path == nameOrPath || strings.ToLower(strings.TrimSpace(book.Name)) == nameOrPathLower {
			return book.Path, nil
		}
	}
	for _, book := range books {
		if strings.ToLower(addressBookPathID(book.Path)) == nameOrPathLower {
			return book.Path, nil
		}
	}
	names := make([]string, len(books))
	for i, book := range books {
		names[i] = book.Name
	}
	return "", fmt.Errorf("address book %q not found (available: %s)", nameOrPath, strings.Join(names, ", "))
}

func defaultAddressBookPath(client CalDAVClient) (string, error) {
	books, err := client.GetAddressBooks()
	if err != nil {
		return "", fmt.Errorf("failed to list address books: %w", err)
	}
	if len(books) == 0 {
		return "", fmt.Errorf("no address books found")
	}
	for _, book := range books {
		lower := strings.ToLower(book.Name)
		if lower == "contacts" || lower == "default" || lower == "personal" {
			return book.Path, nil
		}
	}
	return books[0].Path, nil
}

func contactTargetAddressBookPath(client CalDAVClient, addressBook string) (string, error) {
	if addressBook != "" {
		return resolveAddressBookPath(client, addressBook)
	}
	return defaultAddressBookPath(client)
}

func validateContactIdentifier(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("contact ID cannot be empty")
	}
	if strings.Contains(value, "..") || strings.ContainsAny(value, `\%?#`) {
		return fmt.Errorf("contact ID or path %q contains reserved path characters", value)
	}
	if strings.IndexFunc(value, func(r rune) bool { return unicode.IsControl(r) }) >= 0 {
		return fmt.Errorf("contact ID or path %q contains control characters", value)
	}
	return nil
}

func validateContactFilePath(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("invalid file path: %q", value)
	}
	if strings.Contains(value, "..") || strings.ContainsAny(value, `\%?#`) {
		return fmt.Errorf("invalid file path: %q", value)
	}
	if strings.IndexFunc(value, func(r rune) bool { return unicode.IsControl(r) }) >= 0 {
		return fmt.Errorf("invalid file path: %q", value)
	}
	return nil
}

func validateContactDataStrings(data caldav.ContactData) error {
	values := []string{data.FullName, data.GivenName, data.FamilyName, data.Organization, data.Title, data.Note}
	values = append(values, data.Emails...)
	values = append(values, data.Phones...)
	return validateContactStrings(values)
}

func validateContactPatchStrings(patch caldav.ContactPatch) error {
	var values []string
	for _, ptr := range []*string{patch.FullName, patch.GivenName, patch.FamilyName, patch.Organization, patch.Title, patch.Note} {
		if ptr != nil {
			values = append(values, *ptr)
		}
	}
	if patch.Emails != nil {
		values = append(values, *patch.Emails...)
	}
	if patch.Phones != nil {
		values = append(values, *patch.Phones...)
	}
	return validateContactStrings(values)
}

func validateContactStrings(values []string) error {
	for _, value := range values {
		if strings.IndexFunc(value, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }) >= 0 {
			return fmt.Errorf("contact field contains control characters")
		}
	}
	return nil
}

func contactFieldValue(contact caldav.Contact, field string) interface{} {
	switch field {
	case "id":
		return contact.ID
	case "fullName":
		return contact.FullName
	case "givenName":
		return contact.GivenName
	case "familyName":
		return contact.FamilyName
	case "emails":
		return contact.Emails
	case "phones":
		return contact.Phones
	case "organization":
		return contact.Organization
	case "title":
		return contact.Title
	case "path":
		return contact.Path
	case "note":
		return contact.Note
	case "etag":
		return contact.ETag
	default:
		return ""
	}
}

func writeContactsPlain(out io.Writer, contacts []caldav.Contact, fields []string) error {
	var rows [][]string
	for _, contact := range contacts {
		var row []string
		for _, field := range fields {
			row = append(row, outputValueString(contactFieldValue(contact, field)))
		}
		rows = append(rows, row)
	}
	return writePlain(out, rows)
}

func writeContactsTable(out io.Writer, contacts []caldav.Contact, fields []string) error {
	var rows [][]string
	for _, contact := range contacts {
		var row []string
		for _, field := range fields {
			row = append(row, outputValueString(contactFieldValue(contact, field)))
		}
		rows = append(rows, row)
	}
	return writeTable(out, fields, rows)
}

func writeContactsJSON(out io.Writer, contacts []caldav.Contact, fields []string) error {
	result := make([]map[string]interface{}, 0, len(contacts))
	for _, contact := range contacts {
		obj := make(map[string]interface{})
		for _, field := range fields {
			obj[field] = contactFieldValue(contact, field)
		}
		result = append(result, obj)
	}
	return writeJSON(out, result)
}

func writeContactsJSONL(out io.Writer, contacts []caldav.Contact, fields []string) error {
	items := make([]map[string]interface{}, 0, len(contacts))
	for _, contact := range contacts {
		obj := make(map[string]interface{})
		for _, field := range fields {
			obj[field] = contactFieldValue(contact, field)
		}
		items = append(items, obj)
	}
	return writeJSONL(out, items)
}

func writeContactShowText(out io.Writer, contact *caldav.Contact, fields []string) error {
	if fields != nil {
		for _, field := range fields {
			fmt.Fprintf(out, "%s: %s\n", field, outputValueString(contactFieldValue(*contact, field)))
		}
		return nil
	}
	fmt.Fprintf(out, "ID: %s\n", contact.ID)
	fmt.Fprintf(out, "Name: %s\n", contact.FullName)
	if contact.GivenName != "" {
		fmt.Fprintf(out, "Given name: %s\n", contact.GivenName)
	}
	if contact.FamilyName != "" {
		fmt.Fprintf(out, "Family name: %s\n", contact.FamilyName)
	}
	if len(contact.Emails) > 0 {
		fmt.Fprintf(out, "Email: %s\n", strings.Join(contact.Emails, ", "))
	}
	if len(contact.Phones) > 0 {
		fmt.Fprintf(out, "Phone: %s\n", strings.Join(contact.Phones, ", "))
	}
	if contact.Organization != "" {
		fmt.Fprintf(out, "Organization: %s\n", contact.Organization)
	}
	if contact.Title != "" {
		fmt.Fprintf(out, "Title: %s\n", contact.Title)
	}
	if contact.Note != "" {
		fmt.Fprintln(out)
		fmt.Fprintln(out, contact.Note)
	}
	return nil
}

func writeContactShowJSON(out io.Writer, contact *caldav.Contact, fields []string) error {
	if fields == nil {
		fields = contactsShowFields
	}
	obj := make(map[string]interface{})
	for _, field := range fields {
		obj[field] = contactFieldValue(*contact, field)
	}
	return writeJSON(out, obj)
}

func writeContactShowJSONL(out io.Writer, contact *caldav.Contact, fields []string) error {
	if fields == nil {
		fields = contactsShowFields
	}
	obj := make(map[string]interface{})
	for _, field := range fields {
		obj[field] = contactFieldValue(*contact, field)
	}
	return writeJSONLine(out, obj)
}

func decodeContactJSON(input string) (contactInput, error) {
	var payload contactInput
	dec := json.NewDecoder(strings.NewReader(input))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&payload); err != nil {
		return contactInput{}, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return contactInput{}, fmt.Errorf("unexpected trailing JSON data")
	}
	return payload, nil
}

func decodeContactPatchJSON(input string) (contactPatchInput, error) {
	var payload contactPatchInput
	dec := json.NewDecoder(strings.NewReader(input))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&payload); err != nil {
		return contactPatchInput{}, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return contactPatchInput{}, fmt.Errorf("unexpected trailing JSON data")
	}
	return payload, nil
}

func contactDisplayNameForData(data caldav.ContactData) string {
	if strings.TrimSpace(data.FullName) != "" {
		return strings.TrimSpace(data.FullName)
	}
	parts := []string{}
	if strings.TrimSpace(data.GivenName) != "" {
		parts = append(parts, strings.TrimSpace(data.GivenName))
	}
	if strings.TrimSpace(data.FamilyName) != "" {
		parts = append(parts, strings.TrimSpace(data.FamilyName))
	}
	if len(parts) > 0 {
		return strings.Join(parts, " ")
	}
	if len(data.Emails) > 0 {
		return data.Emails[0]
	}
	if len(data.Phones) > 0 {
		return data.Phones[0]
	}
	return ""
}

func describeAddressBookTarget(addressBook string) string {
	if addressBook == "" {
		return "default address book"
	}
	return addressBook
}

var contactsCreateSchema = `{
  "type": "object",
  "properties": {
    "fullName": {"type": "string", "description": "Formatted display name"},
    "givenName": {"type": "string", "description": "Given/first name"},
    "familyName": {"type": "string", "description": "Family/last name"},
    "emails": {"type": "array", "items": {"type": "string"}},
    "phones": {"type": "array", "items": {"type": "string"}},
    "organization": {"type": "string"},
    "title": {"type": "string"},
    "note": {"type": "string"}
  },
  "anyOf": [
    {"required": ["fullName"]},
    {"required": ["givenName"]},
    {"required": ["familyName"]},
    {"required": ["emails"]},
    {"required": ["phones"]}
  ]
}`

var contactsUpdateSchema = `{
  "type": "object",
  "description": "Partial update — only specified fields are changed",
  "properties": {
    "fullName": {"type": "string", "description": "Formatted display name"},
    "givenName": {"type": "string", "description": "Given/first name"},
    "familyName": {"type": "string", "description": "Family/last name"},
    "emails": {"type": "array", "items": {"type": "string"}},
    "phones": {"type": "array", "items": {"type": "string"}},
    "organization": {"type": "string"},
    "title": {"type": "string"},
    "note": {"type": "string"}
  }
}`

func init() {
	rootCmd.AddCommand(contactsCmd)

	contactsListCmd.Flags().String("address-book", "", "filter by address book name or path")
	contactsListCmd.Flags().StringP("fields", "f", "", "comma-separated list of fields (available: "+strings.Join(contactsListFields, ", ")+")")
	contactsCmd.AddCommand(contactsListCmd)

	contactsShowCmd.Flags().String("address-book", "", "address book name or path (narrows search)")
	contactsShowCmd.Flags().StringP("fields", "f", "", "comma-separated list of fields (available: "+strings.Join(contactsShowFields, ", ")+")")
	contactsCmd.AddCommand(contactsShowCmd)

	contactsCreateCmd.Flags().String("full-name", "", "contact display name")
	contactsCreateCmd.Flags().String("given-name", "", "contact given/first name")
	contactsCreateCmd.Flags().String("family-name", "", "contact family/last name")
	contactsCreateCmd.Flags().StringArray("email", nil, "contact email address (repeatable)")
	contactsCreateCmd.Flags().StringArray("phone", nil, "contact phone number (repeatable)")
	contactsCreateCmd.Flags().String("organization", "", "contact organization")
	contactsCreateCmd.Flags().String("title", "", "contact job title")
	contactsCreateCmd.Flags().String("note", "", "contact note")
	contactsCreateCmd.Flags().String("address-book", "", "target address book name or path")
	contactsCreateCmd.Flags().String("input-json", "", "full contact as JSON")
	contactsCreateCmd.Flags().Bool("schema", false, "print JSON schema and exit")
	contactsCreateCmd.Flags().Bool("dry-run", false, "show what would be created without executing")
	contactsCmd.AddCommand(contactsCreateCmd)

	contactsUpdateCmd.Flags().String("full-name", "", "contact display name")
	contactsUpdateCmd.Flags().String("given-name", "", "contact given/first name")
	contactsUpdateCmd.Flags().String("family-name", "", "contact family/last name")
	contactsUpdateCmd.Flags().StringArray("email", nil, "contact email address (repeatable; replaces existing emails)")
	contactsUpdateCmd.Flags().StringArray("phone", nil, "contact phone number (repeatable; replaces existing phones)")
	contactsUpdateCmd.Flags().String("organization", "", "contact organization")
	contactsUpdateCmd.Flags().String("title", "", "contact job title")
	contactsUpdateCmd.Flags().String("note", "", "contact note")
	contactsUpdateCmd.Flags().String("address-book", "", "address book name or path")
	contactsUpdateCmd.Flags().String("input-json", "", "partial contact update as JSON")
	contactsUpdateCmd.Flags().Bool("schema", false, "print JSON schema and exit")
	contactsUpdateCmd.Flags().Bool("dry-run", false, "show what would be changed without executing")
	contactsCmd.AddCommand(contactsUpdateCmd)

	contactsDeleteCmd.Flags().String("address-book", "", "address book name or path")
	contactsDeleteCmd.Flags().BoolP("force", "f", false, "skip confirmation prompt")
	contactsDeleteCmd.Flags().Bool("dry-run", false, "show what would be deleted without executing")
	contactsCmd.AddCommand(contactsDeleteCmd)

	contactsImportCmd.Flags().String("address-book", "", "target address book name or path")
	contactsImportCmd.Flags().Bool("dry-run", false, "show what would be done without executing")
	contactsCmd.AddCommand(contactsImportCmd)

	contactsExportCmd.Flags().String("address-book", "", "address book name or path")
	contactsCmd.AddCommand(contactsExportCmd)
}
