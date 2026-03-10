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

func makeReplyTestEmail() *jmap.Email {
	return &jmap.Email{
		ID:         "orig-1",
		Subject:    "Original Subject",
		From:       []jmap.EmailAddress{{Name: "Alice", Email: "alice@example.com"}},
		To:         []jmap.EmailAddress{{Email: "bob@example.com"}},
		CC:         []jmap.EmailAddress{{Email: "carol@example.com"}},
		ReceivedAt: time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		MessageID:  []string{"<msg-123@example.com>"},
		References: []string{"<msg-100@example.com>"},
		Preview:    "Original message text",
		TextBody:   []jmap.BodyPart{{PartID: "1", Type: "text/plain"}},
		BodyValues: map[string]jmap.BodyValue{
			"1": {Value: "Original message text\nSecond line"},
		},
	}
}

func TestRunEmailReply_Success(t *testing.T) {
	mock := &mockClient{
		email: makeReplyTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-reply-1",
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Thanks!"}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(out.String()) != "sent-reply-1" {
		t.Errorf("expected sent ID, got: %q", out.String())
	}

	sent := mock.sentEmail
	if sent == nil {
		t.Fatal("expected SendEmail to be called")
	}

	// To should be the original sender
	if len(sent.To) != 1 || sent.To[0].Email != "alice@example.com" {
		t.Errorf("To = %v, want alice@example.com", sent.To)
	}

	// Subject should have Re: prefix
	if sent.Subject != "Re: Original Subject" {
		t.Errorf("Subject = %q, want %q", sent.Subject, "Re: Original Subject")
	}

	// InReplyTo should reference original
	if len(sent.InReplyTo) != 1 || sent.InReplyTo[0] != "<msg-123@example.com>" {
		t.Errorf("InReplyTo = %v, want [<msg-123@example.com>]", sent.InReplyTo)
	}

	// References should include original chain
	if len(sent.References) != 2 {
		t.Errorf("References = %v, want 2 entries", sent.References)
	}
}

func TestRunEmailReply_ReplyAll(t *testing.T) {
	mock := &mockClient{
		email: makeReplyTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-reply-2",
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Thanks!", all: true}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sent := mock.sentEmail
	if len(sent.CC) != 1 {
		t.Fatalf("expected exactly 1 CC recipient after sender exclusion, got %d", len(sent.CC))
	}
	if sent.CC[0].Email != "carol@example.com" {
		t.Errorf("CC[0] = %q, want %q", sent.CC[0].Email, "carol@example.com")
	}
}

func TestRunEmailReply_AlreadyHasRePrefix(t *testing.T) {
	email := makeReplyTestEmail()
	email.Subject = "Re: Already replied"
	mock := &mockClient{
		email: email,
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-reply-3",
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Again"}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should not double-prefix
	if mock.sentEmail.Subject != "Re: Already replied" {
		t.Errorf("Subject = %q, should not double Re:", mock.sentEmail.Subject)
	}
}

func TestRunEmailReply_DryRun(t *testing.T) {
	mock := &mockClient{
		email: makeReplyTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Thanks!", dryRun: true}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentEmail != nil {
		t.Error("should not call SendEmail in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would send reply") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailReply_OriginalNotFound(t *testing.T) {
	mock := &mockClient{email: nil}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Hi"}
	err := runEmailReply(mock, &out, &stderr, "nonexistent", opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected not found error, got: %v", err)
	}
}

func TestRunEmailReply_FetchError(t *testing.T) {
	mock := &mockClient{emailErr: errors.New("server error")}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Hi"}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunEmailReply_SendError(t *testing.T) {
	mock := &mockClient{
		email: makeReplyTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sendErr: errors.New("send failed"),
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Hi"}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunEmailReply_UsesReplyTo(t *testing.T) {
	email := makeReplyTestEmail()
	email.ReplyTo = []jmap.EmailAddress{{Email: "reply@example.com"}}
	mock := &mockClient{
		email: email,
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-1",
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Hi"}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.sentEmail.To) != 1 || mock.sentEmail.To[0].Email != "reply@example.com" {
		t.Errorf("To = %v, should use ReplyTo address", mock.sentEmail.To)
	}
}

func TestRunEmailReply_WithAttach(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "doc.pdf")
	os.WriteFile(path, []byte("pdf data"), 0644)

	mock := &mockClient{
		email: makeReplyTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-reply-att",
		uploadResponse: &jmap.BlobUploadResponse{
			BlobID: "B-reply-att",
			Type:   "application/pdf",
			Size:   8,
		},
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "See attached", attach: []string{path}}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.sentEmail == nil {
		t.Fatal("expected SendEmail to be called")
	}
	if len(mock.sentEmail.Attachments) != 1 {
		t.Fatalf("expected 1 attachment, got %d", len(mock.sentEmail.Attachments))
	}
	if mock.sentEmail.Attachments[0].BlobID != "B-reply-att" {
		t.Errorf("blobID = %q, want %q", mock.sentEmail.Attachments[0].BlobID, "B-reply-att")
	}
}

func TestRunEmailReply_DryRunWithAttach(t *testing.T) {
	mock := &mockClient{
		email: makeReplyTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Hi", dryRun: true, attach: []string{"report.pdf"}}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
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

func TestRunEmailReply_SetsAnsweredOnOriginal(t *testing.T) {
	mock := &mockClient{
		email: makeReplyTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-reply-answered",
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Thanks!"}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.setKeywordIDs) != 1 || mock.setKeywordIDs[0] != "orig-1" {
		t.Errorf("setKeywordIDs = %v, want [orig-1]", mock.setKeywordIDs)
	}
	if !mock.setKeywords["$answered"] {
		t.Errorf("setKeywords = %v, want $answered=true", mock.setKeywords)
	}
}

func TestRunEmailReply_DryRun_DoesNotSetAnswered(t *testing.T) {
	mock := &mockClient{
		email: makeReplyTestEmail(),
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Thanks!", dryRun: true}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.setKeywordIDs != nil {
		t.Errorf("SetEmailKeywords should not be called in dry-run, but setKeywordIDs = %v", mock.setKeywordIDs)
	}
}

func TestRunEmailReply_ReplyAllExcludesResolvedSender(t *testing.T) {
	email := makeReplyTestEmail()
	email.To = []jmap.EmailAddress{
		{Name: "Bob", Email: "bob@example.com"},
		{Name: "Carol", Email: "carol@example.com"},
	}
	email.CC = []jmap.EmailAddress{{Name: "Dana", Email: "dana@example.com"}}

	mock := &mockClient{
		email: email,
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-reply-4",
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Thanks!", all: true}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := emailList(mock.sentEmail.CC)
	if contains(got, "bob@example.com") {
		t.Errorf("reply-all should exclude sender identity, got CC %v", got)
	}
	if !contains(got, "carol@example.com") || !contains(got, "dana@example.com") {
		t.Errorf("reply-all missing expected recipients, got %v", got)
	}
}

func TestRunEmailReply_ReplyAllDeduplicatesRecipients(t *testing.T) {
	email := makeReplyTestEmail()
	email.To = []jmap.EmailAddress{{Name: "Carol One", Email: "carol@example.com"}}
	email.CC = []jmap.EmailAddress{
		{Name: "Carol Two", Email: "CAROL@example.com"},
		{Name: "Dana", Email: "dana@example.com"},
	}

	mock := &mockClient{
		email: email,
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-reply-5",
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Thanks!", all: true}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := mock.sentEmail.CC
	if len(got) != 2 {
		t.Fatalf("expected 2 CC recipients after dedupe, got %d: %+v", len(got), got)
	}
	if got[0].Email != "carol@example.com" || got[0].Name != "Carol One" {
		t.Errorf("expected first Carol entry to be preserved, got %+v", got[0])
	}
}

func TestRunEmailReply_ReplyAllDoesNotDuplicateReplyTarget(t *testing.T) {
	email := makeReplyTestEmail()
	email.ReplyTo = []jmap.EmailAddress{{Name: "Support", Email: "support@example.com"}}
	email.To = []jmap.EmailAddress{{Name: "Support Copy", Email: "SUPPORT@example.com"}}
	email.CC = []jmap.EmailAddress{{Name: "Dana", Email: "dana@example.com"}}

	mock := &mockClient{
		email: email,
		identities: []jmap.Identity{
			{ID: "id1", Name: "Bob", Email: "bob@example.com"},
		},
		sentEmailID: "sent-reply-6",
	}

	var out, stderr bytes.Buffer
	opts := emailReplyOptions{body: "Thanks!", all: true}
	err := runEmailReply(mock, &out, &stderr, "orig-1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.sentEmail.To) != 1 || mock.sentEmail.To[0].Email != "support@example.com" {
		t.Fatalf("unexpected To recipients: %+v", mock.sentEmail.To)
	}
	got := emailList(mock.sentEmail.CC)
	if contains(got, "support@example.com") {
		t.Errorf("reply target should not be duplicated in CC, got %v", got)
	}
}

func TestQuoteText(t *testing.T) {
	input := "Hello\nWorld"
	expected := "> Hello\n> World"
	got := quoteText(input)
	if got != expected {
		t.Errorf("quoteText(%q) = %q, want %q", input, got, expected)
	}
}

func emailList(addrs []jmap.EmailAddress) []string {
	result := make([]string, 0, len(addrs))
	for _, addr := range addrs {
		result = append(result, strings.ToLower(addr.Email))
	}
	return result
}
