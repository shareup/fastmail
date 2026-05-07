package caldav

import "time"

// Calendar represents a CalDAV calendar.
type Calendar struct {
	Path                string
	Name                string
	Description         string
	SupportedComponents []string
}

// Event represents a calendar event.
type Event struct {
	UID          string
	Path         string
	Summary      string
	Description  string
	Location     string
	Status       string
	Start        time.Time
	End          time.Time
	AllDay       bool
	Organizer    string
	Attendees    []string
	RecurRule    string
	Recurring    bool
	RecurrenceID string
	ETag         string
}

// EventFilter holds filter criteria for listing events.
type EventFilter struct {
	Start    *time.Time
	End      *time.Time
	Summary  string
	Location string
	Status   string
}

// EventData is the input for creating or updating an event.
// It is also the shape for --input-json.
type EventData struct {
	Summary     string    `json:"summary"`
	Description string    `json:"description,omitempty"`
	Location    string    `json:"location,omitempty"`
	Status      string    `json:"status,omitempty"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	AllDay      bool      `json:"allDay,omitempty"`
	Attendees   []string  `json:"attendees,omitempty"`
}

// Todo represents an iCalendar VTODO stored in CalDAV.
type Todo struct {
	UID             string
	Path            string
	Summary         string
	Description     string
	Location        string
	Status          string
	Start           time.Time
	Due             time.Time
	Completed       time.Time
	StartDateOnly   bool
	DueDateOnly     bool
	Priority        int
	PercentComplete int
	Categories      []string
	ETag            string
}

// TodoFilter holds filter criteria for listing todos.
type TodoFilter struct {
	DueAfter  *time.Time
	DueBefore *time.Time
	Summary   string
	Status    string
	All       bool
}

// TodoData is the input for creating a todo.
type TodoData struct {
	Summary         string
	Description     string
	Location        string
	Status          string
	Start           time.Time
	Due             time.Time
	Completed       time.Time
	StartDateOnly   bool
	DueDateOnly     bool
	Priority        *int
	PercentComplete *int
	Categories      []string
}

// TodoPatch is the input for partially updating a todo.
type TodoPatch struct {
	Summary         *string
	Description     *string
	Location        *string
	Status          *string
	Start           *time.Time
	Due             *time.Time
	Completed       *time.Time
	StartDateOnly   bool
	DueDateOnly     bool
	Priority        *int
	PercentComplete *int
	Categories      *[]string
}

// AddressBook represents a CardDAV address book.
type AddressBook struct {
	Path        string
	Name        string
	Description string
}

// Contact represents a CardDAV vCard contact.
type Contact struct {
	ID           string
	Path         string
	FullName     string
	GivenName    string
	FamilyName   string
	Emails       []string
	Phones       []string
	Organization string
	Title        string
	Note         string
	ETag         string
}

// ContactData is the input for creating a contact.
type ContactData struct {
	FullName     string
	GivenName    string
	FamilyName   string
	Emails       []string
	Phones       []string
	Organization string
	Title        string
	Note         string
}

// ContactPatch is the input for partially updating a contact.
type ContactPatch struct {
	FullName     *string
	GivenName    *string
	FamilyName   *string
	Emails       *[]string
	Phones       *[]string
	Organization *string
	Title        *string
	Note         *string
}
