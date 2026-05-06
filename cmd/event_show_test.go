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

func Test_runEventShow_Success(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:         "uid-123",
			Summary:     "Team Meeting",
			Description: "Weekly sync",
			Location:    "Room 42",
			Status:      "CONFIRMED",
			Start:       time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC),
			End:         time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC),
			Organizer:   "boss@example.com",
			Attendees:   []string{"alice@example.com", "bob@example.com"},
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "uid-123", eventShowOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, "uid-123") {
		t.Errorf("output should contain UID")
	}
	if !strings.Contains(output, "Team Meeting") {
		t.Errorf("output should contain summary")
	}
	if !strings.Contains(output, "Room 42") {
		t.Errorf("output should contain location")
	}
	if !strings.Contains(output, "CONFIRMED") {
		t.Errorf("output should contain status")
	}
	if !strings.Contains(output, "boss@example.com") {
		t.Errorf("output should contain organizer")
	}
	if !strings.Contains(output, "alice@example.com") {
		t.Errorf("output should contain attendees")
	}
	if !strings.Contains(output, "Weekly sync") {
		t.Errorf("output should contain description")
	}
}

func Test_runEventShow_NotFound(t *testing.T) {
	mock := &mockCalDAVClient{
		eventErr: fmt.Errorf("event %q not found", "missing-uid"),
	}
	err := runEventShow(mock, io.Discard, io.Discard, "missing-uid", eventShowOptions{format: FormatPlain})
	if err == nil {
		t.Fatal("expected error for not found")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error should mention not found, got: %v", err)
	}
}

func Test_runEventShow_JSON(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:     "uid-123",
			Summary: "Meeting",
			Start:   time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC),
			End:     time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC),
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "uid-123", eventShowOptions{format: FormatJSON})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), `"uid"`) {
		t.Errorf("JSON output should contain 'uid' key")
	}
	if !strings.Contains(out.String(), `"summary"`) {
		t.Errorf("JSON output should contain 'summary' key")
	}
}

func Test_runEventShow_JSONL(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:     "uid-123",
			Summary: "Meeting",
			Start:   time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC),
			End:     time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC),
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "uid-123", eventShowOptions{format: FormatJSONL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("JSONL should produce 1 line, got %d", len(lines))
	}
}

func Test_runEventShow_Fields(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:     "uid-123",
			Summary: "Meeting",
			Start:   time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC),
			End:     time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC),
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "uid-123", eventShowOptions{
		format: FormatJSON,
		fields: []string{"uid", "summary"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(out.String(), `"location"`) {
		t.Errorf("output should NOT contain 'location' when not requested")
	}
}

func Test_runEventShow_CalendarSpecified(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
		event: &caldav.Event{
			UID:     "uid-123",
			Summary: "Work Meeting",
			Start:   time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC),
			End:     time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC),
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "uid-123", eventShowOptions{
		format:   FormatPlain,
		calendar: "Work",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.gotEventCalPath != "/cal/work/" {
		t.Errorf("calPath = %q, want %q", mock.gotEventCalPath, "/cal/work/")
	}
}

func Test_runEventShow_FieldsText(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:         "uid-123",
			Summary:     "Team Meeting",
			Description: "Weekly sync",
			Location:    "Room 42",
			Status:      "CONFIRMED",
			Start:       time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC),
			End:         time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC),
			Organizer:   "boss@example.com",
			Attendees:   []string{"alice@example.com", "bob@example.com"},
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "uid-123", eventShowOptions{
		format: FormatPlain,
		fields: []string{"uid", "summary"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, "uid: uid-123") {
		t.Errorf("output should contain 'uid: uid-123', got: %q", output)
	}
	if !strings.Contains(output, "summary: Team Meeting") {
		t.Errorf("output should contain 'summary: Team Meeting', got: %q", output)
	}
	if strings.Contains(output, "Room 42") {
		t.Errorf("output should NOT contain location when not requested, got: %q", output)
	}
	if strings.Contains(output, "Weekly sync") {
		t.Errorf("output should NOT contain description when not requested, got: %q", output)
	}
	if strings.Contains(output, "boss@example.com") {
		t.Errorf("output should NOT contain organizer when not requested, got: %q", output)
	}
}

func Test_runEventShow_FieldsTextAttendees(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "uid-123",
			Summary:   "Meeting",
			Start:     time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC),
			End:       time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC),
			Attendees: []string{"alice@example.com", "bob@example.com"},
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "uid-123", eventShowOptions{
		format: FormatPlain,
		fields: []string{"attendees"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, "attendees: alice@example.com, bob@example.com") {
		t.Errorf("attendees should be comma-joined, got: %q", output)
	}
}

func Test_runEventShow_RecurrenceRule(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "recurring-uid",
			Summary:   "Yearly Review",
			Start:     time.Date(2020, 2, 1, 10, 0, 0, 0, time.UTC),
			End:       time.Date(2020, 2, 1, 11, 0, 0, 0, time.UTC),
			RecurRule: "FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=1",
			Recurring: true,
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "recurring-uid", eventShowOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, "Recurrence: Every year on February 1") {
		t.Errorf("output should contain human-readable recurrence rule, got: %q", output)
	}
}

func Test_runEventShow_RecurrenceRuleWeekly(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "weekly-uid",
			Summary:   "Team Standup",
			Start:     time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC),
			End:       time.Date(2024, 1, 1, 9, 30, 0, 0, time.UTC),
			RecurRule: "FREQ=WEEKLY;BYDAY=MO,WE,FR",
			Recurring: true,
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "weekly-uid", eventShowOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, "Recurrence: Every week on Monday, Wednesday, Friday") {
		t.Errorf("output should contain human-readable weekly rule, got: %q", output)
	}
}

func Test_runEventShow_RecurrenceJSON(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "recurring-uid",
			Summary:   "Yearly Review",
			Start:     time.Date(2020, 2, 1, 10, 0, 0, 0, time.UTC),
			End:       time.Date(2020, 2, 1, 11, 0, 0, 0, time.UTC),
			RecurRule: "FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=1",
			Recurring: true,
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "recurring-uid", eventShowOptions{format: FormatJSON})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	// JSON should contain raw RRULE (machine-readable)
	if !strings.Contains(output, `"recurRule": "FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=1"`) {
		t.Errorf("JSON should contain raw recurRule, got: %s", output)
	}
	if !strings.Contains(output, `"recurring": true`) {
		t.Errorf("JSON should contain recurring:true, got: %s", output)
	}
}

func Test_runEventShow_ExpandedOccurrence(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:          "recurring-uid",
			Summary:      "Yearly Review",
			Start:        time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC),
			End:          time.Date(2025, 2, 1, 11, 0, 0, 0, time.UTC),
			Recurring:    true,
			RecurrenceID: "20250201T100000Z",
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "recurring-uid", eventShowOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	// An expanded occurrence without RRULE should still show it's recurring
	if !strings.Contains(output, "Recurrence:") {
		t.Errorf("output should contain Recurrence line for expanded occurrence, got: %q", output)
	}
}

func Test_runEventShow_NonRecurring(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:     "single-uid",
			Summary: "One-off Meeting",
			Start:   time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC),
			End:     time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC),
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "single-uid", eventShowOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if strings.Contains(output, "Recurrence:") {
		t.Errorf("non-recurring event should NOT show Recurrence line, got: %q", output)
	}
}

func Test_runEventShow_RecurrenceAlias(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "recurring-uid",
			Summary:   "Team Standup",
			Start:     time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC),
			End:       time.Date(2024, 1, 1, 9, 30, 0, 0, time.UTC),
			RecurRule: "FREQ=WEEKLY;BYDAY=MO,WE,FR",
			Recurring: true,
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "recurring-uid", eventShowOptions{
		format: FormatJSON,
		fields: []string{"uid", "recurrence"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, `"recurrence": "FREQ=WEEKLY;BYDAY=MO,WE,FR"`) {
		t.Errorf("JSON output should contain recurrence alias, got: %s", output)
	}
}

func Test_runEventShow_NonRecurringDoesNotCallGetNextOccurrence(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:     "single-uid",
			Summary: "One-off",
			Start:   time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC),
			End:     time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC),
			Path:    "/dav/calendars/user/personal/single-uid.ics",
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "single-uid", eventShowOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.nextOccCalPath != "" || mock.nextOccUID != "" {
		t.Errorf("GetNextOccurrence should NOT be called for non-recurring events")
	}
}

func Test_runEventShow_RecurringShowsNextLine(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "recurring-uid",
			Summary:   "File EU VAT return",
			Start:     time.Date(2025, 10, 15, 0, 0, 0, 0, time.UTC),
			End:       time.Date(2025, 10, 16, 0, 0, 0, 0, time.UTC),
			AllDay:    true,
			RecurRule: "FREQ=MONTHLY;INTERVAL=3",
			Recurring: true,
			Path:      "/dav/calendars/user/personal/recurring-uid.ics",
		},
		nextOccurrence: &caldav.Event{
			UID:    "recurring-uid",
			Start:  time.Date(2026, 4, 15, 0, 0, 0, 0, time.UTC),
			End:    time.Date(2026, 4, 16, 0, 0, 0, 0, time.UTC),
			AllDay: true,
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "recurring-uid", eventShowOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, "Next: 2026-04-15 (all day)") {
		t.Errorf("output should contain 'Next: 2026-04-15 (all day)', got: %q", output)
	}
}

func Test_runEventShow_RecurringShowsNextInJSON(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "recurring-uid",
			Summary:   "Quarterly Review",
			Start:     time.Date(2025, 1, 15, 14, 0, 0, 0, time.UTC),
			End:       time.Date(2025, 1, 15, 15, 0, 0, 0, time.UTC),
			RecurRule: "FREQ=MONTHLY;INTERVAL=3",
			Recurring: true,
			Path:      "/dav/calendars/user/work/recurring-uid.ics",
		},
		nextOccurrence: &caldav.Event{
			UID:   "recurring-uid",
			Start: time.Date(2026, 4, 15, 14, 0, 0, 0, time.UTC),
			End:   time.Date(2026, 4, 15, 15, 0, 0, 0, time.UTC),
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "recurring-uid", eventShowOptions{format: FormatJSON})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, `"nextStart"`) {
		t.Errorf("JSON output should contain nextStart, got: %s", output)
	}
	if !strings.Contains(output, `"nextEnd"`) {
		t.Errorf("JSON output should contain nextEnd, got: %s", output)
	}
	if !strings.Contains(output, "2026-04-15T14:00:00Z") {
		t.Errorf("JSON output should contain next start time, got: %s", output)
	}
}

func Test_runEventShow_RecurringNoFutureOccurrences(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "recurring-uid",
			Summary:   "Ended Series",
			Start:     time.Date(2020, 1, 1, 10, 0, 0, 0, time.UTC),
			End:       time.Date(2020, 1, 1, 11, 0, 0, 0, time.UTC),
			RecurRule: "FREQ=YEARLY;COUNT=3",
			Recurring: true,
			Path:      "/dav/calendars/user/personal/recurring-uid.ics",
		},
		nextOccurrence: nil, // no future occurrences
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "recurring-uid", eventShowOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if strings.Contains(output, "Next:") {
		t.Errorf("output should NOT contain 'Next:' when no future occurrences, got: %q", output)
	}
}

func Test_runEventShow_GetNextOccurrenceErrorIsNonFatal(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "recurring-uid",
			Summary:   "Recurring Event",
			Start:     time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
			End:       time.Date(2024, 1, 1, 11, 0, 0, 0, time.UTC),
			RecurRule: "FREQ=WEEKLY",
			Recurring: true,
			Path:      "/dav/calendars/user/personal/recurring-uid.ics",
		},
		nextOccurrenceErr: fmt.Errorf("server error"),
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "recurring-uid", eventShowOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("GetNextOccurrence error should be non-fatal, got: %v", err)
	}
	output := out.String()
	if strings.Contains(output, "Next:") {
		t.Errorf("output should NOT contain 'Next:' on error, got: %q", output)
	}
}

func Test_runEventShow_CalPathDerivedFromEventPath(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "recurring-uid",
			Summary:   "Recurring",
			Start:     time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
			End:       time.Date(2024, 1, 1, 11, 0, 0, 0, time.UTC),
			RecurRule: "FREQ=DAILY",
			Recurring: true,
			Path:      "/dav/calendars/user/personal/recurring-uid.ics",
		},
		nextOccurrence: nil,
	}
	var out bytes.Buffer
	_ = runEventShow(mock, &out, io.Discard, "recurring-uid", eventShowOptions{format: FormatPlain})
	if mock.nextOccCalPath != "/dav/calendars/user/personal/" {
		t.Errorf("calPath = %q, want %q", mock.nextOccCalPath, "/dav/calendars/user/personal/")
	}
	if mock.nextOccUID != "recurring-uid" {
		t.Errorf("uid = %q, want %q", mock.nextOccUID, "recurring-uid")
	}
}

func Test_runEventShow_NextStartNextEndInFields(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "recurring-uid",
			Summary:   "Recurring",
			Start:     time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
			End:       time.Date(2024, 1, 1, 11, 0, 0, 0, time.UTC),
			RecurRule: "FREQ=DAILY",
			Recurring: true,
			Path:      "/dav/calendars/user/personal/recurring-uid.ics",
		},
		nextOccurrence: &caldav.Event{
			UID:   "recurring-uid",
			Start: time.Date(2026, 3, 24, 10, 0, 0, 0, time.UTC),
			End:   time.Date(2026, 3, 24, 11, 0, 0, 0, time.UTC),
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "recurring-uid", eventShowOptions{
		format: FormatJSON,
		fields: []string{"uid", "nextStart", "nextEnd"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, `"nextStart"`) {
		t.Errorf("output should contain nextStart field, got: %s", output)
	}
	if !strings.Contains(output, `"nextEnd"`) {
		t.Errorf("output should contain nextEnd field, got: %s", output)
	}
}

func Test_runEventShow_TimedNextOccurrenceFormatting(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "recurring-uid",
			Summary:   "Weekly Standup",
			Start:     time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC),
			End:       time.Date(2024, 1, 1, 9, 30, 0, 0, time.UTC),
			RecurRule: "FREQ=WEEKLY;BYDAY=MO",
			Recurring: true,
			Path:      "/dav/calendars/user/work/recurring-uid.ics",
		},
		nextOccurrence: &caldav.Event{
			UID:   "recurring-uid",
			Start: time.Date(2026, 3, 23, 9, 0, 0, 0, time.UTC),
			End:   time.Date(2026, 3, 23, 9, 30, 0, 0, time.UTC),
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "recurring-uid", eventShowOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, "Next: 2026-03-23T09:00:00Z") {
		t.Errorf("timed next occurrence should use RFC3339 format, got: %q", output)
	}
}

func Test_runEventShow_JSONLIncludesNextOccurrence(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:       "recurring-uid",
			Summary:   "Monthly",
			Start:     time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
			End:       time.Date(2024, 1, 1, 11, 0, 0, 0, time.UTC),
			RecurRule: "FREQ=MONTHLY",
			Recurring: true,
			Path:      "/dav/calendars/user/personal/recurring-uid.ics",
		},
		nextOccurrence: &caldav.Event{
			UID:    "recurring-uid",
			Start:  time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC),
			End:    time.Date(2026, 4, 1, 11, 0, 0, 0, time.UTC),
			AllDay: false,
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "recurring-uid", eventShowOptions{format: FormatJSONL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, `"nextStart"`) {
		t.Errorf("JSONL should contain nextStart, got: %s", output)
	}
	if !strings.Contains(output, `"nextEnd"`) {
		t.Errorf("JSONL should contain nextEnd, got: %s", output)
	}
}

func Test_runEventShow_AllDay(t *testing.T) {
	mock := &mockCalDAVClient{
		event: &caldav.Event{
			UID:     "uid-123",
			Summary: "Holiday",
			Start:   time.Date(2024, 12, 25, 0, 0, 0, 0, time.UTC),
			End:     time.Date(2024, 12, 26, 0, 0, 0, 0, time.UTC),
			AllDay:  true,
		},
	}
	var out bytes.Buffer
	err := runEventShow(mock, &out, io.Discard, "uid-123", eventShowOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "all day") {
		t.Errorf("output should mention 'all day'")
	}
	if !strings.Contains(out.String(), "2024-12-25") {
		t.Errorf("output should show date format for all-day events")
	}
}
