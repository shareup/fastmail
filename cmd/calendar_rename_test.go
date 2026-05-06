package cmd

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/caldav"
)

func Test_runCalendarRename_Success(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	var stderr bytes.Buffer
	err := runCalendarRename(mock, io.Discard, &stderr, "Work", "Business", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.renamedCalPath != "/cal/work/" {
		t.Errorf("renamed path = %q, want %q", mock.renamedCalPath, "/cal/work/")
	}
	if mock.renamedCalName != "Business" {
		t.Errorf("renamed name = %q, want %q", mock.renamedCalName, "Business")
	}
	if !strings.Contains(stderr.String(), "Renamed calendar") {
		t.Errorf("stderr should contain success message, got %q", stderr.String())
	}
}

func Test_runCalendarRename_EmptyNewName(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runCalendarRename(mock, io.Discard, io.Discard, "Work", "", false)
	if err == nil {
		t.Fatal("expected error for empty new name")
	}
	if !strings.Contains(err.Error(), "cannot be empty") {
		t.Errorf("error should mention empty name, got: %v", err)
	}
}

func Test_runCalendarRename_NotFound(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{},
	}
	err := runCalendarRename(mock, io.Discard, io.Discard, "Missing", "New", false)
	if err == nil {
		t.Fatal("expected error for missing calendar")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error should mention not found, got: %v", err)
	}
}

func Test_runCalendarRename_DryRun(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	var stderr bytes.Buffer
	err := runCalendarRename(mock, io.Discard, &stderr, "Work", "Business", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.renamedCalPath != "" {
		t.Error("should not have called RenameCalendar in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would rename") {
		t.Errorf("stderr should contain dry-run message, got %q", stderr.String())
	}
}

func Test_runCalendarRename_Error(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
		renameCalErr: fmt.Errorf("server error"),
	}
	err := runCalendarRename(mock, io.Discard, io.Discard, "Work", "Business", false)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "server error") {
		t.Errorf("error should mention server error, got: %v", err)
	}
}

func Test_runCalendarRename_CaseInsensitive(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
	}
	err := runCalendarRename(mock, io.Discard, io.Discard, "personal", "My Calendar", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.renamedCalPath != "/cal/personal/" {
		t.Errorf("renamed path = %q, want %q", mock.renamedCalPath, "/cal/personal/")
	}
}
