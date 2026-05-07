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

	// Contacts
	addressBooks         []caldav.AddressBook
	addressBooksErr      error
	createAddressBookErr error
	deleteAddressBookErr error
	renameAddressBookErr error
	contacts             []caldav.Contact
	contactsErr          error
	contact              *caldav.Contact
	contactErr           error
	createdContactID     string
	createContactErr     error
	updateContactErr     error
	deleteContactErr     error
	importedContactID    string
	importContactErr     error
	exportContactData    []byte
	exportContactErr     error

	// Captures
	createdCalPath          string
	createdCalName          string
	deletedCalPath          string
	renamedCalPath          string
	renamedCalName          string
	listCalPath             string
	listFilter              caldav.EventFilter
	gotEventCalPath         string
	gotEventUID             string
	createdEventPath        string
	createdEventData        *caldav.EventData
	updatedEventPath        string
	updatedEventUID         string
	updatedEventData        *caldav.EventData
	deletedEventPath        string
	deletedEventUID         string
	nextOccCalPath          string
	nextOccUID              string
	importedCalPath         string
	importedData            []byte
	exportedCalPath         string
	exportedUID             string
	listTodoCalPath         string
	listTodoFilter          caldav.TodoFilter
	gotTodoCalPath          string
	gotTodoUID              string
	createdTodoPath         string
	createdTodoData         *caldav.TodoData
	updatedTodoPath         string
	updatedTodoUID          string
	updatedTodoPatch        *caldav.TodoPatch
	completedTodoPath       string
	completedTodoUIDs       []string
	completedTodoAt         time.Time
	deletedTodoPath         string
	deletedTodoUID          string
	importedTodoCalPath     string
	importedTodoData        []byte
	exportedTodoCalPath     string
	exportedTodoUID         string
	createdAddressBookPath  string
	createdAddressBookName  string
	deletedAddressBookPath  string
	renamedAddressBookPath  string
	renamedAddressBookName  string
	listContactsBookPath    string
	gotContactBookPath      string
	gotContactID            string
	createdContactPath      string
	createdContactData      *caldav.ContactData
	updatedContactBookPath  string
	updatedContactID        string
	updatedContactPatch     *caldav.ContactPatch
	deletedContactBookPath  string
	deletedContactID        string
	importedContactBookPath string
	importedContactData     []byte
	exportedContactBookPath string
	exportedContactID       string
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

func (m *mockCalDAVClient) GetAddressBooks() ([]caldav.AddressBook, error) {
	return m.addressBooks, m.addressBooksErr
}

func (m *mockCalDAVClient) CreateAddressBook(name string) (string, error) {
	m.createdAddressBookName = name
	return m.createdAddressBookPath, m.createAddressBookErr
}

func (m *mockCalDAVClient) DeleteAddressBook(path string) error {
	m.deletedAddressBookPath = path
	return m.deleteAddressBookErr
}

func (m *mockCalDAVClient) RenameAddressBook(path, newName string) error {
	m.renamedAddressBookPath = path
	m.renamedAddressBookName = newName
	return m.renameAddressBookErr
}

func (m *mockCalDAVClient) ListContacts(addressBookPath string) ([]caldav.Contact, error) {
	m.listContactsBookPath = addressBookPath
	return m.contacts, m.contactsErr
}

func (m *mockCalDAVClient) GetContact(addressBookPath, idOrPath string) (*caldav.Contact, error) {
	m.gotContactBookPath = addressBookPath
	m.gotContactID = idOrPath
	return m.contact, m.contactErr
}

func (m *mockCalDAVClient) CreateContact(addressBookPath string, contact caldav.ContactData) (string, error) {
	m.createdContactPath = addressBookPath
	m.createdContactData = &contact
	return m.createdContactID, m.createContactErr
}

func (m *mockCalDAVClient) UpdateContact(addressBookPath, idOrPath string, patch caldav.ContactPatch) error {
	m.updatedContactBookPath = addressBookPath
	m.updatedContactID = idOrPath
	m.updatedContactPatch = &patch
	return m.updateContactErr
}

func (m *mockCalDAVClient) DeleteContact(addressBookPath, idOrPath string) error {
	m.deletedContactBookPath = addressBookPath
	m.deletedContactID = idOrPath
	return m.deleteContactErr
}

func (m *mockCalDAVClient) ImportVCard(addressBookPath string, data []byte) (string, error) {
	m.importedContactBookPath = addressBookPath
	m.importedContactData = data
	return m.importedContactID, m.importContactErr
}

func (m *mockCalDAVClient) ExportVCard(addressBookPath, idOrPath string) ([]byte, error) {
	m.exportedContactBookPath = addressBookPath
	m.exportedContactID = idOrPath
	return m.exportContactData, m.exportContactErr
}
