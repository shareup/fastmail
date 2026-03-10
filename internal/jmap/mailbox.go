package jmap

// Mailbox represents a JMAP Mailbox object.
type Mailbox struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	ParentID      *string `json:"parentId"`
	Role          *string `json:"role"`
	SortOrder     int     `json:"sortOrder"`
	TotalEmails   int     `json:"totalEmails"`
	UnreadEmails  int     `json:"unreadEmails"`
	TotalThreads  int     `json:"totalThreads"`
	UnreadThreads int     `json:"unreadThreads"`
	IsSubscribed  bool    `json:"isSubscribed"`
}

// MailboxGetArgs returns the args for a Mailbox/get call.
func MailboxGetArgs(accountID string, properties []string) map[string]interface{} {
	args := map[string]interface{}{
		"accountId": accountID,
	}
	if properties != nil {
		args["properties"] = properties
	}
	return args
}

// MailboxSetCreateArgs returns args for creating a mailbox via Mailbox/set.
func MailboxSetCreateArgs(accountID, name string, parentID *string) map[string]interface{} {
	create := map[string]interface{}{
		"name": name,
	}
	if parentID != nil {
		create["parentId"] = *parentID
	}
	return map[string]interface{}{
		"accountId": accountID,
		"create": map[string]interface{}{
			"new-mailbox": create,
		},
	}
}

// MailboxSetUpdateArgs returns args for updating a mailbox name via Mailbox/set.
func MailboxSetUpdateArgs(accountID, id, newName string) map[string]interface{} {
	return map[string]interface{}{
		"accountId": accountID,
		"update": map[string]interface{}{
			id: map[string]interface{}{"name": newName},
		},
	}
}

// MailboxSetDestroyArgs returns args for destroying a mailbox via Mailbox/set.
func MailboxSetDestroyArgs(accountID string, ids []string) map[string]interface{} {
	return map[string]interface{}{
		"accountId":             accountID,
		"destroy":               ids,
		"onDestroyRemoveEmails": true,
	}
}
