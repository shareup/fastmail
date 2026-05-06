package caldav

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/emersion/go-ical"
	rawcaldav "github.com/emersion/go-webdav/caldav"
	"github.com/google/uuid"
)

const (
	todoStatusNeedsAction = "NEEDS-ACTION"
	todoStatusInProcess   = "IN-PROCESS"
	todoStatusCompleted   = "COMPLETED"
	todoStatusCancelled   = "CANCELLED"
)

// Todos extracts VTODO components from an iCalendar.
func Todos(cal *ical.Calendar) []*ical.Component {
	if cal == nil {
		return nil
	}
	todos := make([]*ical.Component, 0, len(cal.Children))
	for _, child := range cal.Children {
		if child.Name == ical.CompToDo {
			todos = append(todos, child)
		}
	}
	return todos
}

// BuildICalTodo creates a VCALENDAR with a single VTODO from TodoData.
func BuildICalTodo(data TodoData) (*ical.Calendar, error) {
	if err := validateTodoData(data); err != nil {
		return nil, err
	}

	cal := ical.NewCalendar()
	cal.Props.SetText(ical.PropProductID, "-//Fastmail CLI//EN")
	cal.Props.SetText(ical.PropVersion, "2.0")

	todo := ical.NewComponent(ical.CompToDo)
	todo.Props.SetText(ical.PropUID, uuid.New().String())
	todo.Props.SetDateTime(ical.PropDateTimeStamp, time.Now().UTC())
	todo.Props.SetText(ical.PropSummary, data.Summary)

	applyTodoData(todo, data)

	cal.Children = append(cal.Children, todo)
	return cal, nil
}

func validateTodoData(data TodoData) error {
	if strings.TrimSpace(data.Summary) == "" {
		return fmt.Errorf("summary is required")
	}
	if _, err := normalizeTodoStatus(data.Status); err != nil {
		return err
	}
	if data.Priority != nil && (*data.Priority < 0 || *data.Priority > 9) {
		return fmt.Errorf("priority must be between 0 and 9")
	}
	if data.PercentComplete != nil && (*data.PercentComplete < 0 || *data.PercentComplete > 100) {
		return fmt.Errorf("percentComplete must be between 0 and 100")
	}
	return nil
}

func normalizeTodoStatus(status string) (string, error) {
	if status == "" {
		return "", nil
	}
	status = strings.ToUpper(strings.TrimSpace(status))
	switch status {
	case todoStatusNeedsAction, todoStatusInProcess, todoStatusCompleted, todoStatusCancelled:
		return status, nil
	default:
		return "", fmt.Errorf("invalid status %q (expected NEEDS-ACTION, IN-PROCESS, COMPLETED, or CANCELLED)", status)
	}
}

func applyTodoData(todo *ical.Component, data TodoData) {
	if data.Description != "" {
		todo.Props.SetText(ical.PropDescription, data.Description)
	}
	if data.Location != "" {
		todo.Props.SetText(ical.PropLocation, data.Location)
	}
	if status, _ := normalizeTodoStatus(data.Status); status != "" {
		todo.Props.SetText(ical.PropStatus, status)
	}
	if !data.Start.IsZero() {
		setTodoDate(todo, ical.PropDateTimeStart, data.Start, data.StartDateOnly)
	}
	if !data.Due.IsZero() {
		setTodoDate(todo, ical.PropDue, data.Due, data.DueDateOnly)
	}
	if !data.Completed.IsZero() {
		todo.Props.SetDateTime(ical.PropCompleted, data.Completed.UTC())
	}
	if data.Priority != nil {
		setIntProp(todo.Props, ical.PropPriority, *data.Priority)
	}
	if data.PercentComplete != nil {
		setIntProp(todo.Props, ical.PropPercentComplete, *data.PercentComplete)
	}
	if len(data.Categories) > 0 {
		prop := ical.NewProp(ical.PropCategories)
		prop.SetTextList(data.Categories)
		todo.Props.Set(prop)
	}
}

func setTodoDate(todo *ical.Component, name string, value time.Time, dateOnly bool) {
	if dateOnly {
		todo.Props.SetDate(name, value)
		return
	}
	todo.Props.SetDateTime(name, value)
}

func setIntProp(props ical.Props, name string, value int) {
	prop := ical.NewProp(name)
	prop.Value = strconv.Itoa(value)
	props.Set(prop)
}

// ParseTodo extracts the first VTODO from a CalendarObject.
func ParseTodo(obj rawcaldav.CalendarObject) (Todo, error) {
	todos, err := ParseTodos(obj)
	if err != nil {
		return Todo{}, err
	}
	return todos[0], nil
}

// ParseTodos extracts all VTODOs from a CalendarObject.
func ParseTodos(obj rawcaldav.CalendarObject) ([]Todo, error) {
	if obj.Data == nil {
		return nil, fmt.Errorf("calendar object has no data")
	}

	vtodos := Todos(obj.Data)
	if len(vtodos) == 0 {
		return nil, fmt.Errorf("no VTODO in calendar object")
	}

	todos := make([]Todo, 0, len(vtodos))
	for _, vtodo := range vtodos {
		todos = append(todos, parseVTodo(vtodo, obj.Path, obj.ETag))
	}
	return todos, nil
}

func parseVTodo(vtodo *ical.Component, path, etag string) Todo {
	todo := Todo{
		Path: path,
		ETag: etag,
	}

	if uid, err := vtodo.Props.Text(ical.PropUID); err == nil {
		todo.UID = uid
	}
	if summary, err := vtodo.Props.Text(ical.PropSummary); err == nil {
		todo.Summary = summary
	}
	if desc, err := vtodo.Props.Text(ical.PropDescription); err == nil {
		todo.Description = desc
	}
	if loc, err := vtodo.Props.Text(ical.PropLocation); err == nil {
		todo.Location = loc
	}
	if status, err := vtodo.Props.Text(ical.PropStatus); err == nil {
		todo.Status = status
	}
	if startProp := vtodo.Props.Get(ical.PropDateTimeStart); startProp != nil {
		todo.StartDateOnly = isDateOnly(startProp)
		if t, err := startProp.DateTime(time.UTC); err == nil {
			todo.Start = t
		}
	}
	if dueProp := vtodo.Props.Get(ical.PropDue); dueProp != nil {
		todo.DueDateOnly = isDateOnly(dueProp)
		if t, err := dueProp.DateTime(time.UTC); err == nil {
			todo.Due = t
		}
	}
	if completedProp := vtodo.Props.Get(ical.PropCompleted); completedProp != nil {
		if t, err := completedProp.DateTime(time.UTC); err == nil {
			todo.Completed = t
		}
	}
	if priorityProp := vtodo.Props.Get(ical.PropPriority); priorityProp != nil {
		if v, err := priorityProp.Int(); err == nil {
			todo.Priority = v
		}
	}
	if percentProp := vtodo.Props.Get(ical.PropPercentComplete); percentProp != nil {
		if v, err := percentProp.Int(); err == nil {
			todo.PercentComplete = v
		}
	}
	if categoriesProp := vtodo.Props.Get(ical.PropCategories); categoriesProp != nil {
		if categories, err := categoriesProp.TextList(); err == nil {
			todo.Categories = categories
		}
	}

	return todo
}

func todoIsActive(todo Todo) bool {
	return TodoIsActive(todo)
}

// TodoIsActive reports whether a todo should appear in the default active list.
func TodoIsActive(todo Todo) bool {
	status := strings.ToUpper(todo.Status)
	if status == todoStatusCompleted || status == todoStatusCancelled {
		return false
	}
	if !todo.Completed.IsZero() {
		return false
	}
	return todo.PercentComplete < 100
}

// MergeTodoData applies a partial update to the first VTODO in a calendar.
func MergeTodoData(existing *ical.Calendar, patch TodoPatch) (*ical.Calendar, error) {
	todos := Todos(existing)
	if len(todos) == 0 {
		return nil, fmt.Errorf("no VTODO in existing calendar")
	}
	todo := todos[0]

	if patch.Summary != nil {
		todo.Props.SetText(ical.PropSummary, *patch.Summary)
	}
	if patch.Description != nil {
		todo.Props.SetText(ical.PropDescription, *patch.Description)
	}
	if patch.Location != nil {
		todo.Props.SetText(ical.PropLocation, *patch.Location)
	}
	if patch.Status != nil {
		status, err := normalizeTodoStatus(*patch.Status)
		if err != nil {
			return nil, err
		}
		if status == "" {
			todo.Props.Del(ical.PropStatus)
		} else {
			todo.Props.SetText(ical.PropStatus, status)
		}
	}
	if patch.Start != nil {
		setTodoDate(todo, ical.PropDateTimeStart, *patch.Start, patch.StartDateOnly)
	}
	if patch.Due != nil {
		setTodoDate(todo, ical.PropDue, *patch.Due, patch.DueDateOnly)
	}
	if patch.Completed != nil {
		todo.Props.SetDateTime(ical.PropCompleted, patch.Completed.UTC())
	}
	if patch.Priority != nil {
		if *patch.Priority < 0 || *patch.Priority > 9 {
			return nil, fmt.Errorf("priority must be between 0 and 9")
		}
		setIntProp(todo.Props, ical.PropPriority, *patch.Priority)
	}
	if patch.PercentComplete != nil {
		if *patch.PercentComplete < 0 || *patch.PercentComplete > 100 {
			return nil, fmt.Errorf("percentComplete must be between 0 and 100")
		}
		setIntProp(todo.Props, ical.PropPercentComplete, *patch.PercentComplete)
	}
	if patch.Categories != nil {
		if len(*patch.Categories) == 0 {
			todo.Props.Del(ical.PropCategories)
		} else {
			prop := ical.NewProp(ical.PropCategories)
			prop.SetTextList(*patch.Categories)
			todo.Props.Set(prop)
		}
	}

	return existing, nil
}

// CompleteTodoData marks the first VTODO in a calendar complete.
func CompleteTodoData(existing *ical.Calendar, completedAt time.Time) (*ical.Calendar, error) {
	status := todoStatusCompleted
	percent := 100
	completedAt = completedAt.UTC()
	return MergeTodoData(existing, TodoPatch{
		Status:          &status,
		PercentComplete: &percent,
		Completed:       &completedAt,
	})
}

func validateCalendarObjectUID(uid string) error {
	if strings.TrimSpace(uid) == "" {
		return fmt.Errorf("UID cannot be empty")
	}
	if strings.Contains(uid, "..") || strings.ContainsAny(uid, `/\%?#`) {
		return fmt.Errorf("UID %q contains reserved path characters", uid)
	}
	if strings.IndexFunc(uid, func(r rune) bool { return unicode.IsControl(r) }) >= 0 {
		return fmt.Errorf("UID %q contains control characters", uid)
	}
	return nil
}
