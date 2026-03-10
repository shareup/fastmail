package jmap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is a JMAP HTTP client that dispatches method calls.
type Client struct {
	token             string
	session           *Session
	accountID         string
	apiURL            string
	http              *http.Client
	authFailureHandle func()
}

// NewClient creates a new JMAP client from a token and session.
func NewClient(token string, session *Session) (*Client, error) {
	accountID, err := session.MailAccountID()
	if err != nil {
		return nil, err
	}

	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}

	return &Client{
		token:     token,
		session:   session,
		accountID: accountID,
		apiURL:    session.APIURL,
		http:      httpClient,
	}, nil
}

// AccountID returns the primary mail account ID.
func (c *Client) AccountID() string {
	return c.accountID
}

// Session returns the JMAP session.
func (c *Client) Session() *Session {
	return c.session
}

// SetAuthFailureHandler registers a callback to run when the server returns 401.
func (c *Client) SetAuthFailureHandler(fn func()) {
	c.authFailureHandle = fn
}

func (c *Client) handleUnauthorized() error {
	if c.authFailureHandle != nil {
		c.authFailureHandle()
	}
	return newAuthFailureError()
}

// Call sends a JMAP request with the given method calls and returns the response.
func (c *Client) Call(req *Request) (*Response, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JMAP request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", c.apiURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.token)

	httpResp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("JMAP request failed: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode == http.StatusUnauthorized {
		return nil, c.handleUnauthorized()
	}
	if httpResp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(httpResp.Body)
		return nil, fmt.Errorf("JMAP request failed (HTTP %d): %s", httpResp.StatusCode, string(respBody))
	}

	var resp Response
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, fmt.Errorf("failed to parse JMAP response: %w", err)
	}

	return &resp, nil
}

// CallMethods is a convenience for sending method calls with core + mail capabilities.
// Use CallMethodsWithSubmission for operations that require urn:ietf:params:jmap:submission.
func (c *Client) CallMethods(calls []Invocation) (*Response, error) {
	req := &Request{
		Using:       []string{CoreCapability, MailCapability},
		MethodCalls: calls,
	}
	return c.Call(req)
}

// CallMethodsWithSubmission sends method calls with core + mail + submission capabilities.
// Required for EmailSubmission/set (sending email).
func (c *Client) CallMethodsWithSubmission(calls []Invocation) (*Response, error) {
	req := &Request{
		Using:       []string{CoreCapability, MailCapability, SubmissionCapability},
		MethodCalls: calls,
	}
	return c.Call(req)
}

// DownloadBlob downloads a blob by ID and returns the response body.
func (c *Client) DownloadBlob(blobID, name, contentType string) (io.ReadCloser, error) {
	url := c.buildDownloadURL(blobID, name, contentType)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create download request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download request failed: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized {
		resp.Body.Close()
		return nil, c.handleUnauthorized()
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("download failed (HTTP %d)", resp.StatusCode)
	}

	return resp.Body, nil
}

// buildDownloadURL constructs the download URL from the session template.
func (c *Client) buildDownloadURL(blobID, name, contentType string) string {
	url := c.session.DownloadURL
	url = strings.Replace(url, "{accountId}", c.accountID, 1)
	url = strings.Replace(url, "{blobId}", blobID, 1)
	url = strings.Replace(url, "{name}", name, 1)
	url = strings.Replace(url, "{type}", contentType, 1)
	return url
}

// UploadBlob uploads data to the JMAP upload endpoint.
func (c *Client) UploadBlob(data io.Reader, contentType string) (*BlobUploadResponse, error) {
	url := c.buildUploadURL()
	req, err := http.NewRequest("POST", url, data)
	if err != nil {
		return nil, fmt.Errorf("failed to create upload request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", contentType)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("upload request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, c.handleUnauthorized()
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("upload failed (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var result BlobUploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse upload response: %w", err)
	}

	return &result, nil
}

// buildUploadURL constructs the upload URL from the session template.
func (c *Client) buildUploadURL() string {
	url := c.session.UploadURL
	url = strings.Replace(url, "{accountId}", c.accountID, 1)
	return url
}

// GetResponseArgs finds the response for a given call ID and returns its args.
// Returns a MethodError if the response is an error.
func GetResponseArgs(resp *Response, callID string) (map[string]interface{}, error) {
	for _, inv := range resp.MethodResponses {
		if inv.CallID != callID {
			continue
		}
		if inv.Name == "error" {
			errType, _ := inv.Args["type"].(string)
			desc, _ := inv.Args["description"].(string)
			return nil, &MethodError{Type: errType, Description: desc}
		}
		return inv.Args, nil
	}
	return nil, fmt.Errorf("no response found for call ID %q", callID)
}
