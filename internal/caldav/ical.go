package caldav

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/emersion/go-ical"
	rawcaldav "github.com/emersion/go-webdav/caldav"
	"github.com/google/uuid"
)

// BuildICalEvent creates a VCALENDAR with a single VEVENT from EventData.
func BuildICalEvent(data EventData) (*ical.Calendar, error) {
	if data.Summary == "" {
		return nil, fmt.Errorf("summary is required")
	}
	if data.Start.IsZero() {
		return nil, fmt.Errorf("start time is required")
	}
	if data.End.IsZero() {
		return nil, fmt.Errorf("end time is required")
	}

	cal := ical.NewCalendar()
	cal.Props.SetText(ical.PropProductID, "-//Fastmail CLI//EN")
	cal.Props.SetText(ical.PropVersion, "2.0")

	event := ical.NewEvent()
	uid := uuid.New().String()
	event.Props.SetText(ical.PropUID, uid)
	event.Props.SetDateTime(ical.PropDateTimeStamp, time.Now().UTC())
	event.Props.SetText(ical.PropSummary, data.Summary)

	if data.AllDay {
		event.Props.SetDate(ical.PropDateTimeStart, data.Start)
		event.Props.SetDate(ical.PropDateTimeEnd, data.End)
	} else {
		event.Props.SetDateTime(ical.PropDateTimeStart, data.Start)
		event.Props.SetDateTime(ical.PropDateTimeEnd, data.End)
	}

	if data.Description != "" {
		event.Props.SetText(ical.PropDescription, data.Description)
	}
	if data.Location != "" {
		event.Props.SetText(ical.PropLocation, data.Location)
	}
	if data.Status != "" {
		event.Props.SetText(ical.PropStatus, strings.ToUpper(data.Status))
	}
	for _, attendee := range data.Attendees {
		prop := ical.NewProp(ical.PropAttendee)
		prop.Value = "mailto:" + attendee
		event.Props.Add(prop)
	}

	cal.Children = append(cal.Children, event.Component)
	return cal, nil
}

// ParseEvent extracts an Event from a CalendarObject.
// It uses the first VEVENT found; for expanded results with multiple
// occurrences, use ParseEvents instead.
func ParseEvent(obj rawcaldav.CalendarObject) (Event, error) {
	if obj.Data == nil {
		return Event{}, fmt.Errorf("calendar object has no data")
	}

	events := obj.Data.Events()
	if len(events) == 0 {
		return Event{}, fmt.Errorf("no VEVENT in calendar object")
	}

	return parseVEvent(events[0], obj.Path, obj.ETag), nil
}

// ParseEvents extracts all Events from a CalendarObject.
// When the server expands recurring events, a single CalendarObject may
// contain multiple VEVENTs (one per occurrence). Non-recurring events
// produce a single-element slice.
func ParseEvents(obj rawcaldav.CalendarObject) ([]Event, error) {
	if obj.Data == nil {
		return nil, fmt.Errorf("calendar object has no data")
	}

	vevents := obj.Data.Events()
	if len(vevents) == 0 {
		return nil, fmt.Errorf("no VEVENT in calendar object")
	}

	result := make([]Event, 0, len(vevents))
	for _, vevent := range vevents {
		result = append(result, parseVEvent(vevent, obj.Path, obj.ETag))
	}
	return result, nil
}

// parseVEvent converts a single ical.Event into our Event type.
func parseVEvent(vevent ical.Event, path, etag string) Event {
	ev := Event{
		Path: path,
		ETag: etag,
	}

	if uid, err := vevent.Props.Text(ical.PropUID); err == nil {
		ev.UID = uid
	}
	if summary, err := vevent.Props.Text(ical.PropSummary); err == nil {
		ev.Summary = summary
	}
	if desc, err := vevent.Props.Text(ical.PropDescription); err == nil {
		ev.Description = desc
	}
	if loc, err := vevent.Props.Text(ical.PropLocation); err == nil {
		ev.Location = loc
	}
	if status, err := vevent.Props.Text(ical.PropStatus); err == nil {
		ev.Status = status
	}
	if rruleProp := vevent.Props.Get(ical.PropRecurrenceRule); rruleProp != nil && rruleProp.Value != "" {
		ev.RecurRule = rruleProp.Value
		ev.Recurring = true
	}

	// RECURRENCE-ID marks an expanded occurrence
	if recIDProp := vevent.Props.Get(ical.PropRecurrenceID); recIDProp != nil {
		ev.RecurrenceID = recIDProp.Value
		ev.Recurring = true
	}

	// Parse start/end
	startProp := vevent.Props.Get(ical.PropDateTimeStart)
	if startProp != nil {
		ev.AllDay = isDateOnly(startProp)
		if t, err := startProp.DateTime(time.UTC); err == nil {
			ev.Start = t
		}
	}
	endProp := vevent.Props.Get(ical.PropDateTimeEnd)
	if endProp != nil {
		if t, err := endProp.DateTime(time.UTC); err == nil {
			ev.End = t
		}
	}

	// Organizer
	if orgProp := vevent.Props.Get(ical.PropOrganizer); orgProp != nil {
		ev.Organizer = strings.TrimPrefix(orgProp.Value, "mailto:")
	}

	// Attendees
	for _, prop := range vevent.Props.Values(ical.PropAttendee) {
		ev.Attendees = append(ev.Attendees, strings.TrimPrefix(prop.Value, "mailto:"))
	}

	return ev
}

// FormatRecurRule converts an RRULE string to a human-readable description.
// Returns the raw string for unrecognized patterns, or empty for empty input.
func FormatRecurRule(rruleStr string) string {
	if rruleStr == "" {
		return ""
	}

	parts := parseRRuleParts(rruleStr)
	freq := parts["FREQ"]

	interval := 1
	if v, ok := parts["INTERVAL"]; ok {
		if n, err := fmt.Sscanf(v, "%d", &interval); n != 1 || err != nil {
			return rruleStr
		}
	}

	switch freq {
	case "DAILY":
		return formatInterval(interval, "day", "days", "Every day")
	case "WEEKLY":
		base := formatInterval(interval, "week", "weeks", "Every week")
		if days, ok := parts["BYDAY"]; ok {
			return base + " on " + expandDayNames(days)
		}
		return base
	case "MONTHLY":
		base := formatInterval(interval, "month", "months", "Every month")
		if day, ok := parts["BYMONTHDAY"]; ok {
			return base + " on day " + day
		}
		return base
	case "YEARLY":
		base := formatInterval(interval, "year", "years", "Every year")
		month, hasMonth := parts["BYMONTH"]
		day, hasDay := parts["BYMONTHDAY"]
		if hasMonth && hasDay {
			return base + " on " + monthName(month) + " " + day
		}
		return base
	default:
		return rruleStr
	}
}

// parseRRuleParts splits "FREQ=YEARLY;INTERVAL=2" into a map.
func parseRRuleParts(rrule string) map[string]string {
	result := make(map[string]string)
	for _, part := range strings.Split(rrule, ";") {
		if idx := strings.IndexByte(part, '='); idx >= 0 {
			result[part[:idx]] = part[idx+1:]
		}
	}
	return result
}

// formatInterval returns "Every <unit>" for interval=1, "Every N <units>" otherwise.
func formatInterval(interval int, singular, plural, base string) string {
	if interval == 1 {
		return base
	}
	return fmt.Sprintf("Every %d %s", interval, plural)
}

// expandDayNames converts "MO,WE,FR" to "Monday, Wednesday, Friday".
func expandDayNames(days string) string {
	dayMap := map[string]string{
		"MO": "Monday", "TU": "Tuesday", "WE": "Wednesday",
		"TH": "Thursday", "FR": "Friday", "SA": "Saturday", "SU": "Sunday",
	}
	var names []string
	for _, d := range strings.Split(days, ",") {
		if name, ok := dayMap[strings.TrimSpace(d)]; ok {
			names = append(names, name)
		} else {
			names = append(names, d)
		}
	}
	return strings.Join(names, ", ")
}

// monthName converts "2" to "February", etc.
func monthName(m string) string {
	var n int
	if _, err := fmt.Sscanf(m, "%d", &n); err != nil || n < 1 || n > 12 {
		return m
	}
	return time.Month(n).String()
}

// ParseCalendar converts a raw caldav.Calendar to our Calendar type.
func ParseCalendar(cal rawcaldav.Calendar) Calendar {
	return Calendar{
		Path:                cal.Path,
		Name:                cal.Name,
		Description:         cal.Description,
		SupportedComponents: cal.SupportedComponentSet,
	}
}

// MergeEventData applies partial updates from EventData to an existing calendar.
// Only non-zero fields in data are applied.
func MergeEventData(existing *ical.Calendar, data EventData) (*ical.Calendar, error) {
	events := existing.Events()
	if len(events) == 0 {
		return nil, fmt.Errorf("no VEVENT in existing calendar")
	}

	vevent := events[0]

	if data.Summary != "" {
		vevent.Props.SetText(ical.PropSummary, data.Summary)
	}
	if data.Description != "" {
		vevent.Props.SetText(ical.PropDescription, data.Description)
	}
	if data.Location != "" {
		vevent.Props.SetText(ical.PropLocation, data.Location)
	}
	if data.Status != "" {
		vevent.Props.SetText(ical.PropStatus, strings.ToUpper(data.Status))
	}
	if !data.Start.IsZero() {
		if data.AllDay {
			vevent.Props.SetDate(ical.PropDateTimeStart, data.Start)
		} else {
			vevent.Props.SetDateTime(ical.PropDateTimeStart, data.Start)
		}
	}
	if !data.End.IsZero() {
		if data.AllDay {
			vevent.Props.SetDate(ical.PropDateTimeEnd, data.End)
		} else {
			vevent.Props.SetDateTime(ical.PropDateTimeEnd, data.End)
		}
	}

	return existing, nil
}

// EncodeCalendar encodes an ical.Calendar to bytes.
func EncodeCalendar(cal *ical.Calendar) ([]byte, error) {
	var buf bytes.Buffer
	enc := ical.NewEncoder(&buf)
	if err := enc.Encode(cal); err != nil {
		return nil, fmt.Errorf("failed to encode calendar: %w", err)
	}
	return buf.Bytes(), nil
}

// DecodeCalendar decodes an ical.Calendar from bytes.
func DecodeCalendar(data []byte) (*ical.Calendar, error) {
	dec := ical.NewDecoder(bytes.NewReader(data))
	cal, err := dec.Decode()
	if err != nil {
		return nil, fmt.Errorf("failed to decode calendar: %w", err)
	}
	return cal, nil
}

// isDateOnly checks if a property is a DATE (not DATE-TIME).
func isDateOnly(prop *ical.Prop) bool {
	return prop.ValueType() == ical.ValueDate
}
