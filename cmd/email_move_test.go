package cmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/jmap"
)

func TestRunEmailMove_Success(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb-archive", Name: "Archive", Role: strPtr("archive")},
		},
	}

	var out, stderr bytes.Buffer
	err := runEmailMove(mock, &out, &stderr, "e1", "Archive", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.setMailboxEmailIDs) != 1 || mock.setMailboxEmailIDs[0] != "e1" {
		t.Errorf("expected email ID [e1], got: %v", mock.setMailboxEmailIDs)
	}
	if !mock.setMailboxIDs["mb-archive"] {
		t.Errorf("expected mailbox ID mb-archive, got: %v", mock.setMailboxIDs)
	}
	if !strings.Contains(stderr.String(), "Moved e1 to Archive") {
		t.Errorf("expected confirmation, got: %q", stderr.String())
	}
}

func TestRunEmailMove_ByRole(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb-trash", Name: "Trash", Role: strPtr("trash")},
		},
	}

	var out, stderr bytes.Buffer
	err := runEmailMove(mock, &out, &stderr, "e1", "trash", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !mock.setMailboxIDs["mb-trash"] {
		t.Errorf("expected mailbox mb-trash, got: %v", mock.setMailboxIDs)
	}
}

func TestRunEmailMove_DryRun(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Archive"},
		},
	}

	var out, stderr bytes.Buffer
	err := runEmailMove(mock, &out, &stderr, "e1", "Archive", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.setMailboxEmailIDs != nil {
		t.Error("should not call SetEmailMailboxes in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would move") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailMove_MailboxNotFound(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox"},
		},
	}

	var out, stderr bytes.Buffer
	err := runEmailMove(mock, &out, &stderr, "e1", "Nonexistent", false)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected not found error, got: %v", err)
	}
}

func TestRunEmailMove_SetError(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Archive"},
		},
		setMailboxErr: errors.New("api error"),
	}

	var out, stderr bytes.Buffer
	err := runEmailMove(mock, &out, &stderr, "e1", "Archive", false)
	if err == nil {
		t.Fatal("expected error")
	}
}
