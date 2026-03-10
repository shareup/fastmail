package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/jmap"
)

func strPtr(s string) *string { return &s }

func TestRunMailboxList_Success(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox", Role: strPtr("inbox"), TotalEmails: 42, UnreadEmails: 3, SortOrder: 1},
			{ID: "mb2", Name: "Drafts", Role: strPtr("drafts"), TotalEmails: 5, UnreadEmails: 0, SortOrder: 2},
			{ID: "mb3", Name: "Custom", TotalEmails: 10, UnreadEmails: 1, SortOrder: 10},
		},
	}

	var out, stderr bytes.Buffer
	opts := mailboxListOptions{format: FormatPlain}
	err := runMailboxList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "Inbox") {
		t.Errorf("expected Inbox in output, got: %q", output)
	}
	if !strings.Contains(output, "Drafts") {
		t.Errorf("expected Drafts in output, got: %q", output)
	}
}

func TestRunMailboxList_Empty(t *testing.T) {
	mock := &mockClient{mailboxes: []jmap.Mailbox{}}

	var out, stderr bytes.Buffer
	opts := mailboxListOptions{format: FormatPlain}
	err := runMailboxList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stderr.String(), "No mailboxes found") {
		t.Errorf("expected empty message on stderr, got: %q", stderr.String())
	}
	if out.String() != "" {
		t.Errorf("expected empty stdout, got: %q", out.String())
	}
}

func TestRunMailboxList_Error(t *testing.T) {
	mock := &mockClient{mailboxesErr: errors.New("network error")}

	var out, stderr bytes.Buffer
	opts := mailboxListOptions{format: FormatPlain}
	err := runMailboxList(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "network error") {
		t.Errorf("expected network error, got: %v", err)
	}
}

func TestRunMailboxList_Quiet(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox"},
			{ID: "mb2", Name: "Sent"},
		},
	}

	var out, stderr bytes.Buffer
	opts := mailboxListOptions{quiet: true}
	err := runMailboxList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), out.String())
	}
	if lines[0] != "mb1" {
		t.Errorf("line 0 = %q, want %q", lines[0], "mb1")
	}
}

func TestRunMailboxList_JSON(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox", Role: strPtr("inbox")},
		},
	}

	var out, stderr bytes.Buffer
	opts := mailboxListOptions{format: FormatJSON, fields: []string{"id", "name", "role"}}
	err := runMailboxList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got []map[string]interface{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("failed to parse JSON array: %v\noutput: %s", err, out.String())
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 mailbox, got %d", len(got))
	}
	if got[0]["name"] != "Inbox" {
		t.Errorf("name = %v, want %q", got[0]["name"], "Inbox")
	}
}

func TestRunMailboxList_JSONUsesTypedCounts(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox", TotalEmails: 42, UnreadEmails: 3, SortOrder: 7},
		},
	}

	var out, stderr bytes.Buffer
	opts := mailboxListOptions{format: FormatJSON, fields: []string{"id", "total", "unread", "sort-order"}}
	err := runMailboxList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got []map[string]interface{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}
	if _, ok := got[0]["total"].(float64); !ok {
		t.Errorf("total should be numeric, got %T (%v)", got[0]["total"], got[0]["total"])
	}
	if _, ok := got[0]["unread"].(float64); !ok {
		t.Errorf("unread should be numeric, got %T (%v)", got[0]["unread"], got[0]["unread"])
	}
	if _, ok := got[0]["sort-order"].(float64); !ok {
		t.Errorf("sort-order should be numeric, got %T (%v)", got[0]["sort-order"], got[0]["sort-order"])
	}
}

func TestRunMailboxList_JSONDoesNotEscapeHTMLCharacters(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "A & B <Inbox>"},
		},
	}

	var out, stderr bytes.Buffer
	opts := mailboxListOptions{format: FormatJSON, fields: []string{"id", "name"}}
	err := runMailboxList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "A & B <Inbox>") {
		t.Fatalf("expected literal mailbox name, got: %q", output)
	}
	if strings.Contains(output, `\u003c`) || strings.Contains(output, `\u003e`) || strings.Contains(output, `\u0026`) {
		t.Fatalf("expected JSON output without HTML-style escapes, got: %q", output)
	}
}

func TestRunMailboxList_Table(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox", Role: strPtr("inbox"), TotalEmails: 42, UnreadEmails: 3},
		},
	}

	var out, stderr bytes.Buffer
	opts := mailboxListOptions{format: FormatTable}
	err := runMailboxList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "NAME") {
		t.Errorf("expected table header, got: %q", output)
	}
	if !strings.Contains(output, "Inbox") {
		t.Errorf("expected Inbox in output, got: %q", output)
	}
}

func TestRunMailboxList_CustomFields(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox", SortOrder: 1},
		},
	}

	var out, stderr bytes.Buffer
	opts := mailboxListOptions{format: FormatPlain, fields: []string{"id", "name", "sort-order"}}
	err := runMailboxList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "mb1") {
		t.Errorf("expected id in output, got: %q", output)
	}
}

func TestRunMailboxList_WithParent(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Parent"},
			{ID: "mb2", Name: "Child", ParentID: strPtr("mb1")},
		},
	}

	var out, stderr bytes.Buffer
	opts := mailboxListOptions{format: FormatPlain, fields: []string{"name", "parent"}}
	err := runMailboxList(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "Parent") {
		t.Errorf("expected Parent in output, got: %q", output)
	}
}

func TestRunMailboxCreate_Success(t *testing.T) {
	mock := &mockClient{createdMailboxID: "new-mb-1"}

	var out, stderr bytes.Buffer
	err := runMailboxCreate(mock, &out, &stderr, "Test Folder", nil, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(out.String()) != "new-mb-1" {
		t.Errorf("expected created ID, got: %q", out.String())
	}
	if mock.createdMailbox != "Test Folder" {
		t.Errorf("expected name %q, got %q", "Test Folder", mock.createdMailbox)
	}
}

func TestRunMailboxCreate_WithParent(t *testing.T) {
	mock := &mockClient{createdMailboxID: "new-mb-2"}
	parentID := "mb1"

	var out, stderr bytes.Buffer
	err := runMailboxCreate(mock, &out, &stderr, "Subfolder", &parentID, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.createdParentID == nil || *mock.createdParentID != "mb1" {
		t.Errorf("expected parent ID mb1, got: %v", mock.createdParentID)
	}
}

func TestRunMailboxCreate_EmptyName(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	err := runMailboxCreate(mock, &out, &stderr, "  ", nil, false)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "cannot be empty") {
		t.Errorf("expected empty name error, got: %v", err)
	}
}

func TestRunMailboxCreate_DryRun(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	err := runMailboxCreate(mock, &out, &stderr, "Test", nil, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stderr.String(), "Would create") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
	if out.String() != "" {
		t.Errorf("expected empty stdout in dry-run, got: %q", out.String())
	}
}

func TestRunMailboxCreate_Error(t *testing.T) {
	mock := &mockClient{createMailboxErr: errors.New("server error")}

	var out, stderr bytes.Buffer
	err := runMailboxCreate(mock, &out, &stderr, "Test", nil, false)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunMailboxDelete_WithForce(t *testing.T) {
	mock := &mockClient{}
	stdin := &bytes.Buffer{}

	var out, stderr bytes.Buffer
	err := runMailboxDelete(mock, stdin, &out, &stderr, "mb1", true, false, neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.destroyedMailbox != "mb1" {
		t.Errorf("expected destroyed mailbox mb1, got: %q", mock.destroyedMailbox)
	}
}

func TestRunMailboxDelete_DryRun(t *testing.T) {
	mock := &mockClient{}
	stdin := &bytes.Buffer{}

	var out, stderr bytes.Buffer
	err := runMailboxDelete(mock, stdin, &out, &stderr, "mb1", false, true, alwaysInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stderr.String(), "Would delete") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunMailboxDelete_ConfirmYes(t *testing.T) {
	mock := &mockClient{}
	stdin := bytes.NewBufferString("y\n")

	var out, stderr bytes.Buffer
	err := runMailboxDelete(mock, stdin, &out, &stderr, "mb1", false, false, alwaysInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.destroyedMailbox != "mb1" {
		t.Errorf("expected destroyed mailbox mb1, got: %q", mock.destroyedMailbox)
	}
}

func TestRunMailboxDelete_ConfirmNo(t *testing.T) {
	mock := &mockClient{}
	stdin := bytes.NewBufferString("n\n")

	var out, stderr bytes.Buffer
	err := runMailboxDelete(mock, stdin, &out, &stderr, "mb1", false, false, alwaysInteractive)

	if !errors.Is(err, ErrCancelled) {
		t.Errorf("expected ErrCancelled, got: %v", err)
	}
}

func TestRunMailboxDelete_NonInteractive(t *testing.T) {
	mock := &mockClient{}
	stdin := &bytes.Buffer{}

	var out, stderr bytes.Buffer
	err := runMailboxDelete(mock, stdin, &out, &stderr, "mb1", false, false, neverInteractive)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "--force") {
		t.Errorf("expected --force hint, got: %v", err)
	}
}

func TestRunMailboxDelete_Error(t *testing.T) {
	mock := &mockClient{destroyMailboxErr: errors.New("server error")}
	stdin := &bytes.Buffer{}

	var out, stderr bytes.Buffer
	err := runMailboxDelete(mock, stdin, &out, &stderr, "mb1", true, false, neverInteractive)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunMailboxRename_Success(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Old Name"},
		},
	}

	var out, stderr bytes.Buffer
	err := runMailboxRename(mock, &out, &stderr, "mb1", "New Name", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.renamedMailboxID != "mb1" {
		t.Errorf("renamedMailboxID = %q, want %q", mock.renamedMailboxID, "mb1")
	}
	if mock.renamedMailboxName != "New Name" {
		t.Errorf("renamedMailboxName = %q, want %q", mock.renamedMailboxName, "New Name")
	}
	if !strings.Contains(stderr.String(), `Renamed mailbox to "New Name"`) {
		t.Errorf("expected success message on stderr, got: %q", stderr.String())
	}
}

func TestRunMailboxRename_DryRun(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Old Name"},
		},
	}

	var out, stderr bytes.Buffer
	err := runMailboxRename(mock, &out, &stderr, "mb1", "New Name", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.renamedMailboxID != "" {
		t.Errorf("expected no rename call, but renamedMailboxID = %q", mock.renamedMailboxID)
	}
	if !strings.Contains(stderr.String(), "Would rename") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunMailboxRename_ResolveName(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Projects"},
		},
	}

	var out, stderr bytes.Buffer
	err := runMailboxRename(mock, &out, &stderr, "Projects", "Work Projects", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.renamedMailboxID != "mb1" {
		t.Errorf("renamedMailboxID = %q, want %q", mock.renamedMailboxID, "mb1")
	}
	if mock.renamedMailboxName != "Work Projects" {
		t.Errorf("renamedMailboxName = %q, want %q", mock.renamedMailboxName, "Work Projects")
	}
}

func TestRunMailboxRename_NotFound(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox"},
		},
	}

	var out, stderr bytes.Buffer
	err := runMailboxRename(mock, &out, &stderr, "nonexistent", "New Name", false)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected not found error, got: %v", err)
	}
}

func TestRunMailboxRename_APIError(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox"},
		},
		renameMailboxErr: errors.New("server error"),
	}

	var out, stderr bytes.Buffer
	err := runMailboxRename(mock, &out, &stderr, "mb1", "New Name", false)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "failed to rename mailbox") {
		t.Errorf("expected wrapped error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "server error") {
		t.Errorf("expected underlying error, got: %v", err)
	}
}

func TestRunMailboxRename_EmptyName(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	err := runMailboxRename(mock, &out, &stderr, "mb1", "  ", false)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "cannot be empty") {
		t.Errorf("expected empty name error, got: %v", err)
	}
}

func TestResolveMailboxID_ByID(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox", Role: strPtr("inbox")},
		},
	}

	id, err := resolveMailboxID(mock, "mb1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "mb1" {
		t.Errorf("id = %q, want %q", id, "mb1")
	}
}

func TestResolveMailboxID_ByName(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox", Role: strPtr("inbox")},
		},
	}

	id, err := resolveMailboxID(mock, "inbox")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "mb1" {
		t.Errorf("id = %q, want %q", id, "mb1")
	}
}

func TestResolveMailboxID_ByRole(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "My Trash", Role: strPtr("trash")},
		},
	}

	id, err := resolveMailboxID(mock, "trash")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "mb1" {
		t.Errorf("id = %q, want %q", id, "mb1")
	}
}

func TestResolveMailboxID_NotFound(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox"},
		},
	}

	_, err := resolveMailboxID(mock, "nonexistent")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected not found error, got: %v", err)
	}
}
