package jmap

import (
	"encoding/json"
	"fmt"
	"io"
)

// Facade wraps a JMAP Client and provides high-level methods matching
// the cmd.JMAPClient interface.
type Facade struct {
	client *Client
}

// NewFacade creates a new Facade wrapping the given Client.
func NewFacade(client *Client) *Facade {
	return &Facade{client: client}
}

// AccountID returns the primary mail account ID.
func (f *Facade) AccountID() string {
	return f.client.AccountID()
}

// GetMailboxes fetches all mailboxes for the account.
func (f *Facade) GetMailboxes() ([]Mailbox, error) {
	resp, err := f.client.CallMethods([]Invocation{
		{
			Name:   "Mailbox/get",
			Args:   MailboxGetArgs(f.client.AccountID(), nil),
			CallID: "c0",
		},
	})
	if err != nil {
		return nil, err
	}

	args, err := GetResponseArgs(resp, "c0")
	if err != nil {
		return nil, err
	}

	return decodeMailboxList(args)
}

// CreateMailbox creates a new mailbox and returns its ID.
func (f *Facade) CreateMailbox(name string, parentID *string) (string, error) {
	resp, err := f.client.CallMethods([]Invocation{
		{
			Name:   "Mailbox/set",
			Args:   MailboxSetCreateArgs(f.client.AccountID(), name, parentID),
			CallID: "c0",
		},
	})
	if err != nil {
		return "", err
	}

	args, err := GetResponseArgs(resp, "c0")
	if err != nil {
		return "", err
	}

	return decodeCreatedID(args, "new-mailbox")
}

// DestroyMailbox permanently deletes a mailbox.
func (f *Facade) DestroyMailbox(id string) error {
	resp, err := f.client.CallMethods([]Invocation{
		{
			Name:   "Mailbox/set",
			Args:   MailboxSetDestroyArgs(f.client.AccountID(), []string{id}),
			CallID: "c0",
		},
	})
	if err != nil {
		return err
	}

	_, err = GetResponseArgs(resp, "c0")
	return err
}

// QueryEmails runs Email/query and returns matching IDs and total count.
func (f *Facade) QueryEmails(opts EmailQueryOptions) ([]string, int, error) {
	opts.AccountID = f.client.AccountID()
	resp, err := f.client.CallMethods([]Invocation{
		{
			Name:   "Email/query",
			Args:   EmailQueryArgs(opts),
			CallID: "c0",
		},
	})
	if err != nil {
		return nil, 0, err
	}

	args, err := GetResponseArgs(resp, "c0")
	if err != nil {
		return nil, 0, err
	}

	ids, err := decodeStringList(args, "ids")
	if err != nil {
		return nil, 0, err
	}

	total := 0
	if t, ok := args["total"].(float64); ok {
		total = int(t)
	}

	return ids, total, nil
}

// GetEmails fetches email details for the given IDs.
func (f *Facade) GetEmails(ids []string, properties []string) ([]Email, error) {
	resp, err := f.client.CallMethods([]Invocation{
		{
			Name:   "Email/get",
			Args:   EmailGetArgs(f.client.AccountID(), ids, properties),
			CallID: "c0",
		},
	})
	if err != nil {
		return nil, err
	}

	args, err := GetResponseArgs(resp, "c0")
	if err != nil {
		return nil, err
	}

	return decodeEmailList(args)
}

// GetEmail fetches a single email with full body values.
func (f *Facade) GetEmail(id string, properties []string) (*Email, error) {
	args := EmailGetWithBodyArgs(f.client.AccountID(), []string{id})
	resp, err := f.client.CallMethods([]Invocation{
		{
			Name:   "Email/get",
			Args:   args,
			CallID: "c0",
		},
	})
	if err != nil {
		return nil, err
	}

	respArgs, err := GetResponseArgs(resp, "c0")
	if err != nil {
		return nil, err
	}

	emails, err := decodeEmailList(respArgs)
	if err != nil {
		return nil, err
	}

	if len(emails) == 0 {
		return nil, nil
	}
	return &emails[0], nil
}

// SetEmailMailboxes updates the mailbox assignments for one or more emails.
func (f *Facade) SetEmailMailboxes(ids []string, mailboxIDs map[string]bool) error {
	updates := make(map[string]map[string]interface{})
	for _, id := range ids {
		updates[id] = map[string]interface{}{"mailboxIds": mailboxIDs}
	}

	resp, err := f.client.CallMethods([]Invocation{
		{
			Name:   "Email/set",
			Args:   EmailSetMailboxArgs(f.client.AccountID(), updates),
			CallID: "c0",
		},
	})
	if err != nil {
		return err
	}

	_, err = GetResponseArgs(resp, "c0")
	return err
}

// RenameMailbox renames a mailbox.
func (f *Facade) RenameMailbox(id, newName string) error {
	resp, err := f.client.CallMethods([]Invocation{
		{
			Name:   "Mailbox/set",
			Args:   MailboxSetUpdateArgs(f.client.AccountID(), id, newName),
			CallID: "c0",
		},
	})
	if err != nil {
		return err
	}

	_, err = GetResponseArgs(resp, "c0")
	return err
}

// CreateDraft creates a draft email without sending it and returns the email ID.
func (f *Facade) CreateDraft(email EmailForSend) (string, error) {
	if email.MailboxIDs == nil {
		mailboxes, err := f.GetMailboxes()
		if err != nil {
			return "", fmt.Errorf("failed to get mailboxes for drafts: %w", err)
		}
		for _, mb := range mailboxes {
			if mb.Role != nil && *mb.Role == "drafts" {
				email.MailboxIDs = map[string]bool{mb.ID: true}
				break
			}
		}
		if email.MailboxIDs == nil {
			return "", fmt.Errorf("no Drafts mailbox found")
		}
	}

	resp, err := f.client.CallMethods([]Invocation{
		{
			Name:   "Email/set",
			Args:   EmailSetCreateDraftArgs(f.client.AccountID(), email),
			CallID: "c0",
		},
	})
	if err != nil {
		return "", err
	}

	args, err := GetResponseArgs(resp, "c0")
	if err != nil {
		return "", err
	}

	return decodeCreatedID(args, "draft")
}

// ImportEmail imports an RFC 5322 message from a blob into a mailbox.
func (f *Facade) ImportEmail(blobID string, mailboxIDs map[string]bool, keywords map[string]bool) (string, error) {
	resp, err := f.client.CallMethods([]Invocation{
		{
			Name:   "Email/import",
			Args:   EmailImportArgs(f.client.AccountID(), blobID, mailboxIDs, keywords),
			CallID: "c0",
		},
	})
	if err != nil {
		return "", err
	}

	args, err := GetResponseArgs(resp, "c0")
	if err != nil {
		return "", err
	}

	return decodeCreatedID(args, "import1")
}

// SetEmailKeywords updates keywords for one or more emails.
func (f *Facade) SetEmailKeywords(ids []string, keywords map[string]bool) error {
	updates := make(map[string]map[string]interface{})
	for _, id := range ids {
		patch := make(map[string]interface{})
		for kw, val := range keywords {
			if val {
				patch["keywords/"+kw] = true
			} else {
				patch["keywords/"+kw] = nil
			}
		}
		updates[id] = patch
	}

	resp, err := f.client.CallMethods([]Invocation{
		{
			Name:   "Email/set",
			Args:   EmailSetKeywordsArgs(f.client.AccountID(), updates),
			CallID: "c0",
		},
	})
	if err != nil {
		return err
	}

	_, err = GetResponseArgs(resp, "c0")
	return err
}

// DestroyEmails permanently deletes emails.
func (f *Facade) DestroyEmails(ids []string) error {
	resp, err := f.client.CallMethods([]Invocation{
		{
			Name:   "Email/set",
			Args:   EmailSetDestroyArgs(f.client.AccountID(), ids),
			CallID: "c0",
		},
	})
	if err != nil {
		return err
	}

	_, err = GetResponseArgs(resp, "c0")
	return err
}

// GetIdentities fetches all sender identities.
// Identity/get is defined in the JMAP Submission RFC, so it requires the submission capability.
func (f *Facade) GetIdentities() ([]Identity, error) {
	resp, err := f.client.CallMethodsWithSubmission([]Invocation{
		{
			Name:   "Identity/get",
			Args:   IdentityGetArgs(f.client.AccountID()),
			CallID: "c0",
		},
	})
	if err != nil {
		return nil, err
	}

	args, err := GetResponseArgs(resp, "c0")
	if err != nil {
		return nil, err
	}

	return decodeIdentityList(args)
}

// SendEmail creates and sends an email in one JMAP request.
func (f *Facade) SendEmail(email EmailForSend, identityID string) (string, error) {
	mailboxes, err := f.GetMailboxes()
	if err != nil {
		return "", fmt.Errorf("failed to get mailboxes: %w", err)
	}

	var draftsMailboxID, sentMailboxID string
	for _, mb := range mailboxes {
		if mb.Role == nil {
			continue
		}
		switch *mb.Role {
		case "drafts":
			draftsMailboxID = mb.ID
		case "sent":
			sentMailboxID = mb.ID
		}
	}

	if email.MailboxIDs == nil {
		if draftsMailboxID == "" {
			return "", fmt.Errorf("no Drafts mailbox found")
		}
		email.MailboxIDs = map[string]bool{draftsMailboxID: true}
	}

	calls, err := EmailCreateAndSendArgs(f.client.AccountID(), email, identityID, draftsMailboxID, sentMailboxID)
	if err != nil {
		return "", err
	}

	resp, err := f.client.CallMethodsWithSubmission(calls)
	if err != nil {
		return "", err
	}

	// Get the Email/set response to find the created email ID
	args, err := GetResponseArgs(resp, "c0")
	if err != nil {
		return "", err
	}

	return decodeCreatedID(args, "draft")
}

// DownloadBlob downloads a blob by ID and returns the response body.
func (f *Facade) DownloadBlob(blobID, name, contentType string) (io.ReadCloser, error) {
	return f.client.DownloadBlob(blobID, name, contentType)
}

// UploadBlob uploads data to the JMAP upload endpoint.
func (f *Facade) UploadBlob(data io.Reader, contentType string) (*BlobUploadResponse, error) {
	return f.client.UploadBlob(data, contentType)
}

// Helper functions for decoding JMAP responses

func decodeMailboxList(args map[string]interface{}) ([]Mailbox, error) {
	listRaw, ok := args["list"]
	if !ok {
		return nil, fmt.Errorf("no 'list' in response")
	}

	data, err := json.Marshal(listRaw)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal mailbox list: %w", err)
	}

	var mailboxes []Mailbox
	if err := json.Unmarshal(data, &mailboxes); err != nil {
		return nil, fmt.Errorf("failed to decode mailbox list: %w", err)
	}

	return mailboxes, nil
}

func decodeEmailList(args map[string]interface{}) ([]Email, error) {
	listRaw, ok := args["list"]
	if !ok {
		return nil, fmt.Errorf("no 'list' in response")
	}

	data, err := json.Marshal(listRaw)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal email list: %w", err)
	}

	var emails []Email
	if err := json.Unmarshal(data, &emails); err != nil {
		return nil, fmt.Errorf("failed to decode email list: %w", err)
	}

	return emails, nil
}

func decodeIdentityList(args map[string]interface{}) ([]Identity, error) {
	listRaw, ok := args["list"]
	if !ok {
		return nil, fmt.Errorf("no 'list' in response")
	}

	data, err := json.Marshal(listRaw)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal identity list: %w", err)
	}

	var identities []Identity
	if err := json.Unmarshal(data, &identities); err != nil {
		return nil, fmt.Errorf("failed to decode identity list: %w", err)
	}

	return identities, nil
}

func decodeStringList(args map[string]interface{}, key string) ([]string, error) {
	raw, ok := args[key]
	if !ok {
		return nil, nil
	}

	arr, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("expected array for %q", key)
	}

	result := make([]string, 0, len(arr))
	for _, v := range arr {
		s, ok := v.(string)
		if !ok {
			continue
		}
		result = append(result, s)
	}
	return result, nil
}

func decodeCreatedID(args map[string]interface{}, creationID string) (string, error) {
	created, ok := args["created"]
	if !ok || created == nil {
		// Check for notCreated errors
		if notCreated, ok := args["notCreated"]; ok && notCreated != nil {
			data, _ := json.Marshal(notCreated)
			return "", fmt.Errorf("creation failed: %s", string(data))
		}
		return "", fmt.Errorf("no 'created' in response")
	}

	createdMap, ok := created.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("unexpected 'created' format")
	}

	obj, ok := createdMap[creationID]
	if !ok {
		// Check notCreated for a specific error about this creation ID
		if notCreated, ok := args["notCreated"]; ok && notCreated != nil {
			if ncMap, ok := notCreated.(map[string]interface{}); ok {
				if errObj, ok := ncMap[creationID]; ok {
					data, _ := json.Marshal(errObj)
					return "", fmt.Errorf("creation failed: %s", string(data))
				}
			}
		}
		return "", fmt.Errorf("creation ID %q not found in response", creationID)
	}

	objMap, ok := obj.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("unexpected created object format")
	}

	id, ok := objMap["id"].(string)
	if !ok {
		return "", fmt.Errorf("no 'id' in created object")
	}

	return id, nil
}
