package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func Test_runEventDelete_SingleForce(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer
	err := runEventDelete(mock, strings.NewReader(""), io.Discard, &stderr, []string{"uid-1"}, "", true, false, neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.deletedEventUID != "uid-1" {
		t.Errorf("deleted UID = %q, want %q", mock.deletedEventUID, "uid-1")
	}
	if !strings.Contains(stderr.String(), "Deleted event") {
		t.Errorf("stderr should contain success message, got %q", stderr.String())
	}
}

func Test_runEventDelete_MultipleForce(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer
	err := runEventDelete(mock, strings.NewReader(""), io.Discard, &stderr, []string{"uid-1", "uid-2"}, "", true, false, neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stderr.String(), "uid-1") || !strings.Contains(stderr.String(), "uid-2") {
		t.Errorf("stderr should mention both UIDs, got %q", stderr.String())
	}
}

func Test_runEventDelete_Confirmed(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runEventDelete(mock, strings.NewReader("y\n"), io.Discard, io.Discard, []string{"uid-1"}, "", false, false, alwaysInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.deletedEventUID != "uid-1" {
		t.Errorf("deleted UID = %q, want %q", mock.deletedEventUID, "uid-1")
	}
}

func Test_runEventDelete_Declined(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runEventDelete(mock, strings.NewReader("n\n"), io.Discard, io.Discard, []string{"uid-1"}, "", false, false, alwaysInteractive)
	if !errors.Is(err, ErrCancelled) {
		t.Errorf("expected ErrCancelled, got: %v", err)
	}
}

func Test_runEventDelete_NonTTYWithoutForce(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runEventDelete(mock, strings.NewReader(""), io.Discard, io.Discard, []string{"uid-1"}, "", false, false, neverInteractive)
	if err == nil {
		t.Fatal("expected error for non-TTY without --force")
	}
	if !strings.Contains(err.Error(), "confirmation required") {
		t.Errorf("error should mention confirmation required, got: %v", err)
	}
}

func Test_runEventDelete_DryRun(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer
	err := runEventDelete(mock, strings.NewReader(""), io.Discard, &stderr, []string{"uid-1", "uid-2"}, "", false, true, neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.deletedEventUID != "" {
		t.Error("DeleteEvent should not be called in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would delete") {
		t.Errorf("stderr should contain dry-run message, got %q", stderr.String())
	}
}

func Test_runEventDelete_Error(t *testing.T) {
	mock := &mockCalDAVClient{
		deleteEventErr: fmt.Errorf("not found"),
	}
	err := runEventDelete(mock, strings.NewReader(""), io.Discard, io.Discard, []string{"uid-1"}, "", true, false, neverInteractive)
	if err == nil {
		t.Fatal("expected error")
	}
}
