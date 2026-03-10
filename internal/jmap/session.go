package jmap

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	// SessionURL is the Fastmail JMAP session endpoint.
	SessionURL = "https://api.fastmail.com/jmap/session"
)

// Session represents a parsed JMAP session response.
type Session struct {
	Username        string                     `json:"username"`
	APIURL          string                     `json:"apiUrl"`
	DownloadURL     string                     `json:"downloadUrl"`
	UploadURL       string                     `json:"uploadUrl"`
	State           string                     `json:"state"`
	PrimaryAccounts map[string]string          `json:"primaryAccounts"`
	Accounts        map[string]SessionAccount  `json:"accounts"`
	Capabilities    map[string]json.RawMessage `json:"capabilities"`
}

// SessionAccount represents an account in the JMAP session.
type SessionAccount struct {
	Name                string                     `json:"name"`
	IsPersonal          bool                       `json:"isPersonal"`
	IsReadOnly          bool                       `json:"isReadOnly"`
	AccountCapabilities map[string]json.RawMessage `json:"accountCapabilities"`
}

// MailAccountID returns the primary account ID for mail.
func (s *Session) MailAccountID() (string, error) {
	id, ok := s.PrimaryAccounts[MailCapability]
	if !ok {
		return "", fmt.Errorf("no primary mail account found in session")
	}
	return id, nil
}

// SessionFetcher defines how to fetch a JMAP session.
type SessionFetcher interface {
	FetchSession(token string) (*Session, error)
}

// HTTPSessionFetcher fetches the session from the JMAP endpoint over HTTP.
type HTTPSessionFetcher struct {
	URL    string
	Client *http.Client
}

func newAuthFailureError() error {
	return fmt.Errorf("authentication failed: invalid token\nHint: generate a new token at https://app.fastmail.com/settings/security/tokens")
}

func isAuthFailureError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "authentication failed")
}

// FetchSession fetches and parses the JMAP session.
func (f *HTTPSessionFetcher) FetchSession(token string) (*Session, error) {
	url := f.URL
	if url == "" {
		url = SessionURL
	}

	client := f.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create session request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch session: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, newAuthFailureError()
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("session request failed (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var session Session
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return nil, fmt.Errorf("failed to parse session response: %w", err)
	}

	return &session, nil
}
