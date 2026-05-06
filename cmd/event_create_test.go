package cmd

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/caldav"
)

func Test_runEventCreate_Success(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		createdEventUID: "new-uid-123",
	}
	var out bytes.Buffer
	err := runEventCreate(mock, &out, io.Discard, eventCreateOptions{
		summary: "Meeting",
		start:   "2024-03-15T10:00:00Z",
		end:     "2024-03-15T11:00:00Z",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out.String()) != "new-uid-123" {
		t.Errorf("output = %q, want %q", out.String(), "new-uid-123\n")
	}
	if mock.createdEventData == nil {
		t.Fatal("CreateEvent was not called")
	}
	if mock.createdEventData.Summary != "Meeting" {
		t.Errorf("summary = %q, want %q", mock.createdEventData.Summary, "Meeting")
	}
}

func Test_runEventCreate_WithDetails(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		createdEventUID: "uid-1",
	}
	var out bytes.Buffer
	err := runEventCreate(mock, &out, io.Discard, eventCreateOptions{
		summary:     "Review",
		start:       "2024-03-15T14:00:00Z",
		end:         "2024-03-15T15:00:00Z",
		location:    "Room 42",
		description: "Quarterly review",
		status:      "confirmed",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdEventData.Location != "Room 42" {
		t.Errorf("location = %q, want %q", mock.createdEventData.Location, "Room 42")
	}
	if mock.createdEventData.Description != "Quarterly review" {
		t.Errorf("description = %q, want %q", mock.createdEventData.Description, "Quarterly review")
	}
}

func Test_runEventCreate_AllDay(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		createdEventUID: "uid-1",
	}
	err := runEventCreate(mock, io.Discard, io.Discard, eventCreateOptions{
		summary: "Holiday",
		start:   "2024-12-25",
		end:     "2024-12-26",
		allDay:  true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !mock.createdEventData.AllDay {
		t.Error("AllDay should be true")
	}
}

func Test_runEventCreate_InputJSON(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		createdEventUID: "uid-1",
	}
	inputJSON := `{"summary":"JSON Event","start":"2024-03-15T10:00:00Z","end":"2024-03-15T11:00:00Z"}`
	var out bytes.Buffer
	err := runEventCreate(mock, &out, io.Discard, eventCreateOptions{
		inputJSON: inputJSON,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdEventData.Summary != "JSON Event" {
		t.Errorf("summary = %q, want %q", mock.createdEventData.Summary, "JSON Event")
	}
}

func Test_runEventCreate_InputJSON_MatchesFlagDateParsing(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		createdEventUID: "uid-1",
	}
	inputJSON := `{"summary":"JSON Event","start":"2024-03-15T10:00:00","end":"2024-03-15T11:00:00"}`
	err := runEventCreate(mock, io.Discard, io.Discard, eventCreateOptions{
		inputJSON: inputJSON,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdEventData.Start.IsZero() || mock.createdEventData.End.IsZero() {
		t.Fatal("expected parsed start/end times")
	}
}

func Test_runEventCreate_InputJSON_AllDayDateOnly(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		createdEventUID: "uid-1",
	}
	inputJSON := `{"summary":"Holiday","start":"2024-12-25","end":"2024-12-26","allDay":true}`
	err := runEventCreate(mock, io.Discard, io.Discard, eventCreateOptions{
		inputJSON: inputJSON,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !mock.createdEventData.AllDay {
		t.Fatal("expected all-day event")
	}
}

func Test_runEventCreate_InputJSON_RejectsUnknownField(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runEventCreate(mock, io.Discard, io.Discard, eventCreateOptions{
		inputJSON: `{"summary":"JSON Event","start":"2024-03-15T10:00:00Z","end":"2024-03-15T11:00:00Z","bogus":true}`,
	})
	if err == nil {
		t.Fatal("expected error for unknown field")
	}
	if !strings.Contains(err.Error(), "invalid --input-json") {
		t.Errorf("expected input-json error, got %v", err)
	}
}

func Test_runEventCreate_InputJSON_RequiresSummary(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runEventCreate(mock, io.Discard, io.Discard, eventCreateOptions{
		inputJSON: `{"start":"2024-03-15T10:00:00Z","end":"2024-03-15T11:00:00Z"}`,
	})
	if err == nil {
		t.Fatal("expected error for missing summary")
	}
	if !strings.Contains(err.Error(), "--summary is required") {
		t.Errorf("unexpected error: %v", err)
	}
}

func Test_runEventCreate_MissingSummary(t *testing.T) {
	err := runEventCreate(&mockCalDAVClient{}, io.Discard, io.Discard, eventCreateOptions{
		start: "2024-03-15T10:00:00Z",
		end:   "2024-03-15T11:00:00Z",
	})
	if err == nil {
		t.Fatal("expected error for missing summary")
	}
	if !strings.Contains(err.Error(), "--summary") {
		t.Errorf("error should mention --summary, got: %v", err)
	}
}

func Test_runEventCreate_MissingStart(t *testing.T) {
	err := runEventCreate(&mockCalDAVClient{}, io.Discard, io.Discard, eventCreateOptions{
		summary: "Test",
		end:     "2024-03-15T11:00:00Z",
	})
	if err == nil {
		t.Fatal("expected error for missing start")
	}
}

func Test_runEventCreate_MissingEnd(t *testing.T) {
	err := runEventCreate(&mockCalDAVClient{}, io.Discard, io.Discard, eventCreateOptions{
		summary: "Test",
		start:   "2024-03-15T10:00:00Z",
	})
	if err == nil {
		t.Fatal("expected error for missing end")
	}
}

func Test_runEventCreate_DryRun(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
	}
	var stderr bytes.Buffer
	err := runEventCreate(mock, io.Discard, &stderr, eventCreateOptions{
		summary: "Test",
		start:   "2024-03-15T10:00:00Z",
		end:     "2024-03-15T11:00:00Z",
		dryRun:  true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdEventData != nil {
		t.Error("CreateEvent should not be called in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would create event") {
		t.Errorf("stderr should contain dry-run message, got %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), "Calendar: default calendar") {
		t.Errorf("stderr should contain default calendar target, got %q", stderr.String())
	}
}

func Test_runEventCreate_CalendarResolution(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
			{Path: "/cal/work/", Name: "Work"},
		},
		createdEventUID: "uid-1",
	}
	err := runEventCreate(mock, io.Discard, io.Discard, eventCreateOptions{
		summary:  "Work Meeting",
		start:    "2024-03-15T10:00:00Z",
		end:      "2024-03-15T11:00:00Z",
		calendar: "Work",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdEventPath != "/cal/work/" {
		t.Errorf("calPath = %q, want %q", mock.createdEventPath, "/cal/work/")
	}
}

func Test_runEventCreate_Error(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		createEventErr: fmt.Errorf("server error"),
	}
	err := runEventCreate(mock, io.Discard, io.Discard, eventCreateOptions{
		summary: "Test",
		start:   "2024-03-15T10:00:00Z",
		end:     "2024-03-15T11:00:00Z",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func Test_runEventCreate_InvalidDate(t *testing.T) {
	err := runEventCreate(&mockCalDAVClient{}, io.Discard, io.Discard, eventCreateOptions{
		summary: "Test",
		start:   "not-a-date",
		end:     "2024-03-15T11:00:00Z",
	})
	if err == nil {
		t.Fatal("expected error for invalid date")
	}
}

func Test_runEventCreate_DefaultCalendar(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		createdEventUID: "uid-1",
	}
	err := runEventCreate(mock, io.Discard, io.Discard, eventCreateOptions{
		summary: "Test",
		start:   "2024-03-15T10:00:00Z",
		end:     "2024-03-15T11:00:00Z",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdEventPath != "/cal/personal/" {
		t.Errorf("calPath = %q, want default calendar path", mock.createdEventPath)
	}
}

func Test_runEventCreate_StdinDescription(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		createdEventUID: "uid-1",
	}
	err := runEventCreate(mock, io.Discard, io.Discard, eventCreateOptions{
		summary:     "Meeting",
		start:       "2024-03-15T10:00:00Z",
		end:         "2024-03-15T11:00:00Z",
		description: "Piped description text",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdEventData.Description != "Piped description text" {
		t.Errorf("description = %q, want %q", mock.createdEventData.Description, "Piped description text")
	}
}
