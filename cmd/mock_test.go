package cmd

import (
	"io"

	"github.com/shareup/fastmail/internal/jmap"
)

// alwaysInteractive is a helper for tests that need terminal mode.
var alwaysInteractive = func() bool { return true }

// neverInteractive is a helper for tests that need non-terminal mode.
var neverInteractive = func() bool { return false }

// mockClient implements JMAPClient for testing.
type mockClient struct {
	accountID string

	// Mailbox
	mailboxes         []jmap.Mailbox
	mailboxesErr      error
	createdMailboxID  string
	createMailboxErr  error
	destroyMailboxErr error
	renameMailboxErr  error

	// Email
	queryEmailIDs   []string
	queryEmailTotal int
	queryEmailErr   error
	emails          []jmap.Email
	emailsErr       error
	email           *jmap.Email
	emailErr        error
	setMailboxErr   error
	setKeywordsErr  error
	destroyEmailErr error

	// Draft
	createdDraftID string
	createDraftErr error

	// Import
	importedEmailID string
	importEmailErr  error

	// Identity
	identities    []jmap.Identity
	identitiesErr error

	// Send
	sentEmailID string
	sendErr     error

	// Blob download
	downloadData io.ReadCloser
	downloadErr  error

	// Blob upload
	uploadResponse *jmap.BlobUploadResponse
	uploadErr      error

	// Captures (what was called)
	queriedOpts        *jmap.EmailQueryOptions
	gotEmailIDs        []string
	gotEmailProps      []string
	gotEmailID         string
	setMailboxEmailIDs []string
	setMailboxIDs      map[string]bool
	setKeywordIDs      []string
	setKeywords        map[string]bool
	destroyedIDs       []string
	createdMailbox     string
	createdParentID    *string
	destroyedMailbox   string
	renamedMailboxID   string
	renamedMailboxName string
	sentEmail          *jmap.EmailForSend
	sentIdentityID     string
	downloadedBlobID   string
	uploadedData       []byte
	uploadedType       string
	createdDraft       *jmap.EmailForSend
	importedBlobID     string
	importedMailboxIDs map[string]bool
	importedKeywords   map[string]bool
}

func (m *mockClient) AccountID() string {
	if m.accountID == "" {
		return "u123"
	}
	return m.accountID
}

func (m *mockClient) GetMailboxes() ([]jmap.Mailbox, error) {
	return m.mailboxes, m.mailboxesErr
}

func (m *mockClient) CreateMailbox(name string, parentID *string) (string, error) {
	m.createdMailbox = name
	m.createdParentID = parentID
	return m.createdMailboxID, m.createMailboxErr
}

func (m *mockClient) DestroyMailbox(id string) error {
	m.destroyedMailbox = id
	return m.destroyMailboxErr
}

func (m *mockClient) RenameMailbox(id, newName string) error {
	m.renamedMailboxID = id
	m.renamedMailboxName = newName
	return m.renameMailboxErr
}

func (m *mockClient) QueryEmails(opts jmap.EmailQueryOptions) ([]string, int, error) {
	m.queriedOpts = &opts
	return m.queryEmailIDs, m.queryEmailTotal, m.queryEmailErr
}

func (m *mockClient) GetEmails(ids []string, properties []string) ([]jmap.Email, error) {
	m.gotEmailIDs = ids
	m.gotEmailProps = properties
	return m.emails, m.emailsErr
}

func (m *mockClient) GetEmail(id string, properties []string) (*jmap.Email, error) {
	m.gotEmailID = id
	m.gotEmailProps = properties
	return m.email, m.emailErr
}

func (m *mockClient) SetEmailMailboxes(ids []string, mailboxIDs map[string]bool) error {
	m.setMailboxEmailIDs = ids
	m.setMailboxIDs = mailboxIDs
	return m.setMailboxErr
}

func (m *mockClient) SetEmailKeywords(ids []string, keywords map[string]bool) error {
	m.setKeywordIDs = ids
	m.setKeywords = keywords
	return m.setKeywordsErr
}

func (m *mockClient) DestroyEmails(ids []string) error {
	m.destroyedIDs = ids
	return m.destroyEmailErr
}

func (m *mockClient) CreateDraft(email jmap.EmailForSend) (string, error) {
	m.createdDraft = &email
	return m.createdDraftID, m.createDraftErr
}

func (m *mockClient) ImportEmail(blobID string, mailboxIDs map[string]bool, keywords map[string]bool) (string, error) {
	m.importedBlobID = blobID
	m.importedMailboxIDs = mailboxIDs
	m.importedKeywords = keywords
	return m.importedEmailID, m.importEmailErr
}

func (m *mockClient) GetIdentities() ([]jmap.Identity, error) {
	return m.identities, m.identitiesErr
}

func (m *mockClient) SendEmail(email jmap.EmailForSend, identityID string) (string, error) {
	m.sentEmail = &email
	m.sentIdentityID = identityID
	return m.sentEmailID, m.sendErr
}

func (m *mockClient) DownloadBlob(blobID, name, contentType string) (io.ReadCloser, error) {
	m.downloadedBlobID = blobID
	return m.downloadData, m.downloadErr
}

func (m *mockClient) UploadBlob(data io.Reader, contentType string) (*jmap.BlobUploadResponse, error) {
	m.uploadedType = contentType
	if data != nil {
		m.uploadedData, _ = io.ReadAll(data)
	}
	return m.uploadResponse, m.uploadErr
}
