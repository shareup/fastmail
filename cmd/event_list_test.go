package cmd

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/shareup/fastmail/internal/caldav"
)

func Test_runEventList_Empty(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
	}
	var out, stderr bytes.Buffer
	err := runEventList(mock, &out, &stderr, eventListOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.String() != "" {
		t.Errorf("stdout should be empty, got %q", out.String())
	}
	if !strings.Contains(stderr.String(), "No events found") {
		t.Errorf("stderr should contain 'No events found', got %q", stderr.String())
	}
}

func Test_runEventList_Multiple(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Meeting", Start: time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC), End: time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC)},
			{UID: "uid-2", Summary: "Lunch", Start: time.Date(2024, 3, 15, 12, 0, 0, 0, time.UTC), End: time.Date(2024, 3, 15, 13, 0, 0, 0, time.UTC)},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "Meeting") {
		t.Errorf("output should contain 'Meeting'")
	}
	if !strings.Contains(out.String(), "Lunch") {
		t.Errorf("output should contain 'Lunch'")
	}
}

func Test_runEventList_CalendarFilter(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Work Meeting"},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format:   FormatPlain,
		calendar: "Work",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.listCalPath != "/cal/work/" {
		t.Errorf("listCalPath = %q, want %q", mock.listCalPath, "/cal/work/")
	}
}

func Test_runEventList_CalendarFilterWithSpaces(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/shareup/", Name: "Shareup"},
			{Path: "/cal/shareup-anthony/", Name: "Shareup - Anthony"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Team Standup"},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format:   FormatPlain,
		calendar: "Shareup - Anthony",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.listCalPath != "/cal/shareup-anthony/" {
		t.Errorf("listCalPath = %q, want %q", mock.listCalPath, "/cal/shareup-anthony/")
	}
}

func Test_runEventList_Quiet(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Event 1"},
			{UID: "uid-2", Summary: "Event 2"},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{quiet: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
}

func Test_runEventList_JSON(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Meeting", Start: time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC)},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{format: FormatJSON})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), `"uid"`) {
		t.Errorf("JSON output should contain 'uid' key")
	}
}

func Test_runEventList_JSONL(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Event 1"},
			{UID: "uid-2", Summary: "Event 2"},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{format: FormatJSONL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSONL lines, got %d", len(lines))
	}
}

func Test_runEventList_Table(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Meeting", Start: time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC)},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{format: FormatTable})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "UID") {
		t.Errorf("table should contain header 'UID'")
	}
	if !strings.Contains(out.String(), "Meeting") {
		t.Errorf("table should contain 'Meeting'")
	}
}

func Test_runEventList_Fields(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Meeting", Location: "Room 1"},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format: FormatJSON,
		fields: []string{"uid", "location"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), `"location"`) {
		t.Errorf("output should contain 'location' field")
	}
	if strings.Contains(out.String(), `"summary"`) {
		t.Errorf("output should NOT contain 'summary' field when not requested")
	}
}

func Test_runEventList_Ascending(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Later", Start: time.Date(2024, 3, 16, 10, 0, 0, 0, time.UTC)},
			{UID: "uid-2", Summary: "Earlier", Start: time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC)},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format:    FormatPlain,
		ascending: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// In ascending order, Earlier should come first
	idx1 := strings.Index(out.String(), "Earlier")
	idx2 := strings.Index(out.String(), "Later")
	if idx1 > idx2 {
		t.Error("ascending order: Earlier should come before Later")
	}
}

func Test_runEventList_Limit(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Event 1"},
			{UID: "uid-2", Summary: "Event 2"},
			{UID: "uid-3", Summary: "Event 3"},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format: FormatPlain,
		limit:  2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Errorf("expected 2 lines with limit=2, got %d", len(lines))
	}
}

func Test_runEventList_Error(t *testing.T) {
	mock := &mockCalDAVClient{
		calendarsErr: fmt.Errorf("connection refused"),
	}
	err := runEventList(mock, io.Discard, io.Discard, eventListOptions{format: FormatPlain})
	if err == nil {
		t.Fatal("expected error")
	}
}

func Test_runEventList_TimeRangeFilter(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Event"},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format: FormatPlain,
		after:  "2024-03-01",
		before: "2024-03-31",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.listFilter.Start == nil {
		t.Error("start should be set")
	}
	if mock.listFilter.End == nil {
		t.Error("end should be set")
	}
}

func Test_runEventList_SummaryFilter(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Team Meeting"},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format:  FormatPlain,
		summary: "Meeting",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.listFilter.Summary != "Meeting" {
		t.Errorf("listFilter.Summary = %q, want %q", mock.listFilter.Summary, "Meeting")
	}
}

func Test_runEventList_LocationFilter(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Meeting", Location: "Room 42"},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format:   FormatPlain,
		location: "Room 42",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.listFilter.Location != "Room 42" {
		t.Errorf("listFilter.Location = %q, want %q", mock.listFilter.Location, "Room 42")
	}
}

func Test_runEventList_StatusFilter(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Meeting", Status: "CONFIRMED"},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format: FormatPlain,
		status: "CONFIRMED",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.listFilter.Status != "CONFIRMED" {
		t.Errorf("listFilter.Status = %q, want %q", mock.listFilter.Status, "CONFIRMED")
	}
}

func Test_runEventList_MultipleFilters(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{UID: "uid-1", Summary: "Team Meeting", Location: "Room 42", Status: "CONFIRMED"},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format:   FormatPlain,
		summary:  "Meeting",
		location: "Room 42",
		status:   "CONFIRMED",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.listFilter.Summary != "Meeting" {
		t.Errorf("listFilter.Summary = %q, want %q", mock.listFilter.Summary, "Meeting")
	}
	if mock.listFilter.Location != "Room 42" {
		t.Errorf("listFilter.Location = %q, want %q", mock.listFilter.Location, "Room 42")
	}
	if mock.listFilter.Status != "CONFIRMED" {
		t.Errorf("listFilter.Status = %q, want %q", mock.listFilter.Status, "CONFIRMED")
	}
}

func Test_runEventList_RecurringField(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{
				UID:          "recurring-uid",
				Summary:      "Yearly Review",
				Start:        time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC),
				End:          time.Date(2025, 2, 1, 11, 0, 0, 0, time.UTC),
				Recurring:    true,
				RecurrenceID: "20250201T100000Z",
			},
			{
				UID:     "single-uid",
				Summary: "One-off Meeting",
				Start:   time.Date(2025, 2, 15, 10, 0, 0, 0, time.UTC),
				End:     time.Date(2025, 2, 15, 11, 0, 0, 0, time.UTC),
			},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format: FormatJSON,
		fields: []string{"uid", "summary", "start", "recurring"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, `"recurring"`) {
		t.Errorf("JSON output should contain 'recurring' field")
	}
	// The recurring event should have recurring:true
	if !strings.Contains(output, `"recurring": true`) {
		t.Errorf("recurring event should have recurring:true, got: %s", output)
	}
	// The non-recurring event should have recurring:false
	if !strings.Contains(output, `"recurring": false`) {
		t.Errorf("non-recurring event should have recurring:false, got: %s", output)
	}
}

func Test_runEventList_RecurringFieldPlain(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{
				UID:       "recurring-uid",
				Summary:   "Daily Standup",
				Start:     time.Date(2025, 3, 1, 9, 0, 0, 0, time.UTC),
				End:       time.Date(2025, 3, 1, 9, 30, 0, 0, time.UTC),
				Recurring: true,
			},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format: FormatPlain,
		fields: []string{"uid", "recurring"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "true") {
		t.Errorf("plain output should contain 'true' for recurring field, got: %q", out.String())
	}
}

func Test_runEventList_RecurRuleField(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{
				UID:       "recurring-uid",
				Summary:   "Weekly Standup",
				Start:     time.Date(2025, 3, 1, 9, 0, 0, 0, time.UTC),
				End:       time.Date(2025, 3, 1, 9, 30, 0, 0, time.UTC),
				RecurRule: "FREQ=WEEKLY",
				Recurring: true,
			},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format: FormatJSON,
		fields: []string{"uid", "summary", "recurRule"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, `"recurRule": "FREQ=WEEKLY"`) {
		t.Errorf("JSON output should contain recurRule value, got: %s", output)
	}
}

func Test_runEventList_RecurrenceAlias(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
		events: []caldav.Event{
			{
				UID:       "recurring-uid",
				Summary:   "Weekly Standup",
				Start:     time.Date(2025, 3, 1, 9, 0, 0, 0, time.UTC),
				End:       time.Date(2025, 3, 1, 9, 30, 0, 0, time.UTC),
				RecurRule: "FREQ=WEEKLY",
				Recurring: true,
			},
		},
	}
	var out bytes.Buffer
	err := runEventList(mock, &out, io.Discard, eventListOptions{
		format: FormatJSON,
		fields: []string{"uid", "summary", "recurrence"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, `"recurrence": "FREQ=WEEKLY"`) {
		t.Errorf("JSON output should contain recurrence alias value, got: %s", output)
	}
}

func Test_parseDateTime(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"2024-03-15", true},
		{"2024-03-15T10:00:00", true},
		{"2024-03-15T10:00:00Z", true},
		{"2024-03-15T10:00:00-05:00", true},
		{"not-a-date", false},
		{"", false},
	}
	for _, tt := range tests {
		_, err := parseDateTime(tt.input)
		if tt.valid && err != nil {
			t.Errorf("parseDateTime(%q) unexpected error: %v", tt.input, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("parseDateTime(%q) expected error", tt.input)
		}
	}
}
