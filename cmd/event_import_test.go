package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/caldav"
)

func Test_runEventImport_Success(t *testing.T) {
	// Create a temp .ics file
	dir := t.TempDir()
	icsPath := filepath.Join(dir, "event.ics")
	icsContent := "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:test-uid\r\nSUMMARY:Test\r\nEND:VEVENT\r\nEND:VCALENDAR"
	if err := os.WriteFile(icsPath, []byte(icsContent), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		importedUID: "test-uid",
	}
	var out, stderr bytes.Buffer
	err := runEventImport(mock, &out, &stderr, icsPath, "", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out.String()) != "test-uid" {
		t.Errorf("output = %q, want %q", out.String(), "test-uid\n")
	}
	if !strings.Contains(stderr.String(), "Imported") {
		t.Errorf("stderr should contain success message, got %q", stderr.String())
	}
	if mock.importedCalPath != "/cal/personal/" {
		t.Errorf("calPath = %q, want %q", mock.importedCalPath, "/cal/personal/")
	}
}

func Test_runEventImport_CalendarResolution(t *testing.T) {
	dir := t.TempDir()
	icsPath := filepath.Join(dir, "event.ics")
	if err := os.WriteFile(icsPath, []byte("test"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
			{Path: "/cal/work/", Name: "Work"},
		},
		importedUID: "uid-1",
	}
	err := runEventImport(mock, io.Discard, io.Discard, icsPath, "Work", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.importedCalPath != "/cal/work/" {
		t.Errorf("calPath = %q, want %q", mock.importedCalPath, "/cal/work/")
	}
}

func Test_runEventImport_PathTraversal(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
	}
	err := runEventImport(mock, io.Discard, io.Discard, "../../../etc/passwd", "", false)
	if err == nil {
		t.Fatal("expected error for path traversal")
	}
	if !strings.Contains(err.Error(), "invalid file path") {
		t.Errorf("error should mention invalid file path, got: %v", err)
	}
}

func Test_runEventImport_DryRun(t *testing.T) {
	dir := t.TempDir()
	icsPath := filepath.Join(dir, "event.ics")
	icsContent := "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:test-uid\r\nSUMMARY:Test\r\nDTSTART:20240315T100000Z\r\nDTEND:20240315T110000Z\r\nEND:VEVENT\r\nEND:VCALENDAR"
	if err := os.WriteFile(icsPath, []byte(icsContent), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
	}
	var stderr bytes.Buffer
	err := runEventImport(mock, io.Discard, &stderr, icsPath, "", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.importedData != nil {
		t.Error("ImportICS should not be called in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would import") {
		t.Errorf("stderr should contain dry-run message, got %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), "default calendar") {
		t.Errorf("stderr should mention default calendar, got %q", stderr.String())
	}
}

func Test_runEventImport_FileNotFound(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
	}
	err := runEventImport(mock, io.Discard, io.Discard, "/nonexistent/file.ics", "", false)
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func Test_runEventImport_DryRun_InvalidICS(t *testing.T) {
	dir := t.TempDir()
	icsPath := filepath.Join(dir, "invalid.ics")
	if err := os.WriteFile(icsPath, []byte("not an ics file"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	err := runEventImport(nil, io.Discard, io.Discard, icsPath, "", true)
	if err == nil {
		t.Fatal("expected error for invalid ICS")
	}
	if !strings.Contains(err.Error(), "failed to parse") {
		t.Errorf("unexpected error: %v", err)
	}
}
