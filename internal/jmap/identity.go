package jmap

// Identity represents a JMAP Identity object (sender identity).
type Identity struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Email         string         `json:"email"`
	ReplyTo       []EmailAddress `json:"replyTo,omitempty"`
	BCC           []EmailAddress `json:"bcc,omitempty"`
	TextSignature string         `json:"textSignature"`
	HTMLSignature string         `json:"htmlSignature"`
	MayDelete     bool           `json:"mayDelete"`
}

// IdentityGetArgs returns the args for an Identity/get call.
func IdentityGetArgs(accountID string) map[string]interface{} {
	return map[string]interface{}{
		"accountId": accountID,
	}
}
