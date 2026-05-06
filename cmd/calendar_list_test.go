package cmd

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/caldav"
)

func Test_runCalendarList_Empty(t *testing.T) {
	mock := &mockCalDAVClient{}
	var out, stderr bytes.Buffer
	err := runCalendarList(mock, &out, &stderr, calendarListOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.String() != "" {
		t.Errorf("stdout should be empty, got %q", out.String())
	}
	if !strings.Contains(stderr.String(), "No calendars found") {
		t.Errorf("stderr should contain 'No calendars found', got %q", stderr.String())
	}
}

func Test_runCalendarList_Single(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal", Description: "My calendar"},
		},
	}
	var out bytes.Buffer
	err := runCalendarList(mock, &out, io.Discard, calendarListOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "Personal") {
		t.Errorf("output should contain 'Personal', got %q", out.String())
	}
}

func Test_runCalendarList_Multiple(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	var out bytes.Buffer
	err := runCalendarList(mock, &out, io.Discard, calendarListOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "Personal") {
		t.Errorf("output should contain 'Personal'")
	}
	if !strings.Contains(out.String(), "Work") {
		t.Errorf("output should contain 'Work'")
	}
}

func Test_runCalendarList_Quiet(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	var out bytes.Buffer
	err := runCalendarList(mock, &out, io.Discard, calendarListOptions{quiet: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), out.String())
	}
	if lines[0] != "/cal/personal/" {
		t.Errorf("line 0 = %q, want %q", lines[0], "/cal/personal/")
	}
	if lines[1] != "/cal/work/" {
		t.Errorf("line 1 = %q, want %q", lines[1], "/cal/work/")
	}
}

func Test_runCalendarList_JSON(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal", Description: "My cal"},
		},
	}
	var out bytes.Buffer
	err := runCalendarList(mock, &out, io.Discard, calendarListOptions{format: FormatJSON})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), `"name"`) {
		t.Errorf("JSON output should contain 'name' key")
	}
	if !strings.Contains(out.String(), `"Personal"`) {
		t.Errorf("JSON output should contain 'Personal'")
	}
}

func Test_runCalendarList_JSONL(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	var out bytes.Buffer
	err := runCalendarList(mock, &out, io.Discard, calendarListOptions{format: FormatJSONL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSONL lines, got %d", len(lines))
	}
}

func Test_runCalendarList_Table(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal", Description: "My cal"},
		},
	}
	var out bytes.Buffer
	err := runCalendarList(mock, &out, io.Discard, calendarListOptions{format: FormatTable})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "NAME") {
		t.Errorf("table output should contain header 'NAME'")
	}
	if !strings.Contains(out.String(), "Personal") {
		t.Errorf("table output should contain 'Personal'")
	}
}

func Test_runCalendarList_Fields(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal", Description: "My cal"},
		},
	}
	var out bytes.Buffer
	err := runCalendarList(mock, &out, io.Discard, calendarListOptions{
		format: FormatJSON,
		fields: []string{"name", "path"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), `"path"`) {
		t.Errorf("output should contain 'path' field")
	}
	if strings.Contains(out.String(), `"description"`) {
		t.Errorf("output should NOT contain 'description' field when not requested")
	}
}

func Test_runCalendarList_Error(t *testing.T) {
	mock := &mockCalDAVClient{
		calendarsErr: fmt.Errorf("network error"),
	}
	err := runCalendarList(mock, io.Discard, io.Discard, calendarListOptions{format: FormatPlain})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "network error") {
		t.Errorf("error should mention network error, got: %v", err)
	}
}
