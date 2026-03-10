package cmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestRunEmailMarkRead_Success(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	err := runEmailMarkRead(mock, &out, &stderr, []string{"e1", "e2"}, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.setKeywordIDs) != 2 {
		t.Errorf("expected 2 IDs, got %d", len(mock.setKeywordIDs))
	}
	if !mock.setKeywords["$seen"] {
		t.Error("expected $seen keyword to be true")
	}
	if !strings.Contains(stderr.String(), "Marked e1 as read") {
		t.Errorf("expected confirmation message, got: %q", stderr.String())
	}
}

func TestRunEmailMarkRead_DryRun(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	err := runEmailMarkRead(mock, &out, &stderr, []string{"e1"}, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.setKeywordIDs != nil {
		t.Error("should not call SetEmailKeywords in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would mark e1 as read") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailMarkRead_Error(t *testing.T) {
	mock := &mockClient{setKeywordsErr: errors.New("api error")}

	var out, stderr bytes.Buffer
	err := runEmailMarkRead(mock, &out, &stderr, []string{"e1"}, false)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunEmailMarkUnread_Success(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	err := runEmailMarkUnread(mock, &out, &stderr, []string{"e1"}, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.setKeywords["$seen"] != false {
		t.Error("expected $seen keyword to be false")
	}
	if !strings.Contains(stderr.String(), "Marked e1 as unread") {
		t.Errorf("expected confirmation message, got: %q", stderr.String())
	}
}

func TestRunEmailMarkUnread_DryRun(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	err := runEmailMarkUnread(mock, &out, &stderr, []string{"e1"}, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stderr.String(), "Would mark e1 as unread") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailFlag_Success(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	err := runEmailFlag(mock, &out, &stderr, []string{"e1"}, false, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !mock.setKeywords["$flagged"] {
		t.Error("expected $flagged keyword to be true")
	}
	if !strings.Contains(stderr.String(), "Flagged e1") {
		t.Errorf("expected flag message, got: %q", stderr.String())
	}
}

func TestRunEmailFlag_Unflag(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	err := runEmailFlag(mock, &out, &stderr, []string{"e1"}, true, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.setKeywords["$flagged"] != false {
		t.Error("expected $flagged keyword to be false")
	}
	if !strings.Contains(stderr.String(), "Unflagged e1") {
		t.Errorf("expected unflag message, got: %q", stderr.String())
	}
}

func TestRunEmailFlag_DryRun(t *testing.T) {
	mock := &mockClient{}

	var out, stderr bytes.Buffer
	err := runEmailFlag(mock, &out, &stderr, []string{"e1", "e2"}, false, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.setKeywordIDs != nil {
		t.Error("should not call SetEmailKeywords in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would flag e1") {
		t.Errorf("expected dry-run message, got: %q", stderr.String())
	}
}

func TestRunEmailFlag_Error(t *testing.T) {
	mock := &mockClient{setKeywordsErr: errors.New("api error")}

	var out, stderr bytes.Buffer
	err := runEmailFlag(mock, &out, &stderr, []string{"e1"}, false, false)
	if err == nil {
		t.Fatal("expected error")
	}
}
