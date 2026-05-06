package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/shareup/fastmail/internal/caldav"
)

type eventInput struct {
	Summary     string
	Description string
	Location    string
	Status      string
	Start       string
	End         string
	AllDay      bool
	Attendees   []string
}

func decodeEventJSON(input string) (eventInput, error) {
	var payload eventInput

	dec := json.NewDecoder(strings.NewReader(input))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&payload); err != nil {
		return eventInput{}, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return eventInput{}, fmt.Errorf("unexpected trailing JSON data")
	}

	return payload, nil
}

func normalizeEventInput(input eventInput, requireRequired bool) (caldav.EventData, error) {
	if requireRequired {
		if input.Summary == "" {
			return caldav.EventData{}, fmt.Errorf("--summary is required")
		}
		if input.Start == "" {
			return caldav.EventData{}, fmt.Errorf("--start is required")
		}
		if input.End == "" {
			return caldav.EventData{}, fmt.Errorf("--end is required")
		}
	}

	data := caldav.EventData{
		Summary:     input.Summary,
		Description: input.Description,
		Location:    input.Location,
		Status:      input.Status,
		AllDay:      input.AllDay,
		Attendees:   input.Attendees,
	}

	if input.Start != "" {
		start, err := parseDateTime(input.Start)
		if err != nil {
			return caldav.EventData{}, fmt.Errorf("invalid --start: %w", err)
		}
		data.Start = start
	}

	if input.End != "" {
		end, err := parseDateTime(input.End)
		if err != nil {
			return caldav.EventData{}, fmt.Errorf("invalid --end: %w", err)
		}
		data.End = end
	}

	return data, nil
}

func describeCalendarTarget(calendar string) string {
	if strings.TrimSpace(calendar) == "" {
		return "default calendar"
	}
	return calendar
}
