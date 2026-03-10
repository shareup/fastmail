package cmd

import (
	"github.com/spf13/cobra"
)

var calendarCmd = &cobra.Command{
	Use:     "calendar",
	Aliases: []string{"cal"},
	Short:   "Manage calendar events",
	Long:    `View, create, and manage Fastmail calendar events.`,
}

func init() {
	rootCmd.AddCommand(calendarCmd)
}
