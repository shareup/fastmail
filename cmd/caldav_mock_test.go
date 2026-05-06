package cmd

import (
	"time"

	"github.com/shareup/fastmail/internal/caldav"
)

// mockCalDAVClient implements CalDAVClient for testing.
type mockCalDAVClient struct {
	// Calendars
	calendars    []caldav.Calendar
	calendarsErr error
	createCalErr error
	deleteCalErr error
	renameCalErr error

	// Events
	events          []caldav.Event
	eventsErr       error
	event           *caldav.Event
	eventErr        error
	createdEventUID string
	createEventErr  error
	updateEventErr  error
	deleteEventErr  error

	// Next occurrence
	nextOccurrence    *caldav.Event
	nextOccurrenceErr error

	// Import/Export
	importedUID string
	importErr   error
	exportData  []byte
	exportErr   error

	// Todos
	todos           []caldav.Todo
	todosErr        error
	todo            *caldav.Todo
	todoErr         error
	createdTodoUID  string
	createTodoErr   error
	updateTodoErr   error
	completeTodoErr error
	deleteTodoErr   error
	importedTodoUID string
	importTodoErr   error
	exportTodoData  []byte
	exportTodoErr   error

	// Captures
	createdCalPath      string
	createdCalName      string
	deletedCalPath      string
	renamedCalPath      string
	renamedCalName      string
	listCalPath         string
	listFilter          caldav.EventFilter
	gotEventCalPath     string
	gotEventUID         string
	createdEventPath    string
	createdEventData    *caldav.EventData
	updatedEventPath    string
	updatedEventUID     string
	updatedEventData    *caldav.EventData
	deletedEventPath    string
	deletedEventUID     string
	nextOccCalPath      string
	nextOccUID          string
	importedCalPath     string
	importedData        []byte
	exportedCalPath     string
	exportedUID         string
	listTodoCalPath     string
	listTodoFilter      caldav.TodoFilter
	gotTodoCalPath      string
	gotTodoUID          string
	createdTodoPath     string
	createdTodoData     *caldav.TodoData
	updatedTodoPath     string
	updatedTodoUID      string
	updatedTodoPatch    *caldav.TodoPatch
	completedTodoPath   string
	completedTodoUIDs   []string
	completedTodoAt     time.Time
	deletedTodoPath     string
	deletedTodoUID      string
	importedTodoCalPath string
	importedTodoData    []byte
	exportedTodoCalPath string
	exportedTodoUID     string
}

func (m *mockCalDAVClient) GetCalendars() ([]caldav.Calendar, error) {
	return m.calendars, m.calendarsErr
}

func (m *mockCalDAVClient) CreateCalendar(name string) (string, error) {
	m.createdCalName = name
	return m.createdCalPath, m.createCalErr
}

func (m *mockCalDAVClient) DeleteCalendar(path string) error {
	m.deletedCalPath = path
	return m.deleteCalErr
}

func (m *mockCalDAVClient) RenameCalendar(path, newName string) error {
	m.renamedCalPath = path
	m.renamedCalName = newName
	return m.renameCalErr
}

func (m *mockCalDAVClient) ListEvents(calendarPath string, filter caldav.EventFilter) ([]caldav.Event, error) {
	m.listCalPath = calendarPath
	m.listFilter = filter
	return m.events, m.eventsErr
}

func (m *mockCalDAVClient) GetEvent(calendarPath, uid string) (*caldav.Event, error) {
	m.gotEventCalPath = calendarPath
	m.gotEventUID = uid
	return m.event, m.eventErr
}

func (m *mockCalDAVClient) CreateEvent(calendarPath string, data caldav.EventData) (string, error) {
	m.createdEventPath = calendarPath
	m.createdEventData = &data
	return m.createdEventUID, m.createEventErr
}

func (m *mockCalDAVClient) UpdateEvent(calendarPath, uid string, data caldav.EventData) error {
	m.updatedEventPath = calendarPath
	m.updatedEventUID = uid
	m.updatedEventData = &data
	return m.updateEventErr
}

func (m *mockCalDAVClient) DeleteEvent(calendarPath, uid string) error {
	m.deletedEventPath = calendarPath
	m.deletedEventUID = uid
	return m.deleteEventErr
}

func (m *mockCalDAVClient) GetNextOccurrence(calendarPath, uid string) (*caldav.Event, error) {
	m.nextOccCalPath = calendarPath
	m.nextOccUID = uid
	return m.nextOccurrence, m.nextOccurrenceErr
}

func (m *mockCalDAVClient) ImportICS(calendarPath string, data []byte) (string, error) {
	m.importedCalPath = calendarPath
	m.importedData = data
	return m.importedUID, m.importErr
}

func (m *mockCalDAVClient) ExportICS(calendarPath, uid string) ([]byte, error) {
	m.exportedCalPath = calendarPath
	m.exportedUID = uid
	return m.exportData, m.exportErr
}

func (m *mockCalDAVClient) ListTodos(calendarPath string, filter caldav.TodoFilter) ([]caldav.Todo, error) {
	m.listTodoCalPath = calendarPath
	m.listTodoFilter = filter
	return m.todos, m.todosErr
}

func (m *mockCalDAVClient) GetTodo(calendarPath, uid string) (*caldav.Todo, error) {
	m.gotTodoCalPath = calendarPath
	m.gotTodoUID = uid
	return m.todo, m.todoErr
}

func (m *mockCalDAVClient) CreateTodo(calendarPath string, data caldav.TodoData) (string, error) {
	m.createdTodoPath = calendarPath
	m.createdTodoData = &data
	return m.createdTodoUID, m.createTodoErr
}

func (m *mockCalDAVClient) UpdateTodo(calendarPath, uid string, patch caldav.TodoPatch) error {
	m.updatedTodoPath = calendarPath
	m.updatedTodoUID = uid
	m.updatedTodoPatch = &patch
	return m.updateTodoErr
}

func (m *mockCalDAVClient) CompleteTodo(calendarPath, uid string, completedAt time.Time) error {
	m.completedTodoPath = calendarPath
	m.completedTodoUIDs = append(m.completedTodoUIDs, uid)
	m.completedTodoAt = completedAt
	return m.completeTodoErr
}

func (m *mockCalDAVClient) DeleteTodo(calendarPath, uid string) error {
	m.deletedTodoPath = calendarPath
	m.deletedTodoUID = uid
	return m.deleteTodoErr
}

func (m *mockCalDAVClient) ImportTodoICS(calendarPath string, data []byte) (string, error) {
	m.importedTodoCalPath = calendarPath
	m.importedTodoData = data
	return m.importedTodoUID, m.importTodoErr
}

func (m *mockCalDAVClient) ExportTodoICS(calendarPath, uid string) ([]byte, error) {
	m.exportedTodoCalPath = calendarPath
	m.exportedTodoUID = uid
	return m.exportTodoData, m.exportTodoErr
}
