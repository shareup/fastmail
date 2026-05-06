package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shareup/fastmail/internal/caldav"
)

func Test_runTodoCreate_Success(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars:      []caldav.Calendar{{Path: "/cal/personal/", Name: "Personal", SupportedComponents: []string{"VEVENT", "VTODO"}}},
		createdTodoUID: "todo-123",
	}
	var out bytes.Buffer

	err := runTodoCreate(mock, &out, io.Discard, todoCreateOptions{
		summary:     "Pay invoice",
		due:         "2026-05-12",
		status:      "needs-action",
		description: "Invoice #123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out.String()) != "todo-123" {
		t.Fatalf("stdout = %q", out.String())
	}
	if mock.createdTodoPath != "/cal/personal/" {
		t.Errorf("calendar path = %q", mock.createdTodoPath)
	}
	if mock.createdTodoData == nil || mock.createdTodoData.Summary != "Pay invoice" {
		t.Fatalf("CreateTodo data = %#v", mock.createdTodoData)
	}
	if mock.createdTodoData.Due.IsZero() || !mock.createdTodoData.DueDateOnly {
		t.Fatalf("expected date-only due, got %#v", mock.createdTodoData)
	}
}

func Test_runTodoCreate_RejectsKnownUnsupportedCalendar(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{{Path: "/cal/events/", Name: "Events", SupportedComponents: []string{"VEVENT"}}},
	}

	err := runTodoCreate(mock, io.Discard, io.Discard, todoCreateOptions{
		summary:  "Pay invoice",
		calendar: "Events",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "does not support todos") {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdTodoData != nil {
		t.Fatal("CreateTodo should not be called")
	}
}

func Test_runTodoCreate_InputJSONRejectsUnknownField(t *testing.T) {
	err := runTodoCreate(&mockCalDAVClient{}, io.Discard, io.Discard, todoCreateOptions{
		inputJSON: `{"summary":"Pay invoice","bogus":true}`,
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid --input-json") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func Test_runTodoCreate_DryRunDoesNotCallClient(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer
	err := runTodoCreate(mock, io.Discard, &stderr, todoCreateOptions{
		summary: "Pay invoice",
		dryRun:  true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdTodoData != nil {
		t.Fatal("CreateTodo should not be called")
	}
	if !strings.Contains(stderr.String(), "Would create todo") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func Test_runTodoList_DefaultActiveOnly(t *testing.T) {
	due := time.Date(2026, 5, 12, 0, 0, 0, 0, time.UTC)
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{{Path: "/cal/personal/", Name: "Personal", SupportedComponents: []string{"VTODO"}}},
		todos: []caldav.Todo{
			{UID: "active-1", Summary: "Active", Due: due, DueDateOnly: true, Status: "NEEDS-ACTION"},
			{UID: "done-1", Summary: "Done", Status: "COMPLETED", PercentComplete: 100},
		},
	}
	var out bytes.Buffer

	err := runTodoList(mock, &out, io.Discard, todoListOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, "active-1") {
		t.Fatalf("expected active todo in output, got %q", output)
	}
	if strings.Contains(output, "done-1") {
		t.Fatalf("did not expect completed todo in output: %q", output)
	}
}

func Test_runTodoList_AllIncludesCompleted(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{{Path: "/cal/personal/", Name: "Personal"}},
		todos: []caldav.Todo{
			{UID: "active-1", Summary: "Active"},
			{UID: "done-1", Summary: "Done", Status: "COMPLETED", PercentComplete: 100},
		},
	}
	var out bytes.Buffer

	err := runTodoList(mock, &out, io.Discard, todoListOptions{format: FormatPlain, all: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "done-1") {
		t.Fatalf("expected completed todo in output, got %q", out.String())
	}
}

func Test_runTodoList_StatusIncludesCompleted(t *testing.T) {
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{{Path: "/cal/personal/", Name: "Personal"}},
		todos: []caldav.Todo{
			{UID: "done-1", Summary: "Done", Status: "COMPLETED", PercentComplete: 100},
		},
	}
	var out bytes.Buffer

	err := runTodoList(mock, &out, io.Discard, todoListOptions{format: FormatPlain, status: "completed"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "done-1") {
		t.Fatalf("expected completed todo in output, got %q", out.String())
	}
	if mock.listTodoFilter.Status != "COMPLETED" {
		t.Fatalf("status filter = %q, want COMPLETED", mock.listTodoFilter.Status)
	}
	if !mock.listTodoFilter.All {
		t.Fatal("status filter should include inactive todos")
	}
}

func Test_runTodoList_DueFilterExcludesUndated(t *testing.T) {
	due := time.Date(2026, 5, 12, 0, 0, 0, 0, time.UTC)
	mock := &mockCalDAVClient{
		calendars: []caldav.Calendar{{Path: "/cal/personal/", Name: "Personal"}},
		todos: []caldav.Todo{
			{UID: "dated-1", Summary: "Dated", Due: due, DueDateOnly: true},
			{UID: "undated-1", Summary: "Undated"},
		},
	}
	var out bytes.Buffer

	err := runTodoList(mock, &out, io.Discard, todoListOptions{format: FormatPlain, dueBefore: "2026-05-13"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, "dated-1") {
		t.Fatalf("expected dated todo in output, got %q", output)
	}
	if strings.Contains(output, "undated-1") {
		t.Fatalf("did not expect undated todo in output: %q", output)
	}
}

func Test_runTodoShow_JSON(t *testing.T) {
	mock := &mockCalDAVClient{todo: &caldav.Todo{UID: "todo-123", Summary: "Pay invoice", Status: "NEEDS-ACTION"}}
	var out bytes.Buffer

	err := runTodoShow(mock, &out, io.Discard, "todo-123", todoShowOptions{format: FormatJSON})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), `"uid": "todo-123"`) {
		t.Fatalf("stdout = %q", out.String())
	}
}

func Test_runTodoUpdate_PatchZeroPercent(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runTodoUpdate(mock, io.Discard, io.Discard, "todo-123", todoUpdateOptions{
		percentComplete: intPtr(0),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.updatedTodoPatch == nil || mock.updatedTodoPatch.PercentComplete == nil || *mock.updatedTodoPatch.PercentComplete != 0 {
		t.Fatalf("patch = %#v", mock.updatedTodoPatch)
	}
}

func Test_runTodoComplete_Multiple(t *testing.T) {
	now := time.Date(2026, 5, 6, 12, 0, 0, 0, time.UTC)
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer

	err := runTodoComplete(mock, &stderr, []string{"todo-1", "todo-2"}, "", false, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mock.completedTodoUIDs) != 2 {
		t.Fatalf("completed UIDs = %#v", mock.completedTodoUIDs)
	}
	if !mock.completedTodoAt.Equal(now) {
		t.Fatalf("completed at = %v", mock.completedTodoAt)
	}
	if !strings.Contains(stderr.String(), "Completed todo todo-1") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func Test_runTodoDelete_RequiresConfirmation(t *testing.T) {
	mock := &mockCalDAVClient{}
	err := runTodoDelete(mock, strings.NewReader("n\n"), io.Discard, []string{"todo-1"}, "", false, false, func() bool { return true })
	if err == nil {
		t.Fatal("expected cancellation")
	}
	if mock.deletedTodoUID != "" {
		t.Fatal("DeleteTodo should not be called")
	}
}

func Test_runTodoImport_Success(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todo.ics")
	data := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VTODO\r\nUID:todo-123\r\nDTSTAMP:20260506T120000Z\r\nSUMMARY:Pay invoice\r\nEND:VTODO\r\nEND:VCALENDAR\r\n"
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	mock := &mockCalDAVClient{
		calendars:       []caldav.Calendar{{Path: "/cal/personal/", Name: "Personal"}},
		importedTodoUID: "todo-123",
	}
	var out bytes.Buffer

	err := runTodoImport(mock, &out, io.Discard, path, "", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out.String()) != "todo-123" {
		t.Fatalf("stdout = %q", out.String())
	}
	if mock.importedTodoCalPath != "/cal/personal/" {
		t.Fatalf("calendar = %q", mock.importedTodoCalPath)
	}
}

func Test_runTodoExport_Success(t *testing.T) {
	mock := &mockCalDAVClient{exportTodoData: []byte("BEGIN:VCALENDAR\r\nBEGIN:VTODO\r\nUID:todo-123\r\nEND:VTODO\r\nEND:VCALENDAR\r\n")}
	var out bytes.Buffer

	err := runTodoExport(mock, &out, io.Discard, "todo-123", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "BEGIN:VTODO") {
		t.Fatalf("stdout = %q", out.String())
	}
	if mock.exportedTodoUID != "todo-123" {
		t.Fatalf("exported UID = %q", mock.exportedTodoUID)
	}
}

func intPtr(v int) *int {
	return &v
}
