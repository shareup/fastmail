package caldav

import (
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-ical"
	rawcaldav "github.com/emersion/go-webdav/caldav"
)

func TestBuildICalTodo_Basic(t *testing.T) {
	cal, err := BuildICalTodo(TodoData{Summary: "Pay invoice"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	todos := Todos(cal)
	if len(todos) != 1 {
		t.Fatalf("todos len = %d, want 1", len(todos))
	}
	if summary, _ := todos[0].Props.Text(ical.PropSummary); summary != "Pay invoice" {
		t.Errorf("summary = %q, want Pay invoice", summary)
	}
	if uid, _ := todos[0].Props.Text(ical.PropUID); uid == "" {
		t.Error("expected generated UID")
	}
	if todos[0].Props.Get(ical.PropDateTimeStamp) == nil {
		t.Error("expected DTSTAMP")
	}
}

func TestBuildICalTodo_WithDateOnlyDueAndDetails(t *testing.T) {
	due := time.Date(2026, 5, 12, 0, 0, 0, 0, time.UTC)
	priority := 3
	percent := 40
	cal, err := BuildICalTodo(TodoData{
		Summary:         "Submit report",
		Description:     "Quarterly report",
		Location:        "Office",
		Status:          "in-process",
		Due:             due,
		DueDateOnly:     true,
		Priority:        &priority,
		PercentComplete: &percent,
		Categories:      []string{"finance", "quarterly"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	todo := Todos(cal)[0]
	if status, _ := todo.Props.Text(ical.PropStatus); status != "IN-PROCESS" {
		t.Errorf("status = %q, want IN-PROCESS", status)
	}
	dueProp := todo.Props.Get(ical.PropDue)
	if dueProp == nil {
		t.Fatal("expected DUE")
	}
	if dueProp.ValueType() != ical.ValueDate {
		t.Errorf("DUE value type = %q, want DATE", dueProp.ValueType())
	}
	if got, _ := dueProp.DateTime(time.UTC); !got.Equal(due) {
		t.Errorf("due = %v, want %v", got, due)
	}
	if got, _ := todo.Props.Get(ical.PropPriority).Int(); got != priority {
		t.Errorf("priority = %d, want %d", got, priority)
	}
	if got, _ := todo.Props.Get(ical.PropPercentComplete).Int(); got != percent {
		t.Errorf("percent = %d, want %d", got, percent)
	}
	cats, err := todo.Props.Get(ical.PropCategories).TextList()
	if err != nil {
		t.Fatalf("categories parse: %v", err)
	}
	if strings.Join(cats, ",") != "finance,quarterly" {
		t.Errorf("categories = %v", cats)
	}
}

func TestBuildICalTodo_Validation(t *testing.T) {
	tests := []struct {
		name string
		data TodoData
	}{
		{name: "missing summary", data: TodoData{}},
		{name: "bad status", data: TodoData{Summary: "Task", Status: "done"}},
		{name: "bad priority", data: TodoData{Summary: "Task", Priority: intPtr(10)}},
		{name: "bad percent", data: TodoData{Summary: "Task", PercentComplete: intPtr(101)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := BuildICalTodo(tt.data); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestParseTodo_Basic(t *testing.T) {
	data := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VTODO\r\nUID:todo-123\r\nDTSTAMP:20260506T120000Z\r\nSUMMARY:Pay invoice\r\nDUE;VALUE=DATE:20260512\r\nSTATUS:NEEDS-ACTION\r\nPERCENT-COMPLETE:0\r\nEND:VTODO\r\nEND:VCALENDAR\r\n"
	cal, err := DecodeCalendar([]byte(data))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	todo, err := ParseTodo(rawcaldav.CalendarObject{Path: "/cal/personal/todo-123.ics", ETag: "etag-1", Data: cal})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if todo.UID != "todo-123" {
		t.Errorf("uid = %q", todo.UID)
	}
	if todo.Summary != "Pay invoice" {
		t.Errorf("summary = %q", todo.Summary)
	}
	if !todo.DueDateOnly {
		t.Error("expected date-only due")
	}
	if todo.Status != "NEEDS-ACTION" {
		t.Errorf("status = %q", todo.Status)
	}
	if !todoIsActive(todo) {
		t.Error("expected todo to be active")
	}
}

func TestParseTodos_NoVTODO(t *testing.T) {
	cal := ical.NewCalendar()
	_, err := ParseTodos(rawcaldav.CalendarObject{Data: cal})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "no VTODO") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMergeTodoData_PreservesUnknownAndAppliesZeroPercent(t *testing.T) {
	cal, err := DecodeCalendar([]byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VTODO\r\nUID:todo-123\r\nDTSTAMP:20260506T120000Z\r\nSUMMARY:Old\r\nX-FASTMAIL-EXTRA:preserve-me\r\nPERCENT-COMPLETE:50\r\nEND:VTODO\r\nEND:VCALENDAR\r\n"))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	zero := 0
	summary := "New"
	merged, err := MergeTodoData(cal, TodoPatch{
		Summary:         &summary,
		PercentComplete: &zero,
	})
	if err != nil {
		t.Fatalf("merge: %v", err)
	}

	todo := Todos(merged)[0]
	if got, _ := todo.Props.Text(ical.PropSummary); got != "New" {
		t.Errorf("summary = %q", got)
	}
	if got, _ := todo.Props.Get(ical.PropPercentComplete).Int(); got != 0 {
		t.Errorf("percent = %d, want 0", got)
	}
	if got, _ := todo.Props.Text("X-FASTMAIL-EXTRA"); got != "preserve-me" {
		t.Errorf("custom prop = %q", got)
	}
}

func TestCompleteTodoData(t *testing.T) {
	cal, err := BuildICalTodo(TodoData{Summary: "Pay invoice"})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	completedAt := time.Date(2026, 5, 6, 12, 0, 0, 0, time.UTC)

	merged, err := CompleteTodoData(cal, completedAt)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	todo := Todos(merged)[0]
	if status, _ := todo.Props.Text(ical.PropStatus); status != "COMPLETED" {
		t.Errorf("status = %q", status)
	}
	if percent, _ := todo.Props.Get(ical.PropPercentComplete).Int(); percent != 100 {
		t.Errorf("percent = %d", percent)
	}
	if got, _ := todo.Props.DateTime(ical.PropCompleted, time.UTC); !got.Equal(completedAt) {
		t.Errorf("completed = %v, want %v", got, completedAt)
	}
}

func TestValidateCalendarObjectUID(t *testing.T) {
	for _, uid := range []string{"bad/uid", "bad%uid", "bad?uid", "bad#uid", "../bad"} {
		t.Run(uid, func(t *testing.T) {
			if err := validateCalendarObjectUID(uid); err == nil {
				t.Fatal("expected error")
			}
		})
	}
	if err := validateCalendarObjectUID("todo-123@example.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func intPtr(v int) *int {
	return &v
}
