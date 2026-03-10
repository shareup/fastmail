package cmd

import (
	"io"

	"github.com/shareup/fastmail/internal/jmap"
	"github.com/spf13/cobra"
)

// JMAPClient is the interface for JMAP operations used by commands.
type JMAPClient interface {
	// Session
	AccountID() string

	// Mailbox
	GetMailboxes() ([]jmap.Mailbox, error)
	CreateMailbox(name string, parentID *string) (string, error)
	DestroyMailbox(id string) error
	RenameMailbox(id, newName string) error

	// Email
	QueryEmails(opts jmap.EmailQueryOptions) ([]string, int, error)
	GetEmails(ids []string, properties []string) ([]jmap.Email, error)
	GetEmail(id string, properties []string) (*jmap.Email, error)
	SetEmailMailboxes(ids []string, mailboxIDs map[string]bool) error
	SetEmailKeywords(ids []string, keywords map[string]bool) error
	DestroyEmails(ids []string) error

	// Draft
	CreateDraft(email jmap.EmailForSend) (string, error)

	// Import
	ImportEmail(blobID string, mailboxIDs map[string]bool, keywords map[string]bool) (string, error)

	// Identity
	GetIdentities() ([]jmap.Identity, error)

	// Sending
	SendEmail(email jmap.EmailForSend, identityID string) (string, error)

	// Blobs
	DownloadBlob(blobID, name, contentType string) (io.ReadCloser, error)
	UploadBlob(data io.Reader, contentType string) (*jmap.BlobUploadResponse, error)
}

var emailCmd = &cobra.Command{
	Use:     "email",
	Aliases: []string{"mail"},
	Short:   "Manage email",
	Long:    `Read, search, and manage Fastmail email.`,
}

func init() {
	rootCmd.AddCommand(emailCmd)
}
