package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func executeRootCommand(t *testing.T, args ...string) (string, string, error) {
	t.Helper()

	t.Setenv("HOME", t.TempDir())
	t.Setenv("FASTMAIL_TOKEN", "")
	t.Setenv("FASTMAIL_USERNAME", "")
	t.Setenv("FASTMAIL_APP_PASSWORD", "")

	verbose = false
	quiet = false
	noHeader = false
	account = ""
	tokenFlag = ""
	usernameFlag = ""
	appPasswordFlag = ""
	outputFormat = "auto"
	colorFlag = "auto"

	root := NewRootCmd()
	var stdout, stderr bytes.Buffer
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(args)

	err := root.Execute()
	return stdout.String(), stderr.String(), err
}

func TestCalDAVDryRunCommandsWithoutCredentials(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		contains string
	}{
		{name: "calendar create", args: []string{"calendar", "create", "Work", "--dry-run"}, contains: `Would create calendar "Work"`},
		{name: "calendar delete", args: []string{"calendar", "delete", "Work", "--dry-run"}, contains: `Would delete calendar Work`},
		{name: "calendar rename", args: []string{"calendar", "rename", "Work", "Business", "--dry-run"}, contains: `Would rename calendar "Work" to "Business"`},
		{name: "address-book create", args: []string{"address-book", "create", "Team Contacts", "--dry-run"}, contains: `Would create address book "Team Contacts"`},
		{name: "address-book delete", args: []string{"address-book", "delete", "Team Contacts", "--dry-run"}, contains: `Would delete address book Team Contacts`},
		{name: "address-book rename", args: []string{"ab", "rename", "Team Contacts", "Clients", "--dry-run"}, contains: `Would rename address book "Team Contacts" to "Clients"`},
		{name: "event create", args: []string{"event", "create", "--summary", "Meeting", "--start", "2025-07-01T10:00:00", "--end", "2025-07-01T11:00:00", "--dry-run"}, contains: `Calendar: default calendar`},
		{name: "event update", args: []string{"event", "update", "uid-123", "--summary", "Updated", "--dry-run"}, contains: `Would update event uid-123`},
		{name: "event delete", args: []string{"event", "delete", "uid-123", "--dry-run"}, contains: `Would delete event uid-123`},
		{name: "todo create", args: []string{"todo", "create", "--summary", "Pay invoice", "--dry-run"}, contains: `Would create todo`},
		{name: "todo update", args: []string{"todo", "update", "todo-123", "--summary", "Updated", "--dry-run"}, contains: `Would update todo todo-123`},
		{name: "todo complete", args: []string{"todo", "complete", "todo-123", "--dry-run"}, contains: `Would complete todo todo-123`},
		{name: "todo delete", args: []string{"todo", "delete", "todo-123", "--dry-run"}, contains: `Would delete todo todo-123`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, stderr, err := executeRootCommand(t, tt.args...)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !strings.Contains(stderr, tt.contains) {
				t.Fatalf("stderr = %q, want to contain %q", stderr, tt.contains)
			}
		})
	}
}

func TestEventImportDryRunWithoutCredentials(t *testing.T) {
	dir := t.TempDir()
	icsPath := filepath.Join(dir, "event.ics")
	icsContent := "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:test-uid\r\nSUMMARY:Test\r\nDTSTART:20240315T100000Z\r\nDTEND:20240315T110000Z\r\nEND:VEVENT\r\nEND:VCALENDAR"
	if err := os.WriteFile(icsPath, []byte(icsContent), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	_, stderr, err := executeRootCommand(t, "event", "import", icsPath, "--dry-run")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stderr, "Would import") || !strings.Contains(stderr, "default calendar") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestTodoImportDryRunWithoutCredentials(t *testing.T) {
	dir := t.TempDir()
	icsPath := filepath.Join(dir, "todo.ics")
	icsContent := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VTODO\r\nUID:test-uid\r\nDTSTAMP:20260506T120000Z\r\nSUMMARY:Pay invoice\r\nEND:VTODO\r\nEND:VCALENDAR"
	if err := os.WriteFile(icsPath, []byte(icsContent), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	_, stderr, err := executeRootCommand(t, "todo", "import", icsPath, "--dry-run")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stderr, "Would import") || !strings.Contains(stderr, "default calendar") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestEventImportDryRunRejectsInvalidICSWithoutCredentials(t *testing.T) {
	dir := t.TempDir()
	icsPath := filepath.Join(dir, "invalid.ics")
	if err := os.WriteFile(icsPath, []byte("not an ics file"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	_, _, err := executeRootCommand(t, "event", "import", icsPath, "--dry-run")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "failed to parse") {
		t.Fatalf("unexpected error: %v", err)
	}
}
