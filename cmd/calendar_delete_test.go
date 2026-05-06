package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/caldav"
)

func Test_runCalendarDelete_Force(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	var stderr bytes.Buffer
	err := runCalendarDelete(mock, strings.NewReader(""), io.Discard, &stderr, "Work", true, false, neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.deletedCalPath != "/cal/work/" {
		t.Errorf("deleted path = %q, want %q", mock.deletedCalPath, "/cal/work/")
	}
	if !strings.Contains(stderr.String(), "Deleted calendar") {
		t.Errorf("stderr should contain success message, got %q", stderr.String())
	}
}

func Test_runCalendarDelete_Confirmed(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	var stderr bytes.Buffer
	err := runCalendarDelete(mock, strings.NewReader("y\n"), io.Discard, &stderr, "Work", false, false, alwaysInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.deletedCalPath != "/cal/work/" {
		t.Errorf("deleted path = %q, want %q", mock.deletedCalPath, "/cal/work/")
	}
}

func Test_runCalendarDelete_Declined(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	err := runCalendarDelete(mock, strings.NewReader("n\n"), io.Discard, io.Discard, "Work", false, false, alwaysInteractive)
	if !errors.Is(err, ErrCancelled) {
		t.Errorf("expected ErrCancelled, got: %v", err)
	}
}

func Test_runCalendarDelete_NonTTYWithoutForce(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	err := runCalendarDelete(mock, strings.NewReader(""), io.Discard, io.Discard, "Work", false, false, neverInteractive)
	if err == nil {
		t.Fatal("expected error for non-TTY without --force")
	}
	if !strings.Contains(err.Error(), "confirmation required") {
		t.Errorf("error should mention confirmation required, got: %v", err)
	}
}

func Test_runCalendarDelete_DryRun(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
	}
	var stderr bytes.Buffer
	err := runCalendarDelete(mock, strings.NewReader(""), io.Discard, &stderr, "Work", false, true, neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.deletedCalPath != "" {
		t.Error("should not have called DeleteCalendar in dry-run")
	}
	if !strings.Contains(stderr.String(), "Would delete") {
		t.Errorf("stderr should contain dry-run message, got %q", stderr.String())
	}
}

func Test_runCalendarDelete_NotFound(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{},
	}
	err := runCalendarDelete(mock, strings.NewReader(""), io.Discard, io.Discard, "Missing", true, false, neverInteractive)
	if err == nil {
		t.Fatal("expected error for missing calendar")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error should mention not found, got: %v", err)
	}
}

func Test_runCalendarDelete_Error(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{
			{Path: "/cal/work/", Name: "Work"},
		},
		deleteCalErr: fmt.Errorf("server error"),
	}
	err := runCalendarDelete(mock, strings.NewReader(""), io.Discard, io.Discard, "Work", true, false, neverInteractive)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "server error") {
		t.Errorf("error should mention server error, got: %v", err)
	}
}
