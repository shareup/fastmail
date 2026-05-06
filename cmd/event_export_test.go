package cmd

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/caldav"
)

func Test_runEventExport_Success(t *testing.T) {
	icsData := []byte("BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:uid-123\r\nSUMMARY:Test\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n")
	mock := &mockCalDAVClient{
		exportData: icsData,
	}
	var out bytes.Buffer
	err := runEventExport(mock, &out, io.Discard, "uid-123", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "BEGIN:VCALENDAR") {
		t.Errorf("output should contain ICS data")
	}
	if mock.exportedUID != "uid-123" {
		t.Errorf("exported UID = %q, want %q", mock.exportedUID, "uid-123")
	}
}

func Test_runEventExport_NotFound(t *testing.T) {
	mock := &mockCalDAVClient{
		exportErr: fmt.Errorf("event %q not found", "missing"),
	}
	err := runEventExport(mock, io.Discard, io.Discard, "missing", "")
	if err == nil {
		t.Fatal("expected error for not found")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error should mention not found, got: %v", err)
	}
}

func Test_runEventExport_WithCalendar(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
		exportData: []byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"),
	}
	err := runEventExport(mock, io.Discard, io.Discard, "uid-123", "Work")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.exportedCalPath != "/cal/work/" {
		t.Errorf("calPath = %q, want %q", mock.exportedCalPath, "/cal/work/")
	}
}
