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

func makeTestEmails() []jmap.Email {
	t1 := time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, 3, 2, 14, 30, 0, 0, time.UTC)
	return []jmap.Email{
		{
			ID:         "e1",
			ThreadID:   "t1",
			Subject:    "Hello World",
			From:       []jmap.EmailAddress{{Name: "Alice", Email: "alice@example.com"}},
			To:         []jmap.EmailAddress{{Email: "bob@example.com"}},
			ReceivedAt: t1,
			Keywords:   map[string]bool{"$seen": true},
		},
		{
			ID:            "e2",
			ThreadID:      "t2",
			Subject:       "Meeting Notes",
			From:          []jmap.EmailAddress{{Email: "carol@example.com"}},
			To:            []jmap.EmailAddress{{Name: "Bob", Email: "bob@example.com"}},
			ReceivedAt:    t2,
			Keywords:      map[string]bool{},
			HasAttachment: true,
		},
	}
}

func TestRunEmailList_Success(t *testing.T) {
	emails := makeTestEmails()
	mock := &mockClient{
		queryEmailIDs:   []string{"e1", "e2"},
		queryEmailTotal: 2,
		emails:          emails,
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain, limit: 20}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "Hello World") {
		t.Errorf("expected 'Hello World' in output, got: %q", output)
	}
	if !strings.Contains(output, "Meeting Notes") {
		t.Errorf("expected 'Meeting Notes' in output, got: %q", output)
	}
}

func TestRunEmailList_Empty(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{},
		queryEmailTotal: 0,
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stderr.String(), "No emails found") {
		t.Errorf("expected 'No emails found' on stderr, got: %q", stderr.String())
	}
	if out.String() != "" {
		t.Errorf("expected empty stdout, got: %q", out.String())
	}
}

func TestRunEmailList_QueryError(t *testing.T) {
	mock := &mockClient{queryEmailErr: errors.New("network error")}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain}
	err := runEmailList(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "network error") {
		t.Errorf("expected network error, got: %v", err)
	}
}

func TestRunEmailList_GetError(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{"e1"},
		queryEmailTotal: 1,
		emailsErr:       errors.New("fetch error"),
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain}
	err := runEmailList(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "fetch error") {
		t.Errorf("expected fetch error, got: %v", err)
	}
}

func TestRunEmailList_Quiet(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{"e1", "e2", "e3"},
		queryEmailTotal: 3,
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{quiet: true}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d: %q", len(lines), out.String())
	}
	if lines[0] != "e1" {
		t.Errorf("line 0 = %q, want %q", lines[0], "e1")
	}
}

func TestRunEmailList_JSON(t *testing.T) {
	emails := makeTestEmails()
	mock := &mockClient{
		queryEmailIDs:   []string{"e1"},
		queryEmailTotal: 1,
		emails:          emails[:1],
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatJSON, fields: []string{"id", "subject"}}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got []map[string]interface{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("expected JSON array, got parse error: %v\noutput: %s", err, out.String())
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 email, got %d", len(got))
	}
	if got[0]["subject"] != "Hello World" {
		t.Errorf("subject = %v, want %q", got[0]["subject"], "Hello World")
	}
}

func TestRunEmailList_JSONUsesTypedValues(t *testing.T) {
	emails := makeTestEmails()
	mock := &mockClient{
		queryEmailIDs:   []string{"e2"},
		queryEmailTotal: 1,
		emails:          emails[1:2],
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatJSON, fields: []string{"id", "hasAttachment", "unread", "size"}}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got []map[string]interface{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 email, got %d", len(got))
	}
	if _, ok := got[0]["hasAttachment"].(bool); !ok {
		t.Errorf("hasAttachment should be bool, got %T (%v)", got[0]["hasAttachment"], got[0]["hasAttachment"])
	}
	if _, ok := got[0]["unread"].(bool); !ok {
		t.Errorf("unread should be bool, got %T (%v)", got[0]["unread"], got[0]["unread"])
	}
	if _, ok := got[0]["size"].(float64); !ok {
		t.Errorf("size should be numeric, got %T (%v)", got[0]["size"], got[0]["size"])
	}
}

func TestRunEmailList_JSONDoesNotEscapeHTMLCharacters(t *testing.T) {
	email := jmap.Email{
		ID:         "e1",
		Subject:    "A & B",
		From:       []jmap.EmailAddress{{Name: "Alice", Email: "alice@example.com"}},
		ReceivedAt: time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{},
	}
	mock := &mockClient{
		queryEmailIDs:   []string{"e1"},
		queryEmailTotal: 1,
		emails:          []jmap.Email{email},
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatJSON, fields: []string{"from", "subject"}}
	err := runEmailList(mock, &out, &stderr, opts)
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

func TestRunEmailList_JSONLDoesNotEscapeHTMLCharacters(t *testing.T) {
	email := jmap.Email{
		ID:         "e1",
		Subject:    "A & B",
		From:       []jmap.EmailAddress{{Name: "Alice", Email: "alice@example.com"}},
		ReceivedAt: time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC),
		Keywords:   map[string]bool{},
	}
	mock := &mockClient{
		queryEmailIDs:   []string{"e1"},
		queryEmailTotal: 1,
		emails:          []jmap.Email{email},
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatJSONL, fields: []string{"from", "subject"}}
	err := runEmailList(mock, &out, &stderr, opts)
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
		t.Fatalf("expected JSONL output without HTML-style escapes, got: %q", output)
	}
}

func TestRunEmailList_Table(t *testing.T) {
	emails := makeTestEmails()
	mock := &mockClient{
		queryEmailIDs:   []string{"e1"},
		queryEmailTotal: 1,
		emails:          emails[:1],
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatTable}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "SUBJECT") || !strings.Contains(output, "FROM") {
		t.Errorf("expected table headers, got: %q", output)
	}
}

func TestRunEmailList_CustomFields(t *testing.T) {
	emails := makeTestEmails()
	mock := &mockClient{
		queryEmailIDs:   []string{"e2"},
		queryEmailTotal: 1,
		emails:          emails[1:2],
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain, fields: []string{"id", "hasAttachment"}}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "e2") {
		t.Errorf("expected id in output, got: %q", output)
	}
	if !strings.Contains(output, "true") {
		t.Errorf("expected hasAttachment=true in output, got: %q", output)
	}
}

func TestRunEmailList_WithMailboxFilter(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox", Role: strPtr("inbox")},
		},
		queryEmailIDs:   []string{},
		queryEmailTotal: 0,
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain, mailbox: "Inbox"}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.queriedOpts == nil {
		t.Fatal("expected query to be called")
	}
	if mock.queriedOpts.MailboxID != "mb1" {
		t.Errorf("mailboxID = %q, want %q", mock.queriedOpts.MailboxID, "mb1")
	}
}

func TestRunEmailList_InvalidDate(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	opts := emailListOptions{after: "not-a-date"}
	err := runEmailList(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "--after") {
		t.Errorf("expected --after error, got: %v", err)
	}
}

func TestEmailFieldsToProperties(t *testing.T) {
	fields := []string{"id", "from", "unread", "flagged"}
	props := emailFieldsToProperties(fields)

	if !contains(props, "id") {
		t.Error("expected 'id' property")
	}
	if !contains(props, "from") {
		t.Error("expected 'from' property")
	}
	if !contains(props, "keywords") {
		t.Error("expected 'keywords' property")
	}
	// keywords should only appear once even though unread and flagged both map to it
	count := 0
	for _, p := range props {
		if p == "keywords" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected keywords once, got %d times", count)
	}
}

func TestRunEmailList_Offset(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{},
		queryEmailTotal: 0,
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain, offset: 10}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.queriedOpts == nil {
		t.Fatal("expected query to be called")
	}
	if mock.queriedOpts.Offset != 10 {
		t.Errorf("Offset = %d, want 10", mock.queriedOpts.Offset)
	}
}

func TestRunEmailList_Ascending(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{},
		queryEmailTotal: 0,
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain, ascending: true}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.queriedOpts == nil {
		t.Fatal("expected query to be called")
	}
	if !mock.queriedOpts.SortAsc {
		t.Error("expected SortAsc=true in query options")
	}
}

func TestRunEmailList_AscendingDefault(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{},
		queryEmailTotal: 0,
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.queriedOpts == nil {
		t.Fatal("expected query to be called")
	}
	if mock.queriedOpts.SortAsc {
		t.Error("expected SortAsc=false by default")
	}
}

func TestRunEmailList_CCFilter(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{},
		queryEmailTotal: 0,
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain, cc: "carol@example.com"}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.queriedOpts == nil {
		t.Fatal("expected query to be called")
	}
	if mock.queriedOpts.CC != "carol@example.com" {
		t.Errorf("CC = %q, want %q", mock.queriedOpts.CC, "carol@example.com")
	}
}

func TestRunEmailList_BCCFilter(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{},
		queryEmailTotal: 0,
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain, bcc: "secret@example.com"}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.queriedOpts == nil {
		t.Fatal("expected query to be called")
	}
	if mock.queriedOpts.BCC != "secret@example.com" {
		t.Errorf("BCC = %q, want %q", mock.queriedOpts.BCC, "secret@example.com")
	}
}

func TestRunEmailList_HasAttachment(t *testing.T) {
	hasAtt := true
	mock := &mockClient{
		queryEmailIDs:   []string{"e2"},
		queryEmailTotal: 1,
		emails:          makeTestEmails()[1:2],
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain, hasAttachment: &hasAtt}
	err := runEmailList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.queriedOpts == nil {
		t.Fatal("expected query to be called")
	}
	if mock.queriedOpts.HasAttachment == nil || !*mock.queriedOpts.HasAttachment {
		t.Error("expected HasAttachment=true in query options")
	}
}

func TestRunEmailList_FailsWhenFetchedEmailIsMissing(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{"e1", "e2"},
		queryEmailTotal: 2,
		emails:          makeTestEmails()[:1],
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain}
	err := runEmailList(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "mismatch") {
		t.Errorf("expected mismatch error, got: %v", err)
	}
}

func TestRunEmailList_FailsWhenFetchedEmailIsUnexpected(t *testing.T) {
	emails := makeTestEmails()
	mock := &mockClient{
		queryEmailIDs:   []string{"e1"},
		queryEmailTotal: 1,
		emails:          emails,
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain}
	err := runEmailList(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "mismatch") {
		t.Errorf("expected mismatch error, got: %v", err)
	}
}

func TestRunEmailList_FailsWhenFetchedEmailIDIsDuplicated(t *testing.T) {
	email := makeTestEmails()[0]
	mock := &mockClient{
		queryEmailIDs:   []string{"e1", "e2"},
		queryEmailTotal: 2,
		emails:          []jmap.Email{email, email},
	}

	var out, stderr bytes.Buffer
	opts := emailListOptions{format: FormatPlain}
	err := runEmailList(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "mismatch") {
		t.Errorf("expected mismatch error, got: %v", err)
	}
}

func TestFormatAddresses(t *testing.T) {
	tests := []struct {
		name  string
		addrs []jmap.EmailAddress
		want  string
	}{
		{"empty", nil, ""},
		{"email only", []jmap.EmailAddress{{Email: "a@b.com"}}, "a@b.com"},
		{"name and email", []jmap.EmailAddress{{Name: "Alice", Email: "a@b.com"}}, "Alice <a@b.com>"},
		{"multiple", []jmap.EmailAddress{{Email: "a@b.com"}, {Email: "c@d.com"}}, "a@b.com, c@d.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatAddresses(tt.addrs)
			if got != tt.want {
				t.Errorf("formatAddresses() = %q, want %q", got, tt.want)
			}
		})
	}
}
