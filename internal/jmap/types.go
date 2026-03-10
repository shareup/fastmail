package jmap

import (
	"encoding/json"
	"fmt"
)

// Invocation represents a single JMAP method call.
// JMAP encodes these as arrays: ["method", {args}, "callId"]
type Invocation struct {
	Name   string
	Args   map[string]interface{}
	CallID string
}

// MarshalJSON encodes an Invocation as a JSON array per JMAP spec.
func (inv Invocation) MarshalJSON() ([]byte, error) {
	return json.Marshal([]interface{}{inv.Name, inv.Args, inv.CallID})
}

// UnmarshalJSON decodes a JMAP array into an Invocation.
func (inv *Invocation) UnmarshalJSON(data []byte) error {
	var raw []json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("invocation must be a JSON array: %w", err)
	}
	if len(raw) != 3 {
		return fmt.Errorf("invocation must have 3 elements, got %d", len(raw))
	}

	if err := json.Unmarshal(raw[0], &inv.Name); err != nil {
		return fmt.Errorf("invocation name must be a string: %w", err)
	}
	if err := json.Unmarshal(raw[1], &inv.Args); err != nil {
		return fmt.Errorf("invocation args must be an object: %w", err)
	}
	if err := json.Unmarshal(raw[2], &inv.CallID); err != nil {
		return fmt.Errorf("invocation callId must be a string: %w", err)
	}

	return nil
}

// Request is the top-level JMAP request envelope.
type Request struct {
	Using       []string     `json:"using"`
	MethodCalls []Invocation `json:"methodCalls"`
}

// Response is the top-level JMAP response envelope.
type Response struct {
	MethodResponses []Invocation `json:"methodResponses"`
	SessionState    string       `json:"sessionState"`
}

// ResultReference represents a JMAP backreference to a previous method call result.
type ResultReference struct {
	ResultOf string `json:"resultOf"`
	Name     string `json:"name"`
	Path     string `json:"path"`
}

// Ref creates a result reference argument suitable for use in method call args.
// The key should be prefixed with '#' in the args map.
func Ref(resultOf, name, path string) *ResultReference {
	return &ResultReference{
		ResultOf: resultOf,
		Name:     name,
		Path:     path,
	}
}

// MethodError represents a JMAP method-level error response.
type MethodError struct {
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

func (e *MethodError) Error() string {
	if e.Description != "" {
		return fmt.Sprintf("JMAP error: %s: %s", e.Type, e.Description)
	}
	return fmt.Sprintf("JMAP error: %s", e.Type)
}

// SetError represents an error from a JMAP Foo/set response for a specific record.
type SetError struct {
	Type        string                 `json:"type"`
	Description string                 `json:"description,omitempty"`
	Properties  []string               `json:"properties,omitempty"`
	ExistingID  string                 `json:"existingId,omitempty"`
	Extra       map[string]interface{} `json:"-"`
}

func (e *SetError) Error() string {
	if e.Description != "" {
		return fmt.Sprintf("%s: %s", e.Type, e.Description)
	}
	return e.Type
}

// BlobUploadResponse represents the response from a JMAP blob upload.
type BlobUploadResponse struct {
	AccountID string `json:"accountId"`
	BlobID    string `json:"blobId"`
	Type      string `json:"type"`
	Size      int    `json:"size"`
}

// JMAP capability URIs.
const (
	CoreCapability       = "urn:ietf:params:jmap:core"
	MailCapability       = "urn:ietf:params:jmap:mail"
	SubmissionCapability = "urn:ietf:params:jmap:submission"
)
