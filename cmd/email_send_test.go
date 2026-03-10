package cmd

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/jmap"
)

func TestRunEmailSend_Success(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
		},
		sentEmailID: "sent-e1",
	}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{
		to:      []string{"bob@example.com"},
		subject: "Hello",
		body:    "Hi Bob!",
	}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(out.String()) != "sent-e1" {
		t.Errorf("expected sent ID, got: %q", out.String())
	}
	if mock.sentEmail == nil {
		t.Fatal("expected SendEmail to be called")
	}
	if mock.sentEmail.Subject != "Hello" {
		t.Errorf("subject = %q, want %q", mock.sentEmail.Subject, "Hello")
	}
	if len(mock.sentEmail.To) != 1 || mock.sentEmail.To[0].Email != "bob@example.com" {
		t.Errorf("to = %v, want bob@example.com", mock.sentEmail.To)
	}
	if mock.sentIdentityID != "id1" {
		t.Errorf("identity = %q, want %q", mock.sentIdentityID, "id1")
	}
}

func TestRunEmailSend_WithFrom(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
			{ID: "id2", Name: "Alice Work", Email: "alice@company.com"},
		},
		sentEmailID: "sent-e1",
	}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{
		to:      []string{"bob@example.com"},
		subject: "Hello",
		body:    "Hi",
		from:    "alice@company.com",
	}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentIdentityID != "id2" {
		t.Errorf("identity = %q, want %q", mock.sentIdentityID, "id2")
	}
}

func TestRunEmailSend_NoTo(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{subject: "Hello"}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "--to") {
		t.Errorf("expected --to error, got: %v", err)
	}
}

func TestRunEmailSend_NoSubject(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{to: []string{"bob@example.com"}}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "--subject") {
		t.Errorf("expected --subject error, got: %v", err)
	}
}

func TestRunEmailSend_NoIdentities(t *testing.T) {
	mock := &mockClient{identities: []jmap.Identity{}}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{
		to:      []string{"bob@example.com"},
		subject: "Hello",
	}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "no sender identities") {
		t.Errorf("expected no identities error, got: %v", err)
	}
}

func TestRunEmailSend_FromNotFound(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{
		to:      []string{"bob@example.com"},
		subject: "Hello",
		from:    "nobody@example.com",
	}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "no identity found") {
		t.Errorf("expected identity not found error, got: %v", err)
	}
}

func TestRunEmailSend_DryRun(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{
		to:      []string{"bob@example.com"},
		subject: "Hello",
		dryRun:  true,
	}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentEmail != nil {
		t.Error("should not call SendEmail in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would send") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailSend_InputJSON(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
		},
		sentEmailID: "sent-e1",
	}

	inputJSON := `{
		"to": [{"email": "bob@example.com"}],
		"subject": "From JSON",
		"textBody": [{"partId": "body", "type": "text/plain"}],
		"bodyValues": {"body": {"value": "Hello from JSON"}}
	}`

	var out, stderr bytes.Buffer
	opts := emailSendOptions{inputJSON: inputJSON}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentEmail.Subject != "From JSON" {
		t.Errorf("subject = %q, want %q", mock.sentEmail.Subject, "From JSON")
	}
}

func TestRunEmailSend_InvalidInputJSON(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{inputJSON: "not json"}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "--input-json") {
		t.Errorf("expected --input-json error, got: %v", err)
	}
}

func TestRunEmailSend_Error(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
		},
		sendErr: errors.New("server error"),
	}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{
		to:      []string{"bob@example.com"},
		subject: "Hello",
		body:    "Hi",
	}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunEmailSend_WithCC(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
		},
		sentEmailID: "sent-e1",
	}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{
		to:      []string{"bob@example.com"},
		cc:      []string{"carol@example.com"},
		subject: "Hello",
		body:    "Hi",
	}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.sentEmail.CC) != 1 {
		t.Fatalf("expected 1 CC, got %d", len(mock.sentEmail.CC))
	}
	if mock.sentEmail.CC[0].Email != "carol@example.com" {
		t.Errorf("cc = %q, want %q", mock.sentEmail.CC[0].Email, "carol@example.com")
	}
}

func TestRunEmailSend_WithAttach(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "file.txt")
	os.WriteFile(path, []byte("attachment content"), 0644)

	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
		},
		sentEmailID: "sent-e1",
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-att",
			Type:   "text/plain; charset=utf-8",
			Size:   18,
		},
	}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{
		to:      []string{"bob@example.com"},
		subject: "Hello",
		body:    "See attached",
		attach:  []string{path},
	}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentEmail == nil {
		t.Fatal("expected SendEmail to be called")
	}
	if len(mock.sentEmail.Attachments) != 1 {
		t.Fatalf("expected 1 attachment, got %d", len(mock.sentEmail.Attachments))
	}
	if mock.sentEmail.Attachments[0].BlobID != "B-att" {
		t.Errorf("blobID = %q, want %q", mock.sentEmail.Attachments[0].BlobID, "B-att")
	}
}

func TestRunEmailSend_DryRunWithAttach(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{
		to:      []string{"bob@example.com"},
		subject: "Hello",
		dryRun:  true,
		attach:  []string{"report.pdf"},
	}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentEmail != nil {
		t.Error("should not call SendEmail in dry-run")
	}
	if !strings.Contains(stderr.String(), "report.pdf") {
		t.Errorf("expected attachment in dry-run output, got: %q", stderr.String())
	}
}

func TestRunEmailSend_AttachUploadError(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "file.txt")
	os.WriteFile(path, []byte("data"), 0644)

	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
		},
		uploadErr: errors.New("upload failed"),
	}

	var out, stderr bytes.Buffer
	opts := emailSendOptions{
		to:      []string{"bob@example.com"},
		subject: "Hello",
		body:    "Hi",
		attach:  []string{path},
	}
	err := runEmailSend(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "upload") {
		t.Errorf("expected upload error, got: %v", err)
	}
}

func TestParseAddressList(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []jmap.EmailAddress
	}{
		{"empty", nil, nil},
		{"simple email", []string{"a@b.com"}, []jmap.EmailAddress{{Email: "a@b.com"}}},
		{"name and email", []string{"Alice <a@b.com>"}, []jmap.EmailAddress{{Name: "Alice", Email: "a@b.com"}}},
		{"multiple", []string{"a@b.com", "c@d.com"}, []jmap.EmailAddress{{Email: "a@b.com"}, {Email: "c@d.com"}}},
		{"skip empty", []string{"a@b.com", "", "c@d.com"}, []jmap.EmailAddress{{Email: "a@b.com"}, {Email: "c@d.com"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseAddressList(tt.input)
			if tt.want == nil && got != nil {
				t.Errorf("expected nil, got %v", got)
				return
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d addresses, want %d", len(got), len(tt.want))
			}
			for i := range tt.want {
				if got[i].Email != tt.want[i].Email {
					t.Errorf("[%d] email = %q, want %q", i, got[i].Email, tt.want[i].Email)
				}
				if got[i].Name != tt.want[i].Name {
					t.Errorf("[%d] name = %q, want %q", i, got[i].Name, tt.want[i].Name)
				}
			}
		})
	}
}

func TestResolveIdentity(t *testing.T) {
	mock := &mockClient{
		identities: []jmap.Identity{
			{ID: "id1", Name: "Alice", Email: "alice@example.com"},
			{ID: "id2", Name: "Alice Work", Email: "alice@company.com"},
		},
	}

	// Default (first identity)
	id, err := resolveIdentity(mock, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "id1" {
		t.Errorf("id = %q, want %q", id, "id1")
	}

	// By email
	id, err = resolveIdentity(mock, "alice@company.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "id2" {
		t.Errorf("id = %q, want %q", id, "id2")
	}

	// Case insensitive
	id, err = resolveIdentity(mock, "Alice@Company.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "id2" {
		t.Errorf("id = %q, want %q", id, "id2")
	}
}
