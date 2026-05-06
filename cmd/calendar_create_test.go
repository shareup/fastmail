package cmd

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

func Test_runCalendarCreate_Success(t *testing.T) {
	mock := &mockCalDAVClient{
		createdCalPath: "/dav/calendars/user/user@fastmail.com/work/",
	}
	var out bytes.Buffer
	err := runCalendarCreate(mock, &out, io.Discard, "Work", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdCalName != "Work" {
		t.Errorf("created name = %q, want %q", mock.createdCalName, "Work")
	}
	want := "/dav/calendars/user/user@fastmail.com/work/"
	if strings.TrimSpace(out.String()) != want {
		t.Errorf("stdout = %q, want %q", out.String(), want+"\n")
	}
}

func Test_runCalendarCreate_EmptyName(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runCalendarCreate(mock, io.Discard, io.Discard, "", false)
	if err == nil {
		t.Fatal("expected error for empty name")
	}
	if !strings.Contains(err.Error(), "cannot be empty") {
		t.Errorf("error should mention empty name, got: %v", err)
	}
}

func Test_runCalendarCreate_WhitespaceName(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runCalendarCreate(mock, io.Discard, io.Discard, "   ", false)
	if err == nil {
		t.Fatal("expected error for whitespace-only name")
	}
}

func Test_runCalendarCreate_RejectsUnsafeName(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runCalendarCreate(mock, io.Discard, io.Discard, "../Work", false)
	if err == nil {
		t.Fatal("expected error for unsafe name")
	}
	if !strings.Contains(err.Error(), "cannot contain") && !strings.Contains(err.Error(), "reserved path characters") {
		t.Errorf("unexpected error: %v", err)
	}
}

func Test_runCalendarCreate_DryRun(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer
	err := runCalendarCreate(mock, io.Discard, &stderr, "Test", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdCalName != "" {
		t.Error("should not have called CreateCalendar in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would create") {
		t.Errorf("stderr should contain dry-run message, got %q", stderr.String())
	}
}

func Test_runCalendarCreate_Error(t *testing.T) {
	mock := &mockCalDAVClient{
		createCalErr: fmt.Errorf("permission denied"),
	}
	err := runCalendarCreate(mock, io.Discard, io.Discard, "Test", false)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("error should mention permission denied, got: %v", err)
	}
}
