package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/shareup/fastmail/internal/jmap"
)

func makeTestEmail() *jmap.Email {
	return &jmap.Email{
		ID:         "e1",
		ThreadID:   "t1",
		Subject:    "Test Subject",
		From:       []jmap.EmailAddress{{Name: "Alice", Email: "alice@example.com"}},
		To:         []jmap.EmailAddress{{Email: "bob@example.com"}},
		CC:         []jmap.EmailAddress{{Email: "carol@example.com"}},
		ReceivedAt: time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true, "$flagged": true},
		Preview:    "This is a preview...",
		TextBody:   []jmap.BodyPart{{PartID: "1", Type: "text/plain"}},
		BodyValues: map[string]jmap.BodyValue{
			"1": {Value: "Hello, this is the email body.\n\nBest regards,\nAlice"},
		},
		Attachments: []jmap.BodyPart{
			{PartID: "2", Type: "application/pdf", Size: 1024, Name: strPtr("document.pdf")},
		},
	}
}

func TestRunEmailShow_TextOutput(t *testing.T) {
	email := makeTestEmail()
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatPlain}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "From: Alice <alice@example.com>") {
		t.Errorf("expected From header, got: %q", output)
	}
	if !strings.Contains(output, "To: bob@example.com") {
		t.Errorf("expected To header, got: %q", output)
	}
	if !strings.Contains(output, "Cc: carol@example.com") {
		t.Errorf("expected Cc header, got: %q", output)
	}
	if !strings.Contains(output, "Subject: Test Subject") {
		t.Errorf("expected Subject header, got: %q", output)
	}
	if !strings.Contains(output, "Hello, this is the email body.") {
		t.Errorf("expected body text, got: %q", output)
	}
	if !strings.Contains(output, "document.pdf") {
		t.Errorf("expected attachment, got: %q", output)
	}
}

func TestRunEmailShow_Flags(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "Test",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{}, // unread (no $seen)
		Preview:    "preview",
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatPlain}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out.String(), "unread") {
		t.Errorf("expected unread flag, got: %q", out.String())
	}
}

func TestRunEmailShow_JSON(t *testing.T) {
	email := makeTestEmail()
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatJSON}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out.String(), `"subject"`) {
		t.Errorf("expected JSON with subject, got: %q", out.String())
	}
}

func TestRunEmailShow_JSONDoesNotEscapeHTMLCharacters(t *testing.T) {
	email := makeTestEmail()
	email.Subject = "A & B"
	email.From = []jmap.EmailAddress{{Name: "Alice", Email: "alice@example.com"}}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatJSON, fields: []string{"from", "subject"}}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "Alice <alice@example.com>") {
		t.Fatalf("expected literal angle brackets, got: %q", output)
	}
	if !strings.Contains(output, "A & B") {
		t.Fatalf("expected literal ampersand, got: %q", output)
	}
	if strings.Contains(output, `\u003c`) || strings.Contains(output, `\u003e`) || strings.Contains(output, `\u0026`) {
		t.Fatalf("expected JSON output without HTML-style escapes, got: %q", output)
	}
}

func TestRunEmailShow_Raw(t *testing.T) {
	email := makeTestEmail()
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{raw: true}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Raw should output the full JMAP JSON
	if !strings.Contains(out.String(), `"id"`) {
		t.Errorf("expected raw JSON, got: %q", out.String())
	}
}

func TestRunEmailShow_NotFound(t *testing.T) {
	mock := &mockClient{email: nil, emailErr: nil}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatPlain}
	err := runEmailShow(mock, &out, &stderr, "nonexistent", opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected not found error, got: %v", err)
	}
}

func TestRunEmailShow_Error(t *testing.T) {
	mock := &mockClient{emailErr: errors.New("server error")}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatPlain}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunEmailShow_NoBody(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "No Body",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		Preview:    "This is the preview text",
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatPlain}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should fall back to preview
	if !strings.Contains(out.String(), "This is the preview text") {
		t.Errorf("expected preview fallback, got: %q", out.String())
	}
}

func TestRunEmailShow_HTMLBody(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "HTML Email",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		TextBody:   []jmap.BodyPart{{PartID: "1", Type: "text/plain"}},
		HTMLBody:   []jmap.BodyPart{{PartID: "2", Type: "text/html"}},
		BodyValues: map[string]jmap.BodyValue{
			"1": {Value: "Plain text body"},
			"2": {Value: "<html><body><h1>Hello</h1></body></html>"},
		},
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatPlain, html: true}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out.String(), "<h1>Hello</h1>") {
		t.Errorf("expected HTML content, got: %q", out.String())
	}
	// Should not contain text headers
	if strings.Contains(out.String(), "From:") {
		t.Errorf("HTML mode should output raw HTML, got: %q", out.String())
	}
}

func TestRunEmailShow_HTMLBody_Fallback(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "Text Only",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		TextBody:   []jmap.BodyPart{{PartID: "1", Type: "text/plain"}},
		BodyValues: map[string]jmap.BodyValue{
			"1": {Value: "Plain text only"},
		},
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatPlain, html: true}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out.String(), "Plain text only") {
		t.Errorf("expected text fallback, got: %q", out.String())
	}
	if !strings.Contains(stderr.String(), "No HTML body available") {
		t.Errorf("expected fallback warning, got stderr: %q", stderr.String())
	}
}

func TestRunEmailShow_HTMLBody_JSON(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "HTML Email",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		HTMLBody:   []jmap.BodyPart{{PartID: "2", Type: "text/html"}},
		BodyValues: map[string]jmap.BodyValue{
			"2": {Value: "<p>Hello</p>"},
		},
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatJSON, html: true}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out.String(), `"htmlBody"`) {
		t.Errorf("expected htmlBody in JSON, got: %q", out.String())
	}
	if !strings.Contains(out.String(), "Hello") {
		t.Errorf("expected HTML content in JSON, got: %q", out.String())
	}
}

func TestRunEmailShow_HTMLBody_JSONDoesNotEscapeHTMLCharacters(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "A & B",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		HTMLBody:   []jmap.BodyPart{{PartID: "2", Type: "text/html"}},
		BodyValues: map[string]jmap.BodyValue{
			"2": {Value: "<p>Hello & welcome</p>"},
		},
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatJSON, html: true}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "<p>Hello & welcome</p>") {
		t.Fatalf("expected literal HTML body, got: %q", output)
	}
	if !strings.Contains(output, "A & B") {
		t.Fatalf("expected literal ampersand in subject, got: %q", output)
	}
	if strings.Contains(output, `\u003c`) || strings.Contains(output, `\u003e`) || strings.Contains(output, `\u0026`) {
		t.Fatalf("expected JSON output without HTML-style escapes, got: %q", output)
	}
}

func TestRunEmailShow_JSONL_IsSingleLineJSON(t *testing.T) {
	email := makeTestEmail()
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatJSONL, fields: []string{"id", "subject"}}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := strings.TrimSpace(out.String())
	if strings.Contains(output, "\n") {
		t.Fatalf("expected single JSONL line, got multi-line output: %q", out.String())
	}

	var got map[string]interface{}
	if err := json.Unmarshal([]byte(output), &got); err != nil {
		t.Fatalf("expected valid JSON line, got: %v", err)
	}
	if got["subject"] != "Test Subject" {
		t.Errorf("subject = %v, want %q", got["subject"], "Test Subject")
	}
}

func TestRunEmailShow_HTMLBody_JSONLDoesNotEscapeHTMLCharacters(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "A & B",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		HTMLBody:   []jmap.BodyPart{{PartID: "2", Type: "text/html"}},
		BodyValues: map[string]jmap.BodyValue{
			"2": {Value: "<p>Hello & welcome</p>"},
		},
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatJSONL, html: true}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "<p>Hello & welcome</p>") {
		t.Fatalf("expected literal HTML body, got: %q", output)
	}
	if !strings.Contains(output, "A & B") {
		t.Fatalf("expected literal ampersand in subject, got: %q", output)
	}
	if strings.Contains(output, `\u003c`) || strings.Contains(output, `\u003e`) || strings.Contains(output, `\u0026`) {
		t.Fatalf("expected JSONL output without HTML-style escapes, got: %q", output)
	}
}

func TestRunEmailShow_FieldsText(t *testing.T) {
	email := makeTestEmail()
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{
		format: FormatPlain,
		fields: []string{"id", "subject", "from"},
	}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "id: e1") {
		t.Errorf("output should contain 'id: e1', got: %q", output)
	}
	if !strings.Contains(output, "subject: Test Subject") {
		t.Errorf("output should contain 'subject: Test Subject', got: %q", output)
	}
	if !strings.Contains(output, "from: Alice <alice@example.com>") {
		t.Errorf("output should contain 'from: Alice <alice@example.com>', got: %q", output)
	}
	// Should NOT contain fields not requested
	if strings.Contains(output, "To:") || strings.Contains(output, "to:") {
		t.Errorf("output should NOT contain 'to' when not requested, got: %q", output)
	}
	if strings.Contains(output, "Date:") || strings.Contains(output, "receivedAt:") {
		t.Errorf("output should NOT contain date when not requested, got: %q", output)
	}
	if strings.Contains(output, "Hello, this is the email body") {
		t.Errorf("output should NOT contain body when fields are specified, got: %q", output)
	}
}

func TestRunEmailShow_InlineImage(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "Inline Image",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		TextBody: []jmap.BodyPart{
			{PartID: "1", BlobID: "blob-text", Type: "text/plain", Size: 5},
			{PartID: "2", BlobID: "blob-img", Type: "image/png", Size: 2048, Name: strPtr("photo.png")},
		},
		BodyValues: map[string]jmap.BodyValue{
			"1": {Value: "See image"},
		},
		HasAttachment: true,
		// No explicit Attachments
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatPlain}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "Attachments (1):") {
		t.Errorf("expected Attachments (1): section, got: %q", output)
	}
	if !strings.Contains(output, "photo.png") {
		t.Errorf("expected inline image in attachments, got: %q", output)
	}
}

func TestRunEmailShow_HTMLOnlyFallbackWarning(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "HTML Only",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		Preview:    "Preview text",
		HTMLBody:   []jmap.BodyPart{{PartID: "2", Type: "text/html"}},
		BodyValues: map[string]jmap.BodyValue{
			"2": {Value: "<p>HTML content</p>"},
		},
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatPlain}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should show the hint on stderr
	if !strings.Contains(stderr.String(), "Note: this email has no plain text body. Use --html to view the full content.") {
		t.Errorf("expected HTML hint on stderr, got: %q", stderr.String())
	}

	// Should still output the preview as body
	if !strings.Contains(out.String(), "Preview text") {
		t.Errorf("expected preview text in output, got: %q", out.String())
	}
}

func TestRunEmailShow_HTMLOnlyNoWarningWhenTextExists(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "Both Bodies",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		TextBody:   []jmap.BodyPart{{PartID: "1", Type: "text/plain"}},
		HTMLBody:   []jmap.BodyPart{{PartID: "2", Type: "text/html"}},
		BodyValues: map[string]jmap.BodyValue{
			"1": {Value: "Plain text body"},
			"2": {Value: "<p>HTML content</p>"},
		},
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatPlain}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should NOT show the hint when text body is available
	if strings.Contains(stderr.String(), "no plain text body") {
		t.Errorf("should not show hint when text body exists, got stderr: %q", stderr.String())
	}
}

func TestRunEmailShow_NoHTMLNoWarning(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "No Body At All",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		Preview:    "Preview only",
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatPlain}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should NOT show the hint when there are no HTML parts either
	if strings.Contains(stderr.String(), "no plain text body") {
		t.Errorf("should not show hint when no HTML body exists, got stderr: %q", stderr.String())
	}
}

func TestRunEmailShow_NoAttachments(t *testing.T) {
	email := &jmap.Email{
		ID:         "e1",
		Subject:    "Simple",
		From:       []jmap.EmailAddress{{Email: "a@b.com"}},
		To:         []jmap.EmailAddress{{Email: "c@d.com"}},
		ReceivedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{"$seen": true},
		Preview:    "content",
	}
	mock := &mockClient{email: email}

	var out, stderr bytes.Buffer
	opts := emailShowOptions{format: FormatPlain}
	err := runEmailShow(mock, &out, &stderr, "e1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.Contains(out.String(), "Attachments") {
		t.Errorf("should not show attachments section, got: %q", out.String())
	}
}
