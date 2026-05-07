package cmd

import (
	"time"

	"github.com/shareup/fastmail/internal/caldav"
	"github.com/spf13/cobra"
)

// CalDAVClient is the interface for CalDAV operations used by commands.
type CalDAVClient interface {
	// Calendars
	GetCalendars() ([]caldav.Calendar, error)
	CreateCalendar(name string) (string, error)
	DeleteCalendar(path string) error
	RenameCalendar(path, newName string) error

	// Events
	ListEvents(calendarPath string, filter caldav.EventFilter) ([]caldav.Event, error)
	GetEvent(calendarPath, uid string) (*caldav.Event, error)
	CreateEvent(calendarPath string, event caldav.EventData) (string, error)
	UpdateEvent(calendarPath, uid string, event caldav.EventData) error
	DeleteEvent(calendarPath, uid string) error

	// Next occurrence (recurring events)
	GetNextOccurrence(calendarPath, uid string) (*caldav.Event, error)

	// Import/Export
	ImportICS(calendarPath string, data []byte) (string, error)
	ExportICS(calendarPath, uid string) ([]byte, error)

	// Todos
	ListTodos(calendarPath string, filter caldav.TodoFilter) ([]caldav.Todo, error)
	GetTodo(calendarPath, uid string) (*caldav.Todo, error)
	CreateTodo(calendarPath string, todo caldav.TodoData) (string, error)
	UpdateTodo(calendarPath, uid string, patch caldav.TodoPatch) error
	CompleteTodo(calendarPath, uid string, completedAt time.Time) error
	DeleteTodo(calendarPath, uid string) error
	ImportTodoICS(calendarPath string, data []byte) (string, error)
	ExportTodoICS(calendarPath, uid string) ([]byte, error)

	// Contacts
	GetAddressBooks() ([]caldav.AddressBook, error)
	CreateAddressBook(name string) (string, error)
	DeleteAddressBook(path string) error
	RenameAddressBook(path, newName string) error
	ListContacts(addressBookPath string) ([]caldav.Contact, error)
	GetContact(addressBookPath, idOrPath string) (*caldav.Contact, error)
	CreateContact(addressBookPath string, contact caldav.ContactData) (string, error)
	UpdateContact(addressBookPath, idOrPath string, patch caldav.ContactPatch) error
	DeleteContact(addressBookPath, idOrPath string) error
	ImportVCard(addressBookPath string, data []byte) (string, error)
	ExportVCard(addressBookPath, idOrPath string) ([]byte, error)
}

var eventCmd = &cobra.Command{
	Use:     "event",
	Aliases: []string{"ev"},
	Short:   "Manage calendar events",
	Long:    `View, create, and manage Fastmail calendar events.`,
}

func init() {
	rootCmd.AddCommand(eventCmd)
}
