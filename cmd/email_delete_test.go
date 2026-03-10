package cmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/jmap"
)

func TestRunEmailDelete_ToTrash(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb-trash", Name: "Trash", Role: strPtr("trash")},
		},
	}

	var out, stderr bytes.Buffer
	err := runEmailDelete(mock, nil, &out, &stderr, []string{"e1"}, false, true, false, neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.setMailboxEmailIDs) != 1 || mock.setMailboxEmailIDs[0] != "e1" {
		t.Errorf("expected email [e1] moved, got: %v", mock.setMailboxEmailIDs)
	}
	if !mock.setMailboxIDs["mb-trash"] {
		t.Errorf("expected trash mailbox, got: %v", mock.setMailboxIDs)
	}
	if !strings.Contains(stderr.String(), "Moved e1 to Trash") {
		t.Errorf("expected confirmation, got: %q", stderr.String())
	}
}

func TestRunEmailDelete_ToTrash_DryRun(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	err := runEmailDelete(mock, nil, &out, &stderr, []string{"e1", "e2"}, false, false, true, neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.setMailboxEmailIDs != nil {
		t.Error("should not call SetEmailMailboxes in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would move e1 to Trash") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailDelete_ToTrash_NoTrashMailbox(t *testing.T) {
	mock := &mockClient{
		mailboxes: []jmap.Mailbox{
			{ID: "mb1", Name: "Inbox", Role: strPtr("inbox")},
		},
	}

	var out, stderr bytes.Buffer
	err := runEmailDelete(mock, nil, &out, &stderr, []string{"e1"}, false, true, false, neverInteractive)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "Trash") {
		t.Errorf("expected Trash error, got: %v", err)
	}
}

func TestRunEmailDelete_Permanent_WithForce(t *testing.T) {
	mock := &mockClient{}
	stdin := &bytes.Buffer{}

	var out, stderr bytes.Buffer
	err := runEmailDelete(mock, stdin, &out, &stderr, []string{"e1", "e2"}, true, true, false, neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.destroyedIDs) != 2 {
		t.Errorf("expected 2 destroyed IDs, got %d", len(mock.destroyedIDs))
	}
	if !strings.Contains(stderr.String(), "Permanently deleted e1") {
		t.Errorf("expected confirmation, got: %q", stderr.String())
	}
}

func TestRunEmailDelete_Permanent_ConfirmYes(t *testing.T) {
	mock := &mockClient{}
	stdin := bytes.NewBufferString("y\n")

	var out, stderr bytes.Buffer
	err := runEmailDelete(mock, stdin, &out, &stderr, []string{"e1"}, true, false, false, alwaysInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.destroyedIDs) != 1 {
		t.Errorf("expected 1 destroyed ID, got %d", len(mock.destroyedIDs))
	}
}

func TestRunEmailDelete_Permanent_ConfirmNo(t *testing.T) {
	mock := &mockClient{}
	stdin := bytes.NewBufferString("n\n")

	var out, stderr bytes.Buffer
	err := runEmailDelete(mock, stdin, &out, &stderr, []string{"e1"}, true, false, false, alwaysInteractive)

	if !errors.Is(err, ErrCancelled) {
		t.Errorf("expected ErrCancelled, got: %v", err)
	}
}

func TestRunEmailDelete_Permanent_NonInteractive(t *testing.T) {
	mock := &mockClient{}
	stdin := &bytes.Buffer{}

	var out, stderr bytes.Buffer
	err := runEmailDelete(mock, stdin, &out, &stderr, []string{"e1"}, true, false, false, neverInteractive)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "--force") {
		t.Errorf("expected --force hint, got: %v", err)
	}
}

func TestRunEmailDelete_Permanent_DryRun(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	err := runEmailDelete(mock, nil, &out, &stderr, []string{"e1"}, true, false, true, neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.destroyedIDs != nil {
		t.Error("should not call DestroyEmails in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would permanently delete") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailDelete_Permanent_Error(t *testing.T) {
	mock := &mockClient{destroyEmailErr: errors.New("api error")}
	stdin := &bytes.Buffer{}

	var out, stderr bytes.Buffer
	err := runEmailDelete(mock, stdin, &out, &stderr, []string{"e1"}, true, true, false, neverInteractive)
	if err == nil {
		t.Fatal("expected error")
	}
}
