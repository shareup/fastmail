package cmd

import (
	"github.com/spf13/cobra"
)

var contactsCmd = &cobra.Command{
	Use:     "contacts",
	Aliases: []string{"contact"},
	Short:   "Manage contacts",
	Long:    `View, create, and manage Fastmail contacts.`,
}

func init() {
	rootCmd.AddCommand(contactsCmd)
}
