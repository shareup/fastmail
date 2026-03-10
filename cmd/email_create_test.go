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

// --- buildReplyEmail tests ---

func TestBuildReplyEmail_Basic(t *testing.T) {
	original := makeReplyTestEmail()
	email := buildReplyEmail(original, "Thanks!", false)

	if len(email.To) != 1 || email.To[0].Email != "alice@example.com" {
		t.Errorf("To = %v, want alice@example.com", email.To)
	}
	if email.Subject != "Re: Original Subject" {
		t.Errorf("Subject = %q, want %q", email.Subject, "Re: Original Subject")
	}
	if len(email.InReplyTo) != 1 || email.InReplyTo[0] != "<msg-123@example.com>" {
		t.Errorf("InReplyTo = %v, want [<msg-123@example.com>]", email.InReplyTo)
	}
	if email.CC != nil {
		t.Errorf("CC = %v, want nil for non-reply-all", email.CC)
	}
}

func TestBuildReplyEmail_ReplyAll(t *testing.T) {
	original := makeReplyTestEmail()
	email := buildReplyEmail(original, "Thanks!", true)

	if len(email.CC) < 2 {
		t.Errorf("expected at least 2 CC for reply-all, got %d", len(email.CC))
	}
}

func TestBuildReplyEmail_UsesReplyTo(t *testing.T) {
	original := makeReplyTestEmail()
	original.ReplyTo = []jmap.EmailAddress{{Email: "reply@example.com"}}
	email := buildReplyEmail(original, "Hi", false)

	if len(email.To) != 1 || email.To[0].Email != "reply@example.com" {
		t.Errorf("To = %v, want reply@example.com", email.To)
	}
}

// --- buildForwardEmail tests ---

func TestBuildForwardEmail_Basic(t *testing.T) {
	original := makeForwardTestEmail()
	to := []jmap.EmailAddress{{Email: "dave@example.com"}}
	email := buildForwardEmail(original, to, "", "")

	if email.Subject != "Fwd: Original Subject" {
		t.Errorf("Subject = %q, want %q", email.Subject, "Fwd: Original Subject")
	}
	if len(email.To) != 1 || email.To[0].Email != "dave@example.com" {
		t.Errorf("To = %v, want dave@example.com", email.To)
	}
	bodyVal := email.BodyValues["body"].Value
	if !strings.Contains(bodyVal, "Forwarded message") {
		t.Errorf("body should contain forward header, got: %q", bodyVal)
	}
}

func TestBuildForwardEmail_SubjectOverride(t *testing.T) {
	original := makeForwardTestEmail()
	to := []jmap.EmailAddress{{Email: "dave@example.com"}}
	email := buildForwardEmail(original, to, "", "Custom Subject")

	if email.Subject != "Custom Subject" {
		t.Errorf("Subject = %q, want %q", email.Subject, "Custom Subject")
	}
}

// --- email create tests ---

func TestRunEmailCreate_Success(t *testing.T) {
	mock := &mockClient{
		createdDraftID: "draft-1",
	}

	var out, stderr bytes.Buffer
	opts := emailCreateOptions{
		to:      []string{"alice@example.com"},
		subject: "Draft subject",
		body:    "Hello",
	}
	err := runEmailCreate(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(out.String()) != "draft-1" {
		t.Errorf("expected draft ID, got: %q", out.String())
	}
	if mock.createdDraft == nil {
		t.Fatal("expected CreateDraft to be called")
	}
	if mock.createdDraft.Subject != "Draft subject" {
		t.Errorf("Subject = %q, want %q", mock.createdDraft.Subject, "Draft subject")
	}
}

func TestRunEmailCreate_WithInputJSON(t *testing.T) {
	mock := &mockClient{
		createdDraftID: "draft-2",
	}

	var out, stderr bytes.Buffer
	opts := emailCreateOptions{
		inputJSON: `{"to":[{"email":"bob@example.com"}],"subject":"JSON draft"}`,
	}
	err := runEmailCreate(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.createdDraft == nil {
		t.Fatal("expected CreateDraft to be called")
	}
	if mock.createdDraft.Subject != "JSON draft" {
		t.Errorf("Subject = %q, want %q", mock.createdDraft.Subject, "JSON draft")
	}
}

func TestRunEmailCreate_WithFrom(t *testing.T) {
	mock := &mockClient{
		createdDraftID: "draft-3",
	}

	var out, stderr bytes.Buffer
	opts := emailCreateOptions{
		to:      []string{"alice@example.com"},
		subject: "Test",
		from:    "custom@example.com",
	}
	err := runEmailCreate(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.createdDraft.From) != 1 || mock.createdDraft.From[0].Email != "custom@example.com" {
		t.Errorf("From = %v, want custom@example.com", mock.createdDraft.From)
	}
}

func TestRunEmailCreate_WithMailbox(t *testing.T) {
	mock := &mockClient{
		createdDraftID: "draft-4",
		mailboxes: []jmap.Mailbox{
			{ID: "mb-drafts", Name: "Drafts", Role: strPtr("drafts")},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailCreateOptions{
		subject: "Test",
		mailbox: "Drafts",
	}
	err := runEmailCreate(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !mock.createdDraft.MailboxIDs["mb-drafts"] {
		t.Errorf("expected mb-drafts in MailboxIDs, got: %v", mock.createdDraft.MailboxIDs)
	}
}

func TestRunEmailCreate_DryRun(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	opts := emailCreateOptions{
		to:      []string{"alice@example.com"},
		subject: "Test",
		dryRun:  true,
	}
	err := runEmailCreate(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.createdDraft != nil {
		t.Error("should not call CreateDraft in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would create draft") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailCreate_Error(t *testing.T) {
	mock := &mockClient{
		createDraftErr: errors.New("api error"),
	}

	var out, stderr bytes.Buffer
	opts := emailCreateOptions{subject: "Test"}
	err := runEmailCreate(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunEmailCreate_InvalidJSON(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	opts := emailCreateOptions{inputJSON: "not json"}
	err := runEmailCreate(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid --input-json") {
		t.Errorf("expected JSON error, got: %v", err)
	}
}

func TestRunEmailCreate_WithAttach(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "doc.pdf")
	os.WriteFile(path, []byte("pdf data"), 0644)

	mock := &mockClient{
		createdDraftID: "draft-att",
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-create-att",
			Type:   "application/pdf",
			Size:   8,
		},
	}

	var out, stderr bytes.Buffer
	opts := emailCreateOptions{subject: "Test", attach: []string{path}}
	err := runEmailCreate(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.createdDraft.Attachments) != 1 {
		t.Fatalf("expected 1 attachment, got %d", len(mock.createdDraft.Attachments))
	}
}

// --- email create reply tests ---

func TestRunEmailCreateReply_Success(t *testing.T) {
	mock := &mockClient{
		email:          makeReplyTestEmail(),
		createdDraftID: "draft-reply-1",
	}

	var out, stderr bytes.Buffer
	opts := emailCreateReplyOptions{body: "Thanks!"}
	err := runEmailCreateReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(out.String()) != "draft-reply-1" {
		t.Errorf("expected draft ID, got: %q", out.String())
	}
	if mock.createdDraft == nil {
		t.Fatal("expected CreateDraft to be called")
	}
	if mock.createdDraft.Subject != "Re: Original Subject" {
		t.Errorf("Subject = %q, want %q", mock.createdDraft.Subject, "Re: Original Subject")
	}
	// Should NOT set $answered (it's just a draft)
	if mock.setKeywordIDs != nil {
		t.Error("should not set keywords for draft creation")
	}
}

func TestRunEmailCreateReply_DryRun(t *testing.T) {
	mock := &mockClient{
		email: makeReplyTestEmail(),
	}

	var out, stderr bytes.Buffer
	opts := emailCreateReplyOptions{body: "Thanks!", dryRun: true}
	err := runEmailCreateReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.createdDraft != nil {
		t.Error("should not call CreateDraft in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would create draft reply") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailCreateReply_NotFound(t *testing.T) {
	mock := &mockClient{email: nil}

	var out, stderr bytes.Buffer
	opts := emailCreateReplyOptions{body: "Hi"}
	err := runEmailCreateReply(mock, &out, &stderr, "nonexistent", opts)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunEmailCreateReply_WithFrom(t *testing.T) {
	mock := &mockClient{
		email:          makeReplyTestEmail(),
		createdDraftID: "draft-reply-from",
	}

	var out, stderr bytes.Buffer
	opts := emailCreateReplyOptions{body: "Hi", from: "custom@example.com"}
	err := runEmailCreateReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.createdDraft.From) != 1 || mock.createdDraft.From[0].Email != "custom@example.com" {
		t.Errorf("From = %v, want custom@example.com", mock.createdDraft.From)
	}
}

// --- email create forward tests ---

func TestRunEmailCreateForward_Success(t *testing.T) {
	mock := &mockClient{
		email:          makeForwardTestEmail(),
		createdDraftID: "draft-fwd-1",
	}

	var out, stderr bytes.Buffer
	opts := emailCreateForwardOptions{to: []string{"dave@example.com"}}
	err := runEmailCreateForward(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(out.String()) != "draft-fwd-1" {
		t.Errorf("expected draft ID, got: %q", out.String())
	}
	if mock.createdDraft == nil {
		t.Fatal("expected CreateDraft to be called")
	}
	if mock.createdDraft.Subject != "Fwd: Original Subject" {
		t.Errorf("Subject = %q, want %q", mock.createdDraft.Subject, "Fwd: Original Subject")
	}
	// Should NOT set $forwarded (it's just a draft)
	if mock.setKeywordIDs != nil {
		t.Error("should not set keywords for draft creation")
	}
}

func TestRunEmailCreateForward_NoTo(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	opts := emailCreateForwardOptions{}
	err := runEmailCreateForward(mock, &out, &stderr, "orig-1", opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "--to") {
		t.Errorf("expected --to error, got: %v", err)
	}
}

func TestRunEmailCreateForward_DryRun(t *testing.T) {
	mock := &mockClient{
		email: makeForwardTestEmail(),
	}

	var out, stderr bytes.Buffer
	opts := emailCreateForwardOptions{to: []string{"dave@example.com"}, dryRun: true}
	err := runEmailCreateForward(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.createdDraft != nil {
		t.Error("should not call CreateDraft in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would create draft forward") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailCreateForward_NotFound(t *testing.T) {
	mock := &mockClient{email: nil}

	var out, stderr bytes.Buffer
	opts := emailCreateForwardOptions{to: []string{"dave@example.com"}}
	err := runEmailCreateForward(mock, &out, &stderr, "nonexistent", opts)
	if err == nil {
		t.Fatal("expected error")
	}
}
