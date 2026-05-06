package cmd

import (
	"fmt"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/caldav"
)

func TestResolveCalendarPath_ExactPath(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	path, err := resolveCalendarPath(mock, "/cal/work/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "/cal/work/" {
		t.Errorf("path = %q, want %q", path, "/cal/work/")
	}
}

func TestResolveCalendarPath_ExactName(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	path, err := resolveCalendarPath(mock, "Work")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "/cal/work/" {
		t.Errorf("path = %q, want %q", path, "/cal/work/")
	}
}

func TestResolveCalendarPath_CaseInsensitive(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
		},
	}
	path, err := resolveCalendarPath(mock, "personal")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "/cal/personal/" {
		t.Errorf("path = %q, want %q", path, "/cal/personal/")
	}
}

func TestResolveCalendarPath_NameWithSpacesAndHyphens(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/shareup/", Name: "Shareup"},
			{Path: "/cal/shareup-anthony/", Name: "Shareup - Anthony"},
		},
	}
	path, err := resolveCalendarPath(mock, "Shareup - Anthony")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "/cal/shareup-anthony/" {
		t.Errorf("path = %q, want %q", path, "/cal/shareup-anthony/")
	}
}

func TestResolveCalendarPath_ServerWhitespace(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "  Work  "},
		},
	}
	path, err := resolveCalendarPath(mock, "Work")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "/cal/work/" {
		t.Errorf("path = %q, want %q", path, "/cal/work/")
	}
}

func TestResolveCalendarPath_InputWhitespace(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	path, err := resolveCalendarPath(mock, "  Work  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "/cal/work/" {
		t.Errorf("path = %q, want %q", path, "/cal/work/")
	}
}

func TestResolveCalendarPath_NotFound(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/personal/", Name: "Personal"},
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	_, err := resolveCalendarPath(mock, "Missing")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), `"Missing"`) {
		t.Errorf("error should contain the searched name, got: %v", err)
	}
	if !strings.Contains(err.Error(), "Personal") || !strings.Contains(err.Error(), "Work") {
		t.Errorf("error should list available calendars, got: %v", err)
	}
}

func TestResolveCalendarPath_GetCalendarsError(t *testing.T) {
	mock := &mockCalDAVClient{
		calendarsErr: fmt.Errorf("connection refused"),
	}
	_, err := resolveCalendarPath(mock, "Work")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "connection refused") {
		t.Errorf("error should propagate, got: %v", err)
	}
}

func TestDefaultCalendarPath_PrefersPersonal(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
			{Path: "/cal/personal/", Name: "Personal"},
		},
	}
	path, err := defaultCalendarPath(mock)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "/cal/personal/" {
		t.Errorf("path = %q, want %q", path, "/cal/personal/")
	}
}

func TestDefaultCalendarPath_FallsBackToFirst(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
			{Path: "/cal/other/", Name: "Other"},
		},
	}
	path, err := defaultCalendarPath(mock)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "/cal/work/" {
		t.Errorf("path = %q, want %q", path, "/cal/work/")
	}
}

func TestDefaultCalendarPath_Empty(t *testing.T) {
	mock := &mockCalDAVClient{}
	_, err := defaultCalendarPath(mock)
	if err == nil {
		t.Fatal("expected error for empty calendars")
	}
}
