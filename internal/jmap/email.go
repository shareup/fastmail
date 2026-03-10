package jmap

import "time"

// Email represents a JMAP Email object.
type Email struct {
	ID            string               `json:"id"`
	BlobID        string               `json:"blobId"`
	ThreadID      string               `json:"threadId"`
	MailboxIDs    map[string]bool      `json:"mailboxIds"`
	Keywords      map[string]bool      `json:"keywords"`
	Size          int                  `json:"size"`
	ReceivedAt    time.Time            `json:"receivedAt"`
	MessageID     []string             `json:"messageId"`
	InReplyTo     []string             `json:"inReplyTo"`
	References    []string             `json:"references"`
	Subject       string               `json:"subject"`
	From          []EmailAddress       `json:"from"`
	To            []EmailAddress       `json:"to"`
	CC            []EmailAddress       `json:"cc"`
	BCC           []EmailAddress       `json:"bcc"`
	ReplyTo       []EmailAddress       `json:"replyTo"`
	SentAt        *time.Time           `json:"sentAt"`
	HasAttachment bool                 `json:"hasAttachment"`
	Preview       string               `json:"preview"`
	BodyValues    map[string]BodyValue `json:"bodyValues"`
	TextBody      []BodyPart           `json:"textBody"`
	HTMLBody      []BodyPart           `json:"htmlBody"`
	Attachments   []BodyPart           `json:"attachments"`
}

// EmailAddress represents a JMAP email address.
type EmailAddress struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email"`
}

// String returns a display string for the email address.
func (a EmailAddress) String() string {
	if a.Name != "" {
		return a.Name + " <" + a.Email + ">"
	}
	return a.Email
}

// BodyValue represents the value of an email body part.
type BodyValue struct {
	Value             string `json:"value"`
	IsEncodingProblem bool   `json:"isEncodingProblem"`
	IsTruncated       bool   `json:"isTruncated"`
}

// BodyPart represents a JMAP email body part.
type BodyPart struct {
	PartID  string  `json:"partId"`
	BlobID  string  `json:"blobId"`
	Size    int     `json:"size"`
	Name    *string `json:"name"`
	Type    string  `json:"type"`
	Charset *string `json:"charset"`
}

// IsUnread returns true if the email does not have the $seen keyword.
func (e *Email) IsUnread() bool {
	return !e.Keywords["$seen"]
}

// IsFlagged returns true if the email has the $flagged keyword.
func (e *Email) IsFlagged() bool {
	return e.Keywords["$flagged"]
}

// IsDraft returns true if the email has the $draft keyword.
func (e *Email) IsDraft() bool {
	return e.Keywords["$draft"]
}

// EmailQueryOptions holds options for Email/query.
type EmailQueryOptions struct {
	AccountID     string
	MailboxID     string
	From          string
	To            string
	CC            string
	BCC           string
	Subject       string
	Text          string
	After         *time.Time
	Before        *time.Time
	HasAttachment *bool
	Unread        *bool
	Flagged       *bool
	Limit         int
	Offset        int
	SortField     string
	SortAsc       bool
}

// EmailQueryArgs builds the args map for an Email/query call.
func EmailQueryArgs(opts EmailQueryOptions) map[string]interface{} {
	filter := map[string]interface{}{}

	if opts.MailboxID != "" {
		filter["inMailbox"] = opts.MailboxID
	}
	if opts.From != "" {
		filter["from"] = opts.From
	}
	if opts.To != "" {
		filter["to"] = opts.To
	}
	if opts.Subject != "" {
		filter["subject"] = opts.Subject
	}
	if opts.Text != "" {
		filter["text"] = opts.Text
	}
	if opts.After != nil {
		filter["after"] = opts.After.UTC().Format("2006-01-02T15:04:05Z")
	}
	if opts.Before != nil {
		filter["before"] = opts.Before.UTC().Format("2006-01-02T15:04:05Z")
	}
	if opts.CC != "" {
		filter["cc"] = opts.CC
	}
	if opts.BCC != "" {
		filter["bcc"] = opts.BCC
	}
	if opts.HasAttachment != nil {
		filter["hasAttachment"] = *opts.HasAttachment
	}

	// Collect keyword conditions to avoid overwriting hasKeyword/notKeyword
	var keywordConditions []map[string]interface{}
	if opts.Unread != nil {
		if *opts.Unread {
			keywordConditions = append(keywordConditions, map[string]interface{}{"notKeyword": "$seen"})
		} else {
			keywordConditions = append(keywordConditions, map[string]interface{}{"hasKeyword": "$seen"})
		}
	}
	if opts.Flagged != nil {
		if *opts.Flagged {
			keywordConditions = append(keywordConditions, map[string]interface{}{"hasKeyword": "$flagged"})
		} else {
			keywordConditions = append(keywordConditions, map[string]interface{}{"notKeyword": "$flagged"})
		}
	}

	// Merge keyword conditions into filter, using FilterOperator if keys collide
	if len(keywordConditions) > 0 {
		hasConflict := false
		keys := map[string]int{}
		for _, kc := range keywordConditions {
			for k := range kc {
				keys[k]++
			}
		}
		for _, count := range keys {
			if count > 1 {
				hasConflict = true
				break
			}
		}
		if hasConflict {
			conditions := []map[string]interface{}{filter}
			conditions = append(conditions, keywordConditions...)
			filter = map[string]interface{}{
				"operator":   "AND",
				"conditions": conditions,
			}
		} else {
			for _, kc := range keywordConditions {
				for k, v := range kc {
					filter[k] = v
				}
			}
		}
	}

	sort := []map[string]interface{}{}
	sortField := opts.SortField
	if sortField == "" {
		sortField = "receivedAt"
	}
	sort = append(sort, map[string]interface{}{
		"property":    sortField,
		"isAscending": opts.SortAsc,
	})

	args := map[string]interface{}{
		"accountId":      opts.AccountID,
		"filter":         filter,
		"sort":           sort,
		"calculateTotal": true,
	}

	if opts.Limit > 0 {
		args["limit"] = opts.Limit
	}
	if opts.Offset > 0 {
		args["position"] = opts.Offset
	}

	return args
}

// EmailGetArgs builds the args map for an Email/get call.
func EmailGetArgs(accountID string, ids []string, properties []string) map[string]interface{} {
	args := map[string]interface{}{
		"accountId": accountID,
		"ids":       ids,
	}
	if properties != nil {
		args["properties"] = properties
	}
	return args
}

// EmailGetWithBodyArgs builds args for Email/get including body values.
func EmailGetWithBodyArgs(accountID string, ids []string) map[string]interface{} {
	return map[string]interface{}{
		"accountId":           accountID,
		"ids":                 ids,
		"properties":          []string{"id", "threadId", "mailboxIds", "keywords", "subject", "from", "to", "cc", "bcc", "replyTo", "sentAt", "receivedAt", "size", "hasAttachment", "preview", "textBody", "htmlBody", "attachments", "bodyValues", "messageId", "inReplyTo", "references"},
		"fetchTextBodyValues": true,
		"fetchHTMLBodyValues": true,
	}
}

// EmailGetWithRefArgs builds args for Email/get using a backreference to Email/query.
func EmailGetWithRefArgs(accountID string, queryCallID string, properties []string) map[string]interface{} {
	args := map[string]interface{}{
		"accountId": accountID,
		"#ids": &ResultReference{
			ResultOf: queryCallID,
			Name:     "Email/query",
			Path:     "/ids",
		},
	}
	if properties != nil {
		args["properties"] = properties
	}
	return args
}

// EmailSetKeywordsArgs builds args for Email/set to update keywords.
func EmailSetKeywordsArgs(accountID string, updates map[string]map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"accountId": accountID,
		"update":    updates,
	}
}

// EmailSetMailboxArgs builds args for Email/set to update mailbox assignments.
func EmailSetMailboxArgs(accountID string, updates map[string]map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"accountId": accountID,
		"update":    updates,
	}
}

// EmailSetDestroyArgs builds args for Email/set to permanently delete emails.
func EmailSetDestroyArgs(accountID string, ids []string) map[string]interface{} {
	return map[string]interface{}{
		"accountId": accountID,
		"destroy":   ids,
	}
}

// EmailForSend represents email data for creating and sending.
type EmailForSend struct {
	MailboxIDs  map[string]bool      `json:"mailboxIds"`
	From        []EmailAddress       `json:"from"`
	To          []EmailAddress       `json:"to"`
	CC          []EmailAddress       `json:"cc,omitempty"`
	BCC         []EmailAddress       `json:"bcc,omitempty"`
	Subject     string               `json:"subject"`
	TextBody    []BodyPart           `json:"textBody,omitempty"`
	BodyValues  map[string]BodyValue `json:"bodyValues,omitempty"`
	InReplyTo   []string             `json:"inReplyTo,omitempty"`
	References  []string             `json:"references,omitempty"`
	Keywords    map[string]bool      `json:"keywords,omitempty"`
	Attachments []BodyPart           `json:"attachments,omitempty"`
}

// buildEmailCreateMap builds the email create object shared by draft creation and send.
func buildEmailCreateMap(email EmailForSend) map[string]interface{} {
	emailCreate := map[string]interface{}{
		"subject": email.Subject,
		"keywords": map[string]bool{
			"$seen":  true,
			"$draft": true,
		},
	}
	if email.MailboxIDs != nil {
		emailCreate["mailboxIds"] = email.MailboxIDs
	}
	if email.From != nil {
		emailCreate["from"] = email.From
	}
	if email.To != nil {
		emailCreate["to"] = email.To
	}
	if email.CC != nil {
		emailCreate["cc"] = email.CC
	}
	if email.BCC != nil {
		emailCreate["bcc"] = email.BCC
	}
	if email.InReplyTo != nil {
		emailCreate["inReplyTo"] = email.InReplyTo
	}
	if email.References != nil {
		emailCreate["references"] = email.References
	}
	if email.TextBody != nil {
		parts := make([]map[string]string, len(email.TextBody))
		for i, p := range email.TextBody {
			parts[i] = map[string]string{"partId": p.PartID, "type": p.Type}
		}
		emailCreate["textBody"] = parts
		emailCreate["bodyValues"] = email.BodyValues
	}
	if len(email.Attachments) > 0 {
		atts := make([]map[string]interface{}, len(email.Attachments))
		for i, a := range email.Attachments {
			att := map[string]interface{}{
				"blobId": a.BlobID,
				"type":   a.Type,
				"size":   a.Size,
			}
			if a.Name != nil {
				att["name"] = *a.Name
			}
			atts[i] = att
		}
		emailCreate["attachments"] = atts
	}
	return emailCreate
}

// EmailSetCreateDraftArgs builds args for Email/set to create a draft without sending.
func EmailSetCreateDraftArgs(accountID string, email EmailForSend) map[string]interface{} {
	return map[string]interface{}{
		"accountId": accountID,
		"create": map[string]interface{}{
			"draft": buildEmailCreateMap(email),
		},
	}
}

// EmailImportArgs builds args for Email/import to import an RFC 5322 message.
func EmailImportArgs(accountID, blobID string, mailboxIDs map[string]bool, keywords map[string]bool) map[string]interface{} {
	imp := map[string]interface{}{
		"blobId":     blobID,
		"mailboxIds": mailboxIDs,
	}
	if keywords != nil {
		imp["keywords"] = keywords
	}
	return map[string]interface{}{
		"accountId": accountID,
		"emails": map[string]interface{}{
			"import1": imp,
		},
	}
}

// EmailCreateAndSendArgs builds args for a batched Email/set + EmailSubmission/set call.
// draftsMailboxID and sentMailboxID are used to build onSuccessUpdateEmail, which tells
// the server to move the email from Drafts to Sent and remove $draft after submission.
func EmailCreateAndSendArgs(accountID string, email EmailForSend, identityID, draftsMailboxID, sentMailboxID string) ([]Invocation, error) {
	emailCreate := buildEmailCreateMap(email)

	submission := map[string]interface{}{
		"emailId":    "#draft",
		"identityId": identityID,
	}

	submissionArgs := map[string]interface{}{
		"accountId": accountID,
		"create": map[string]interface{}{
			"send": submission,
		},
	}

	// onSuccessUpdateEmail tells the server to move the email from Drafts to Sent
	// and remove the $draft keyword after successful submission.
	if draftsMailboxID != "" && sentMailboxID != "" {
		submissionArgs["onSuccessUpdateEmail"] = map[string]interface{}{
			"#send": map[string]interface{}{
				"mailboxIds/" + draftsMailboxID: nil,
				"mailboxIds/" + sentMailboxID:   true,
				"keywords/$draft":               nil,
			},
		}
	}

	calls := []Invocation{
		{
			Name: "Email/set",
			Args: map[string]interface{}{
				"accountId": accountID,
				"create": map[string]interface{}{
					"draft": emailCreate,
				},
			},
			CallID: "c0",
		},
		{
			Name:   "EmailSubmission/set",
			Args:   submissionArgs,
			CallID: "c1",
		},
	}

	return calls, nil
}
