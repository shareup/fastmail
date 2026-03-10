package cmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/jmap"
)

func TestRunEmailCount_Success(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{"e1", "e2", "e3"},
		queryEmailTotal: 42,
	}

	var out, stderr bytes.Buffer
	opts := emailCountOptions{}
	err := runEmailCount(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(out.String()) != "42" {
		t.Errorf("expected 42, got: %q", out.String())
	}
}

func TestRunEmailCount_Zero(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{},
		queryEmailTotal: 0,
	}

	var out, stderr bytes.Buffer
	opts := emailCountOptions{}
	err := runEmailCount(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(out.String()) != "0" {
		t.Errorf("expected 0, got: %q", out.String())
	}
}

func TestRunEmailCount_WithMailbox(t *testing.T) {
	mock := &mockClient{
		mailboxes:       []jmap.Mailbox{{ID: "mb1", Name: "Inbox"}},
		queryEmailIDs:   []string{},
		queryEmailTotal: 10,
	}

	var out, stderr bytes.Buffer
	opts := emailCountOptions{mailbox: "Inbox"}
	err := runEmailCount(mock, &out, &stderr, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.queriedOpts.MailboxID != "mb1" {
		t.Errorf("expected mailbox ID mb1, got: %q", mock.queriedOpts.MailboxID)
	}
}

func TestRunEmailCount_Error(t *testing.T) {
	mock := &mockClient{queryEmailErr: errors.New("api error")}

	var out, stderr bytes.Buffer
	opts := emailCountOptions{}
	err := runEmailCount(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunEmailCount_CCFilter(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{},
		queryEmailTotal: 5,
	}

	var out, stderr bytes.Buffer
	opts := emailCountOptions{cc: "carol@example.com"}
	err := runEmailCount(mock, &out, &stderr, opts)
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

func TestRunEmailCount_BCCFilter(t *testing.T) {
	mock := &mockClient{
		queryEmailIDs:   []string{},
		queryEmailTotal: 3,
	}

	var out, stderr bytes.Buffer
	opts := emailCountOptions{bcc: "secret@example.com"}
	err := runEmailCount(mock, &out, &stderr, opts)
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

func TestRunEmailCount_InvalidDate(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	opts := emailCountOptions{before: "invalid"}
	err := runEmailCount(mock, &out, &stderr, opts)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "--before") {
		t.Errorf("expected --before error, got: %v", err)
	}
}
