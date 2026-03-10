package cmd

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shareup/fastmail/internal/jmap"
)

func makeForwardTestEmail() *jmap.Email {
	return &jmap.Email{
		ID:         "orig-1",
		Subject:    "Original Subject",
		From:       []jmap.EmailAddress{{Name: "Alice", Email: "alice@example.com"}},
		To:         []jmap.EmailAddress{{Email: "bob@example.com"}},
		ReceivedAt: time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		Preview:    "Original message text",
		TextBody:   []jmap.BodyPart{{PartID: "1", Type: "text/plain"}},
		BodyValues: map[string]jmap.BodyValue{
			"1": {Value: "Original message body"},
		},
	}
}

func TestRunEmailForward_Success(t *testing.T) {
	mock := &mockClient{
		email: makeForwardTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-fwd-1",
	}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{to: []string{"dave@example.com"}}
	err := runEmailForward(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(out.String()) != "sent-fwd-1" {
		t.Errorf("expected sent ID, got: %q", out.String())
	}

	sent := mock.sentEmail
	if sent == nil {
		t.Fatal("expected SendEmail to be called")
	}

	if len(sent.To) != 1 || sent.To[0].Email != "dave@example.com" {
		t.Errorf("To = %v, want dave@example.com", sent.To)
	}

	if sent.Subject != "Fwd: Original Subject" {
		t.Errorf("Subject = %q, want %q", sent.Subject, "Fwd: Original Subject")
	}
}

func TestRunEmailForward_WithBody(t *testing.T) {
	mock := &mockClient{
		email: makeForwardTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-fwd-2",
	}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{
		to:   []string{"dave@example.com"},
		body: "FYI, see below.",
	}
	err := runEmailForward(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check body contains both user text and forwarded content
	bodyValue := mock.sentEmail.BodyValues["body"].Value
	if !strings.Contains(bodyValue, "FYI") {
		t.Errorf("body should contain user text, got: %q", bodyValue)
	}
	if !strings.Contains(bodyValue, "Forwarded message") {
		t.Errorf("body should contain forward header, got: %q", bodyValue)
	}
	if !strings.Contains(bodyValue, "Original message body") {
		t.Errorf("body should contain original, got: %q", bodyValue)
	}
}

func TestRunEmailForward_NoTo(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{}
	err := runEmailForward(mock, &out, &stderr, "orig-1", opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "--to") {
		t.Errorf("expected --to error, got: %v", err)
	}
}

func TestRunEmailForward_DryRun(t *testing.T) {
	mock := &mockClient{
		email: makeForwardTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{to: []string{"dave@example.com"}, dryRun: true}
	err := runEmailForward(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentEmail != nil {
		t.Error("should not call SendEmail in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would forward") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailForward_OriginalNotFound(t *testing.T) {
	mock := &mockClient{email: nil}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{to: []string{"dave@example.com"}}
	err := runEmailForward(mock, &out, &stderr, "nonexistent", opts)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunEmailForward_SendError(t *testing.T) {
	mock := &mockClient{
		email: makeForwardTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sendErr: errors.New("send failed"),
	}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{to: []string{"dave@example.com"}}
	err := runEmailForward(mock, &out, &stderr, "orig-1", opts)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunEmailForward_WithAttach(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "notes.txt")
	os.WriteFile(path, []byte("some notes"), 0644)

	mock := &mockClient{
		email: makeForwardTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-fwd-att",
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-fwd-att",
			Type:   "text/plain; charset=utf-8",
			Size:   10,
		},
	}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{to: []string{"dave@example.com"}, attach: []string{path}}
	err := runEmailForward(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentEmail == nil {
		t.Fatal("expected SendEmail to be called")
	}
	if len(mock.sentEmail.Attachments) != 1 {
		t.Fatalf("expected 1 attachment, got %d", len(mock.sentEmail.Attachments))
	}
	if mock.sentEmail.Attachments[0].BlobID != "B-fwd-att" {
		t.Errorf("blobID = %q, want %q", mock.sentEmail.Attachments[0].BlobID, "B-fwd-att")
	}
}

func TestRunEmailForward_DryRunWithAttach(t *testing.T) {
	mock := &mockClient{
		email: makeForwardTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{to: []string{"dave@example.com"}, dryRun: true, attach: []string{"doc.pdf"}}
	err := runEmailForward(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentEmail != nil {
		t.Error("should not call SendEmail in dry-run")
	}
	if !strings.Contains(stderr.String(), "doc.pdf") {
		t.Errorf("expected attachment in dry-run output, got: %q", stderr.String())
	}
}

func TestRunEmailForward_SetsForwardedOnOriginal(t *testing.T) {
	mock := &mockClient{
		email: makeForwardTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-fwd-forwarded",
	}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{to: []string{"dave@example.com"}}
	err := runEmailForward(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.setKeywordIDs) != 1 || mock.setKeywordIDs[0] != "orig-1" {
		t.Errorf("setKeywordIDs = %v, want [orig-1]", mock.setKeywordIDs)
	}
	if !mock.setKeywords["$forwarded"] {
		t.Errorf("setKeywords = %v, want $forwarded=true", mock.setKeywords)
	}
}

func TestRunEmailForward_DryRun_DoesNotSetForwarded(t *testing.T) {
	mock := &mockClient{
		email: makeForwardTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{to: []string{"dave@example.com"}, dryRun: true}
	err := runEmailForward(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.setKeywordIDs != nil {
		t.Errorf("SetEmailKeywords should not be called in dry-run, but setKeywordIDs = %v", mock.setKeywordIDs)
	}
}

func TestRunEmailForward_SubjectOverride(t *testing.T) {
	mock := &mockClient{
		email: makeForwardTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-fwd-subj",
	}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{to: []string{"dave@example.com"}, subject: "Custom subject line"}
	err := runEmailForward(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentEmail.Subject != "Custom subject line" {
		t.Errorf("Subject = %q, want %q", mock.sentEmail.Subject, "Custom subject line")
	}
}

func TestRunEmailForward_SubjectOverrideDryRun(t *testing.T) {
	mock := &mockClient{
		email: makeForwardTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{to: []string{"dave@example.com"}, subject: "Custom subject", dryRun: true}
	err := runEmailForward(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentEmail != nil {
		t.Error("should not call SendEmail in dry-run")
	}
	if !strings.Contains(stderr.String(), "Custom subject") {
		t.Errorf("expected custom subject in dry-run output, got: %q", stderr.String())
	}
}

func TestRunEmailForward_AlreadyHasFwdPrefix(t *testing.T) {
	email := makeForwardTestEmail()
	email.Subject = "Fwd: Already forwarded"
	mock := &mockClient{
		email: email,
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-1",
	}

	var out, stderr bytes.Buffer
	opts := emailForwardOptions{to: []string{"dave@example.com"}}
	err := runEmailForward(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentEmail.Subject != "Fwd: Already forwarded" {
		t.Errorf("Subject = %q, should not double Fwd:", mock.sentEmail.Subject)
	}
}
