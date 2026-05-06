package caldav

import (
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-ical"
	rawcaldav "github.com/emersion/go-webdav/caldav"
)

func TestBuildICalEvent_Basic(t *testing.T) {
	start := time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC)
	end := time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC)

	cal, err := BuildICalEvent(EventData{
		Summary: "Team Meeting",
		Start:   start,
		End:     end,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	events := cal.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}

	ev := events[0]
	summary, _ := ev.Props.Text(ical.PropSummary)
	if summary != "Team Meeting" {
		t.Errorf("summary = %q, want %q", summary, "Team Meeting")
	}

	uid, _ := ev.Props.Text(ical.PropUID)
	if uid == "" {
		t.Error("UID should not be empty")
	}

	dtStart, _ := ev.DateTimeStart(time.UTC)
	if !dtStart.Equal(start) {
		t.Errorf("start = %v, want %v", dtStart, start)
	}

	dtEnd, _ := ev.DateTimeEnd(time.UTC)
	if !dtEnd.Equal(end) {
		t.Errorf("end = %v, want %v", dtEnd, end)
	}
}

func TestBuildICalEvent_AllDay(t *testing.T) {
	start := time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 3, 16, 0, 0, 0, 0, time.UTC)

	cal, err := BuildICalEvent(EventData{
		Summary: "All Day Event",
		Start:   start,
		End:     end,
		AllDay:  true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	events := cal.Events()
	ev := events[0]
	startProp := ev.Props.Get(ical.PropDateTimeStart)
	if startProp == nil {
		t.Fatal("DTSTART property not found")
	}
	if startProp.ValueType() != ical.ValueDate {
		t.Errorf("DTSTART value type = %q, want %q", startProp.ValueType(), ical.ValueDate)
	}
}

func TestBuildICalEvent_WithDetails(t *testing.T) {
	cal, err := BuildICalEvent(EventData{
		Summary:     "Project Review",
		Description: "Q1 review session",
		Location:    "Room 42",
		Status:      "confirmed",
		Start:       time.Date(2024, 3, 15, 14, 0, 0, 0, time.UTC),
		End:         time.Date(2024, 3, 15, 15, 0, 0, 0, time.UTC),
		Attendees:   []string{"alice@example.com", "bob@example.com"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ev := cal.Events()[0]

	desc, _ := ev.Props.Text(ical.PropDescription)
	if desc != "Q1 review session" {
		t.Errorf("description = %q, want %q", desc, "Q1 review session")
	}

	loc, _ := ev.Props.Text(ical.PropLocation)
	if loc != "Room 42" {
		t.Errorf("location = %q, want %q", loc, "Room 42")
	}

	status, _ := ev.Props.Text(ical.PropStatus)
	if status != "CONFIRMED" {
		t.Errorf("status = %q, want %q", status, "CONFIRMED")
	}

	attendees := ev.Props.Values(ical.PropAttendee)
	if len(attendees) != 2 {
		t.Fatalf("expected 2 attendees, got %d", len(attendees))
	}
}

func TestBuildICalEvent_MissingSummary(t *testing.T) {
	_, err := BuildICalEvent(EventData{
		Start: time.Now(),
		End:   time.Now().Add(time.Hour),
	})
	if err == nil {
		t.Fatal("expected error for missing summary")
	}
}

func TestBuildICalEvent_MissingStart(t *testing.T) {
	_, err := BuildICalEvent(EventData{
		Summary: "Test",
		End:     time.Now().Add(time.Hour),
	})
	if err == nil {
		t.Fatal("expected error for missing start")
	}
}

func TestBuildICalEvent_MissingEnd(t *testing.T) {
	_, err := BuildICalEvent(EventData{
		Summary: "Test",
		Start:   time.Now(),
	})
	if err == nil {
		t.Fatal("expected error for missing end")
	}
}

func TestParseEvent_Basic(t *testing.T) {
	start := time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC)
	end := time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC)

	cal := ical.NewCalendar()
	event := ical.NewEvent()
	event.Props.SetText(ical.PropUID, "test-uid-123")
	event.Props.SetText(ical.PropSummary, "Test Event")
	event.Props.SetDateTime(ical.PropDateTimeStart, start)
	event.Props.SetDateTime(ical.PropDateTimeEnd, end)
	event.Props.SetDateTime(ical.PropDateTimeStamp, time.Now().UTC())
	cal.Children = append(cal.Children, event.Component)

	obj := rawcaldav.CalendarObject{
		Path: "/cal/test-uid-123.ics",
		ETag: "etag-abc",
		Data: cal,
	}

	ev, err := ParseEvent(obj)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ev.UID != "test-uid-123" {
		t.Errorf("UID = %q, want %q", ev.UID, "test-uid-123")
	}
	if ev.Summary != "Test Event" {
		t.Errorf("Summary = %q, want %q", ev.Summary, "Test Event")
	}
	if !ev.Start.Equal(start) {
		t.Errorf("Start = %v, want %v", ev.Start, start)
	}
	if !ev.End.Equal(end) {
		t.Errorf("End = %v, want %v", ev.End, end)
	}
	if ev.Path != "/cal/test-uid-123.ics" {
		t.Errorf("Path = %q, want %q", ev.Path, "/cal/test-uid-123.ics")
	}
	if ev.ETag != "etag-abc" {
		t.Errorf("ETag = %q, want %q", ev.ETag, "etag-abc")
	}
}

func TestParseEvent_WithDetails(t *testing.T) {
	cal := ical.NewCalendar()
	event := ical.NewEvent()
	event.Props.SetText(ical.PropUID, "uid-1")
	event.Props.SetText(ical.PropSummary, "Detailed Event")
	event.Props.SetText(ical.PropDescription, "A description")
	event.Props.SetText(ical.PropLocation, "Conference Room")
	event.Props.SetText(ical.PropStatus, "TENTATIVE")
	event.Props.SetDateTime(ical.PropDateTimeStart, time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC))
	event.Props.SetDateTime(ical.PropDateTimeEnd, time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC))
	event.Props.SetDateTime(ical.PropDateTimeStamp, time.Now().UTC())

	orgProp := ical.NewProp(ical.PropOrganizer)
	orgProp.Value = "mailto:organizer@example.com"
	event.Props.Add(orgProp)

	att1 := ical.NewProp(ical.PropAttendee)
	att1.Value = "mailto:alice@example.com"
	event.Props.Add(att1)

	att2 := ical.NewProp(ical.PropAttendee)
	att2.Value = "mailto:bob@example.com"
	event.Props.Add(att2)

	cal.Children = append(cal.Children, event.Component)

	obj := rawcaldav.CalendarObject{Data: cal}
	ev, err := ParseEvent(obj)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ev.Description != "A description" {
		t.Errorf("Description = %q, want %q", ev.Description, "A description")
	}
	if ev.Location != "Conference Room" {
		t.Errorf("Location = %q, want %q", ev.Location, "Conference Room")
	}
	if ev.Status != "TENTATIVE" {
		t.Errorf("Status = %q, want %q", ev.Status, "TENTATIVE")
	}
	if ev.Organizer != "organizer@example.com" {
		t.Errorf("Organizer = %q, want %q", ev.Organizer, "organizer@example.com")
	}
	if len(ev.Attendees) != 2 {
		t.Fatalf("expected 2 attendees, got %d", len(ev.Attendees))
	}
	if ev.Attendees[0] != "alice@example.com" {
		t.Errorf("Attendee[0] = %q, want %q", ev.Attendees[0], "alice@example.com")
	}
}

func TestParseEvent_NoData(t *testing.T) {
	_, err := ParseEvent(rawcaldav.CalendarObject{})
	if err == nil {
		t.Fatal("expected error for nil data")
	}
}

func TestParseEvent_NoVEVENT(t *testing.T) {
	cal := ical.NewCalendar()
	_, err := ParseEvent(rawcaldav.CalendarObject{Data: cal})
	if err == nil {
		t.Fatal("expected error for no VEVENT")
	}
}

func TestParseCalendar(t *testing.T) {
	raw := rawcaldav.Calendar{
		Path:        "/dav/calendars/user/test/personal/",
		Name:        "Personal",
		Description: "My personal calendar",
	}

	cal := ParseCalendar(raw)
	if cal.Path != raw.Path {
		t.Errorf("Path = %q, want %q", cal.Path, raw.Path)
	}
	if cal.Name != "Personal" {
		t.Errorf("Name = %q, want %q", cal.Name, "Personal")
	}
	if cal.Description != "My personal calendar" {
		t.Errorf("Description = %q, want %q", cal.Description, "My personal calendar")
	}
}

func TestMergeEventData_PartialUpdate(t *testing.T) {
	// Build an initial event
	original, err := BuildICalEvent(EventData{
		Summary:     "Original",
		Description: "Original description",
		Location:    "Room A",
		Start:       time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC),
		End:         time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("failed to build original: %v", err)
	}

	// Merge: only update summary
	merged, err := MergeEventData(original, EventData{
		Summary: "Updated Title",
	})
	if err != nil {
		t.Fatalf("merge failed: %v", err)
	}

	events := merged.Events()
	ev := events[0]

	summary, _ := ev.Props.Text(ical.PropSummary)
	if summary != "Updated Title" {
		t.Errorf("summary = %q, want %q", summary, "Updated Title")
	}

	// Description should remain unchanged
	desc, _ := ev.Props.Text(ical.PropDescription)
	if desc != "Original description" {
		t.Errorf("description = %q, want %q (should be unchanged)", desc, "Original description")
	}

	// Location should remain unchanged
	loc, _ := ev.Props.Text(ical.PropLocation)
	if loc != "Room A" {
		t.Errorf("location = %q, want %q (should be unchanged)", loc, "Room A")
	}
}

func TestMergeEventData_UpdateTimes(t *testing.T) {
	original, err := BuildICalEvent(EventData{
		Summary: "Event",
		Start:   time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC),
		End:     time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("failed to build original: %v", err)
	}

	newStart := time.Date(2024, 3, 16, 14, 0, 0, 0, time.UTC)
	newEnd := time.Date(2024, 3, 16, 15, 0, 0, 0, time.UTC)

	merged, err := MergeEventData(original, EventData{
		Start: newStart,
		End:   newEnd,
	})
	if err != nil {
		t.Fatalf("merge failed: %v", err)
	}

	ev := merged.Events()[0]
	dtStart, _ := ev.DateTimeStart(time.UTC)
	if !dtStart.Equal(newStart) {
		t.Errorf("start = %v, want %v", dtStart, newStart)
	}
	dtEnd, _ := ev.DateTimeEnd(time.UTC)
	if !dtEnd.Equal(newEnd) {
		t.Errorf("end = %v, want %v", dtEnd, newEnd)
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	start := time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC)
	end := time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC)

	cal, err := BuildICalEvent(EventData{
		Summary:     "Round Trip Test",
		Description: "Testing encode/decode",
		Location:    "Lab 1",
		Start:       start,
		End:         end,
	})
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	data, err := EncodeCalendar(cal)
	if err != nil {
		t.Fatalf("encode failed: %v", err)
	}

	decoded, err := DecodeCalendar(data)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	events := decoded.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}

	ev := events[0]
	summary, _ := ev.Props.Text(ical.PropSummary)
	if summary != "Round Trip Test" {
		t.Errorf("summary = %q, want %q", summary, "Round Trip Test")
	}

	desc, _ := ev.Props.Text(ical.PropDescription)
	if desc != "Testing encode/decode" {
		t.Errorf("description = %q, want %q", desc, "Testing encode/decode")
	}

	loc, _ := ev.Props.Text(ical.PropLocation)
	if loc != "Lab 1" {
		t.Errorf("location = %q, want %q", loc, "Lab 1")
	}
}

func TestParseEvent_WithRRULE(t *testing.T) {
	cal := ical.NewCalendar()
	event := ical.NewEvent()
	event.Props.SetText(ical.PropUID, "recurring-uid")
	event.Props.SetText(ical.PropSummary, "Yearly Review")
	rruleProp := ical.NewProp(ical.PropRecurrenceRule)
	rruleProp.Value = "FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=1"
	event.Props.Set(rruleProp)
	event.Props.SetDateTime(ical.PropDateTimeStart, time.Date(2020, 2, 1, 10, 0, 0, 0, time.UTC))
	event.Props.SetDateTime(ical.PropDateTimeEnd, time.Date(2020, 2, 1, 11, 0, 0, 0, time.UTC))
	event.Props.SetDateTime(ical.PropDateTimeStamp, time.Now().UTC())
	cal.Children = append(cal.Children, event.Component)

	obj := rawcaldav.CalendarObject{Data: cal, Path: "/cal/recurring.ics"}
	ev, err := ParseEvent(obj)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev.RecurRule != "FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=1" {
		t.Errorf("RecurRule = %q, want FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=1", ev.RecurRule)
	}
	if !ev.Recurring {
		t.Error("Recurring should be true when RRULE is present")
	}
	if ev.RecurrenceID != "" {
		t.Errorf("RecurrenceID should be empty for master event, got %q", ev.RecurrenceID)
	}
}

func TestParseEvent_RRULEWithRecurrenceValueType(t *testing.T) {
	// Simulate real CalDAV server: RRULE has ValueRecurrence type, not ValueText.
	// Props.Text() rejects non-TEXT value types, so Props.Get() must be used.
	cal := ical.NewCalendar()
	event := ical.NewEvent()
	event.Props.SetText(ical.PropUID, "real-recurring-uid")
	event.Props.SetText(ical.PropSummary, "Yearly Review")
	event.Props.SetDateTime(ical.PropDateTimeStart, time.Date(2020, 2, 1, 10, 0, 0, 0, time.UTC))
	event.Props.SetDateTime(ical.PropDateTimeEnd, time.Date(2020, 2, 1, 11, 0, 0, 0, time.UTC))
	event.Props.SetDateTime(ical.PropDateTimeStamp, time.Now().UTC())

	// Set RRULE with explicit RECURRENCE value type (as real servers do)
	rruleProp := ical.NewProp(ical.PropRecurrenceRule)
	rruleProp.Value = "FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=1"
	rruleProp.Params.Set(ical.ParamValue, string(ical.ValueRecurrence))
	event.Props.Set(rruleProp)

	cal.Children = append(cal.Children, event.Component)
	obj := rawcaldav.CalendarObject{Data: cal, Path: "/cal/yearly.ics"}

	ev, err := ParseEvent(obj)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev.RecurRule != "FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=1" {
		t.Errorf("RecurRule = %q, want FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=1", ev.RecurRule)
	}
	if !ev.Recurring {
		t.Error("Recurring should be true")
	}
}

func TestParseEvents_SingleNonRecurring(t *testing.T) {
	cal := ical.NewCalendar()
	event := ical.NewEvent()
	event.Props.SetText(ical.PropUID, "single-uid")
	event.Props.SetText(ical.PropSummary, "One-off Meeting")
	event.Props.SetDateTime(ical.PropDateTimeStart, time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC))
	event.Props.SetDateTime(ical.PropDateTimeEnd, time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC))
	event.Props.SetDateTime(ical.PropDateTimeStamp, time.Now().UTC())
	cal.Children = append(cal.Children, event.Component)

	obj := rawcaldav.CalendarObject{Data: cal, Path: "/cal/single.ics", ETag: "etag-1"}
	events, err := ParseEvents(obj)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	ev := events[0]
	if ev.UID != "single-uid" {
		t.Errorf("UID = %q, want %q", ev.UID, "single-uid")
	}
	if ev.Recurring {
		t.Error("Recurring should be false for non-recurring event")
	}
	if ev.Path != "/cal/single.ics" {
		t.Errorf("Path = %q, want %q", ev.Path, "/cal/single.ics")
	}
	if ev.ETag != "etag-1" {
		t.Errorf("ETag = %q, want %q", ev.ETag, "etag-1")
	}
}

func TestParseEvents_ExpandedOccurrences(t *testing.T) {
	// Simulate server-side expand: one CalendarObject with multiple VEVENTs
	cal := ical.NewCalendar()

	// Occurrence 1
	ev1 := ical.NewEvent()
	ev1.Props.SetText(ical.PropUID, "recurring-uid")
	ev1.Props.SetText(ical.PropSummary, "Yearly Review")
	ev1.Props.SetDateTime(ical.PropDateTimeStart, time.Date(2024, 2, 1, 10, 0, 0, 0, time.UTC))
	ev1.Props.SetDateTime(ical.PropDateTimeEnd, time.Date(2024, 2, 1, 11, 0, 0, 0, time.UTC))
	ev1.Props.SetDateTime(ical.PropDateTimeStamp, time.Now().UTC())
	recurrenceID1 := ical.NewProp(ical.PropRecurrenceID)
	recurrenceID1.Value = "20240201T100000Z"
	ev1.Props.Set(recurrenceID1)
	cal.Children = append(cal.Children, ev1.Component)

	// Occurrence 2
	ev2 := ical.NewEvent()
	ev2.Props.SetText(ical.PropUID, "recurring-uid")
	ev2.Props.SetText(ical.PropSummary, "Yearly Review")
	ev2.Props.SetDateTime(ical.PropDateTimeStart, time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC))
	ev2.Props.SetDateTime(ical.PropDateTimeEnd, time.Date(2025, 2, 1, 11, 0, 0, 0, time.UTC))
	ev2.Props.SetDateTime(ical.PropDateTimeStamp, time.Now().UTC())
	recurrenceID2 := ical.NewProp(ical.PropRecurrenceID)
	recurrenceID2.Value = "20250201T100000Z"
	ev2.Props.Set(recurrenceID2)
	cal.Children = append(cal.Children, ev2.Component)

	obj := rawcaldav.CalendarObject{Data: cal, Path: "/cal/recurring.ics", ETag: "etag-r"}
	events, err := ParseEvents(obj)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}

	// Both occurrences share UID, path, etag
	for i, ev := range events {
		if ev.UID != "recurring-uid" {
			t.Errorf("events[%d].UID = %q, want %q", i, ev.UID, "recurring-uid")
		}
		if ev.Path != "/cal/recurring.ics" {
			t.Errorf("events[%d].Path = %q, want %q", i, ev.Path, "/cal/recurring.ics")
		}
		if !ev.Recurring {
			t.Errorf("events[%d].Recurring should be true", i)
		}
		if ev.RecurrenceID == "" {
			t.Errorf("events[%d].RecurrenceID should not be empty", i)
		}
	}

	// Check correct start times
	if !events[0].Start.Equal(time.Date(2024, 2, 1, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("events[0].Start = %v, want 2024-02-01 10:00", events[0].Start)
	}
	if !events[1].Start.Equal(time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("events[1].Start = %v, want 2025-02-01 10:00", events[1].Start)
	}
}

func TestParseEvents_NoData(t *testing.T) {
	_, err := ParseEvents(rawcaldav.CalendarObject{})
	if err == nil {
		t.Fatal("expected error for nil data")
	}
}

func TestParseEvents_NoVEVENT(t *testing.T) {
	cal := ical.NewCalendar()
	_, err := ParseEvents(rawcaldav.CalendarObject{Data: cal})
	if err == nil {
		t.Fatal("expected error for no VEVENT")
	}
}

func TestFormatRecurRule_Yearly(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"FREQ=YEARLY", "Every year"},
		{"FREQ=YEARLY;INTERVAL=2", "Every 2 years"},
		{"FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=1", "Every year on February 1"},
		{"FREQ=YEARLY;INTERVAL=3;BYMONTH=12;BYMONTHDAY=25", "Every 3 years on December 25"},
	}
	for _, tt := range tests {
		got := FormatRecurRule(tt.input)
		if got != tt.want {
			t.Errorf("FormatRecurRule(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFormatRecurRule_Monthly(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"FREQ=MONTHLY", "Every month"},
		{"FREQ=MONTHLY;INTERVAL=2", "Every 2 months"},
		{"FREQ=MONTHLY;BYMONTHDAY=15", "Every month on day 15"},
		{"FREQ=MONTHLY;INTERVAL=3;BYMONTHDAY=1", "Every 3 months on day 1"},
	}
	for _, tt := range tests {
		got := FormatRecurRule(tt.input)
		if got != tt.want {
			t.Errorf("FormatRecurRule(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFormatRecurRule_Weekly(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"FREQ=WEEKLY", "Every week"},
		{"FREQ=WEEKLY;INTERVAL=2", "Every 2 weeks"},
		{"FREQ=WEEKLY;BYDAY=MO,WE,FR", "Every week on Monday, Wednesday, Friday"},
		{"FREQ=WEEKLY;INTERVAL=2;BYDAY=TU,TH", "Every 2 weeks on Tuesday, Thursday"},
	}
	for _, tt := range tests {
		got := FormatRecurRule(tt.input)
		if got != tt.want {
			t.Errorf("FormatRecurRule(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFormatRecurRule_Daily(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"FREQ=DAILY", "Every day"},
		{"FREQ=DAILY;INTERVAL=2", "Every 2 days"},
		{"FREQ=DAILY;INTERVAL=3", "Every 3 days"},
	}
	for _, tt := range tests {
		got := FormatRecurRule(tt.input)
		if got != tt.want {
			t.Errorf("FormatRecurRule(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFormatRecurRule_Empty(t *testing.T) {
	got := FormatRecurRule("")
	if got != "" {
		t.Errorf("FormatRecurRule(\"\") = %q, want empty string", got)
	}
}

func TestFormatRecurRule_Fallback(t *testing.T) {
	// Unrecognized frequency should fall back to raw string
	got := FormatRecurRule("FREQ=SECONDLY;INTERVAL=30")
	if got != "FREQ=SECONDLY;INTERVAL=30" {
		t.Errorf("FormatRecurRule should fall back to raw string, got %q", got)
	}
}

func TestBuildICalEvent_EncodesValidICS(t *testing.T) {
	cal, err := BuildICalEvent(EventData{
		Summary: "Encode Test",
		Start:   time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC),
		End:     time.Date(2024, 3, 15, 11, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	data, err := EncodeCalendar(cal)
	if err != nil {
		t.Fatalf("encode failed: %v", err)
	}

	ics := string(data)
	if !strings.Contains(ics, "BEGIN:VCALENDAR") {
		t.Error("output should contain BEGIN:VCALENDAR")
	}
	if !strings.Contains(ics, "BEGIN:VEVENT") {
		t.Error("output should contain BEGIN:VEVENT")
	}
	if !strings.Contains(ics, "SUMMARY:Encode Test") {
		t.Error("output should contain SUMMARY")
	}
}
