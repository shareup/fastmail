package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/shareup/fastmail/internal/jmap"
	"github.com/spf13/cobra"
)

// identityListFields are the available fields for identity list output.
var identityListFields = []string{"id", "name", "email", "replyTo"}

// identityListOptions holds options for the identity list command.
type identityListOptions struct {
	format OutputFormat
	fields []string
	quiet  bool
}

var identityCmd = &cobra.Command{
	Use:   "identity",
	Short: "Manage sender identities",
	Long:  `List and manage sender identities (from-addresses).`,
}

var identityListCmd = &cobra.Command{
	Use:   "list",
	Short: "List sender identities",
	Long:  `List all available sender identities (from-addresses).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newJMAPClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		fieldsStr, _ := cmd.Flags().GetString("fields")
		fields, err := parseFields(fieldsStr, identityListFields)
		if err != nil {
			return err
		}
		opts := identityListOptions{
			format: resolveFormat(outputFormat, isStdoutTerminal),
			fields: fields,
			quiet:  quiet,
		}
		return runIdentityList(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
	},
}

// runIdentityList is the testable implementation of identity list.
func runIdentityList(client JMAPClient, out, stderr io.Writer, opts identityListOptions) error {
	identities, err := client.GetIdentities()
	if err != nil {
		return fmt.Errorf("failed to list identities: %w", err)
	}

	if len(identities) == 0 {
		fmt.Fprintln(stderr, "No identities found")
		return nil
	}

	if opts.quiet {
		for _, id := range identities {
			fmt.Fprintln(out, id.ID)
		}
		return nil
	}

	fields := opts.fields
	if fields == nil {
		fields = []string{"name", "email"}
	}

	switch opts.format {
	case FormatJSON:
		return writeIdentityJSON(out, identities, fields)
	case FormatJSONL:
		return writeIdentityJSONL(out, identities, fields)
	case FormatTable:
		return writeIdentityTable(out, identities, fields)
	default:
		return writeIdentityPlain(out, identities, fields)
	}
}

func identityFieldValue(id jmap.Identity, field string) string {
	switch field {
	case "id":
		return id.ID
	case "name":
		return id.Name
	case "email":
		return id.Email
	case "replyTo":
		return formatAddresses(id.ReplyTo)
	default:
		return ""
	}
}

func writeIdentityPlain(out io.Writer, identities []jmap.Identity, fields []string) error {
	var rows [][]string
	for _, id := range identities {
		var row []string
		for _, f := range fields {
			row = append(row, identityFieldValue(id, f))
		}
		rows = append(rows, row)
	}
	return writePlain(out, rows)
}

func writeIdentityTable(out io.Writer, identities []jmap.Identity, fields []string) error {
	var rows [][]string
	for _, id := range identities {
		var row []string
		for _, f := range fields {
			row = append(row, identityFieldValue(id, f))
		}
		rows = append(rows, row)
	}
	return writeTable(out, fields, rows)
}

func writeIdentityJSON(out io.Writer, identities []jmap.Identity, fields []string) error {
	result := make([]map[string]interface{}, 0, len(identities))
	for _, id := range identities {
		obj := make(map[string]interface{})
		for _, f := range fields {
			obj[f] = identityFieldValue(id, f)
		}
		result = append(result, obj)
	}
	return writeJSON(out, result)
}

func writeIdentityJSONL(out io.Writer, identities []jmap.Identity, fields []string) error {
	items := make([]map[string]interface{}, 0, len(identities))
	for _, id := range identities {
		obj := make(map[string]interface{})
		for _, f := range fields {
			obj[f] = identityFieldValue(id, f)
		}
		items = append(items, obj)
	}
	return writeJSONL(out, items)
}

func init() {
	identityListCmd.Flags().StringP("fields", "f", "", "comma-separated list of fields (available: "+strings.Join(identityListFields, ", ")+")")
	identityCmd.AddCommand(identityListCmd)
	rootCmd.AddCommand(identityCmd)
}
