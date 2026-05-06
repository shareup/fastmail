package cmd

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/caldav"
)

func Test_runEventUpdate_Success(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer
	err := runEventUpdate(mock, io.Discard, &stderr, "uid-123", eventUpdateOptions{
		summary: "Updated Title",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.updatedEventUID != "uid-123" {
		t.Errorf("updated UID = %q, want %q", mock.updatedEventUID, "uid-123")
	}
	if mock.updatedEventData.Summary != "Updated Title" {
		t.Errorf("updated summary = %q, want %q", mock.updatedEventData.Summary, "Updated Title")
	}
	if !strings.Contains(stderr.String(), "Updated event") {
		t.Errorf("stderr should contain success message, got %q", stderr.String())
	}
}

func Test_runEventUpdate_PartialUpdate(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runEventUpdate(mock, io.Discard, io.Discard, "uid-123", eventUpdateOptions{
		location: "New Room",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.updatedEventData.Location != "New Room" {
		t.Errorf("location = %q, want %q", mock.updatedEventData.Location, "New Room")
	}
	// Summary should be empty (not changed)
	if mock.updatedEventData.Summary != "" {
		t.Errorf("summary should be empty for partial update, got %q", mock.updatedEventData.Summary)
	}
}

func Test_runEventUpdate_InputJSON(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runEventUpdate(mock, io.Discard, io.Discard, "uid-123", eventUpdateOptions{
		inputJSON: `{"summary":"JSON Update","location":"Room 5"}`,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.updatedEventData.Summary != "JSON Update" {
		t.Errorf("summary = %q, want %q", mock.updatedEventData.Summary, "JSON Update")
	}
	if mock.updatedEventData.Location != "Room 5" {
		t.Errorf("location = %q, want %q", mock.updatedEventData.Location, "Room 5")
	}
}

func Test_runEventUpdate_InputJSON_MatchesFlagDateParsing(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runEventUpdate(mock, io.Discard, io.Discard, "uid-123", eventUpdateOptions{
		inputJSON: `{"start":"2024-03-16T14:00:00","end":"2024-03-16T15:00:00"}`,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.updatedEventData.Start.IsZero() || mock.updatedEventData.End.IsZero() {
		t.Fatal("expected parsed start/end times")
	}
}

func Test_runEventUpdate_InputJSON_RejectsUnknownField(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runEventUpdate(mock, io.Discard, io.Discard, "uid-123", eventUpdateOptions{
		inputJSON: `{"summary":"JSON Update","bogus":true}`,
	})
	if err == nil {
		t.Fatal("expected error for unknown field")
	}
	if !strings.Contains(err.Error(), "invalid --input-json") {
		t.Errorf("expected input-json error, got %v", err)
	}
}

func Test_runEventUpdate_DryRun(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer
	err := runEventUpdate(mock, io.Discard, &stderr, "uid-123", eventUpdateOptions{
		summary: "New Title",
		dryRun:  true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.updatedEventData != nil {
		t.Error("UpdateEvent should not be called in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would update") {
		t.Errorf("stderr should contain dry-run message, got %q", stderr.String())
	}
}

func Test_runEventUpdate_DryRun_WithCalendarTarget(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer
	err := runEventUpdate(mock, io.Discard, &stderr, "uid-123", eventUpdateOptions{
		summary:  "New Title",
		calendar: "Work",
		dryRun:   true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stderr.String(), "Calendar: Work") {
		t.Errorf("stderr should contain literal calendar target, got %q", stderr.String())
	}
}

func Test_runEventUpdate_Error(t *testing.T) {
	mock := &mockCalDAVClient{
		updateEventErr: fmt.Errorf("not found"),
	}
	err := runEventUpdate(mock, io.Discard, io.Discard, "uid-123", eventUpdateOptions{
		summary: "Test",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func Test_runEventUpdate_WithCalendar(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	err := runEventUpdate(mock, io.Discard, io.Discard, "uid-123", eventUpdateOptions{
		summary:  "Work Update",
		calendar: "Work",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.updatedEventPath != "/cal/work/" {
		t.Errorf("calPath = %q, want %q", mock.updatedEventPath, "/cal/work/")
	}
}

func Test_runEventUpdate_UpdateTimes(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runEventUpdate(mock, io.Discard, io.Discard, "uid-123", eventUpdateOptions{
		start: "2024-03-16T14:00:00Z",
		end:   "2024-03-16T15:00:00Z",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.updatedEventData.Start.IsZero() {
		t.Error("start time should be set")
	}
	if mock.updatedEventData.End.IsZero() {
		t.Error("end time should be set")
	}
}

func Test_eventUpdateSchema_AllFieldsOptional(t *testing.T) {
	if strings.Contains(eventUpdateSchema, `"required"`) {
		t.Error("update schema should not have required fields (PATCH semantics)")
	}
	if !strings.Contains(eventUpdateSchema, `"summary"`) {
		t.Error("update schema should include summary field")
	}
	if !strings.Contains(eventUpdateSchema, "Partial update") {
		t.Error("update schema should describe partial update semantics")
	}
}
