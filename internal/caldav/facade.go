package caldav

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/emersion/go-ical"
	rawcaldav "github.com/emersion/go-webdav/caldav"
	rawcarddav "github.com/emersion/go-webdav/carddav"
)

// Facade wraps a CalDAV Client and provides high-level methods.
type Facade struct {
	client *Client
}

// NewFacade creates a new Facade wrapping the given Client.
func NewFacade(client *Client) *Facade {
	return &Facade{client: client}
}

// GetCalendars returns all calendars for the authenticated user.
func (f *Facade) GetCalendars() ([]Calendar, error) {
	ctx := context.Background()
	homeSet, err := f.client.FindHomeSet(ctx)
	if err != nil {
		return nil, err
	}

	rawCals, err := f.client.CalDAVClient().FindCalendars(ctx, homeSet)
	if err != nil {
		return nil, fmt.Errorf("failed to list calendars: %w", err)
	}

	calendars := make([]Calendar, 0, len(rawCals))
	for _, rc := range rawCals {
		calendars = append(calendars, ParseCalendar(rc))
	}
	return calendars, nil
}

// GetAddressBooks returns all address books for the authenticated user.
func (f *Facade) GetAddressBooks() ([]AddressBook, error) {
	ctx := context.Background()
	homeSet, err := f.client.FindAddressBookHomeSet(ctx)
	if err != nil {
		return nil, err
	}
	cardClient, err := f.client.CardDAVClient()
	if err != nil {
		return nil, err
	}

	rawBooks, err := cardClient.FindAddressBooks(ctx, homeSet)
	if err != nil {
		return nil, fmt.Errorf("failed to list address books: %w", err)
	}
	books := make([]AddressBook, 0, len(rawBooks))
	for _, rawBook := range rawBooks {
		books = append(books, AddressBook{
			Path:        rawBook.Path,
			Name:        rawBook.Name,
			Description: rawBook.Description,
		})
	}
	return books, nil
}

// CreateCalendar creates a new calendar with the given name and returns its path.
func (f *Facade) CreateCalendar(name string) (string, error) {
	ctx := context.Background()
	homeSet, err := f.client.FindHomeSet(ctx)
	if err != nil {
		return "", err
	}

	displayName, slug, err := NormalizeCalendarCreateName(name)
	if err != nil {
		return "", err
	}
	path := ensureTrailingSlash(homeSet) + slug + "/"

	return path, f.client.MkCalendar(ctx, path, displayName)
}

// CreateAddressBook creates a new address book with the given name and returns its path.
func (f *Facade) CreateAddressBook(name string) (string, error) {
	ctx := context.Background()
	homeSet, err := f.client.FindAddressBookHomeSet(ctx)
	if err != nil {
		return "", err
	}

	displayName, slug, err := NormalizeAddressBookCreateName(name)
	if err != nil {
		return "", err
	}
	path := ensureTrailingSlash(homeSet) + slug + "/"

	return path, f.client.MkAddressBook(ctx, path, displayName)
}

// DeleteCalendar deletes the calendar at the given path.
func (f *Facade) DeleteCalendar(path string) error {
	return f.client.RemoveAll(context.Background(), path)
}

// RenameCalendar changes the display name of a calendar.
func (f *Facade) RenameCalendar(path, newName string) error {
	return f.client.PropPatchDisplayName(context.Background(), path, newName)
}

// DeleteAddressBook deletes the address book at the given path.
func (f *Facade) DeleteAddressBook(path string) error {
	return f.client.DeleteAddressBook(context.Background(), path)
}

// RenameAddressBook changes the display name of an address book.
func (f *Facade) RenameAddressBook(path, newName string) error {
	return f.client.PropPatchAddressBookDisplayName(context.Background(), path, newName)
}

// ListEvents returns events in the given calendar matching the filter.
func (f *Facade) ListEvents(calendarPath string, filter EventFilter) ([]Event, error) {
	ctx := context.Background()
	hasTimeRange := filter.Start != nil && filter.End != nil

	vevent := buildVEventFilter(filter)

	compReq := rawcaldav.CalendarCompRequest{
		Name:     "VCALENDAR",
		AllProps: true,
		AllComps: true,
	}

	// Expand recurring events into individual occurrences
	if hasTimeRange {
		compReq.Expand = &rawcaldav.CalendarExpandRequest{
			Start: *filter.Start,
			End:   *filter.End,
		}
	}

	query := &rawcaldav.CalendarQuery{
		CompRequest: compReq,
		CompFilter: rawcaldav.CompFilter{
			Name:  "VCALENDAR",
			Comps: []rawcaldav.CompFilter{vevent},
		},
	}

	objects, err := f.client.CalDAVClient().QueryCalendar(ctx, calendarPath, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query calendar: %w", err)
	}

	events := make([]Event, 0, len(objects))
	for _, obj := range objects {
		evs, err := ParseEvents(obj)
		if err != nil {
			continue // Skip unparseable events
		}
		events = append(events, evs...)
	}

	// Second query: fetch master events (without expand) to backfill RecurRule.
	// Expand strips RRULE from occurrences, so we need the originals.
	if hasTimeRange {
		masterVEvent := buildVEventFilter(filter)
		masterQuery := &rawcaldav.CalendarQuery{
			CompRequest: rawcaldav.CalendarCompRequest{
				Name:     "VCALENDAR",
				AllProps: true,
				AllComps: true,
			},
			CompFilter: rawcaldav.CompFilter{
				Name:  "VCALENDAR",
				Comps: []rawcaldav.CompFilter{masterVEvent},
			},
		}

		masterObjects, err := f.client.CalDAVClient().QueryCalendar(ctx, calendarPath, masterQuery)
		if err == nil {
			rruleMap := make(map[string]string)
			for _, obj := range masterObjects {
				ev, err := ParseEvent(obj)
				if err != nil {
					continue
				}
				if ev.RecurRule != "" {
					rruleMap[ev.UID] = ev.RecurRule
				}
			}
			for i := range events {
				if rule, ok := rruleMap[events[i].UID]; ok {
					events[i].RecurRule = rule
					events[i].Recurring = true
				}
			}
		}
	}

	return events, nil
}

// ListTodos returns VTODOs in the given calendar matching the filter.
func (f *Facade) ListTodos(calendarPath string, filter TodoFilter) ([]Todo, error) {
	ctx := context.Background()
	vtodo, err := buildVTodoFilter(filter)
	if err != nil {
		return nil, err
	}

	query := &rawcaldav.CalendarQuery{
		CompRequest: rawcaldav.CalendarCompRequest{
			Name:     "VCALENDAR",
			AllProps: true,
			AllComps: true,
		},
		CompFilter: rawcaldav.CompFilter{
			Name:  "VCALENDAR",
			Comps: []rawcaldav.CompFilter{vtodo},
		},
	}

	objects, err := f.client.CalDAVClient().QueryCalendar(ctx, calendarPath, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query todos: %w", err)
	}

	todos := make([]Todo, 0, len(objects))
	for _, obj := range objects {
		parsed, err := ParseTodos(obj)
		if err != nil {
			continue
		}
		for _, todo := range parsed {
			if !TodoMatchesFilter(todo, filter) {
				continue
			}
			todos = append(todos, todo)
		}
	}
	return todos, nil
}

// ListContacts returns contacts in the given address book. If addressBookPath is empty, searches all address books.
func (f *Facade) ListContacts(addressBookPath string) ([]Contact, error) {
	ctx := context.Background()
	paths := []string{addressBookPath}
	if addressBookPath == "" {
		books, err := f.GetAddressBooks()
		if err != nil {
			return nil, err
		}
		paths = make([]string, len(books))
		for i, book := range books {
			paths[i] = book.Path
		}
	}

	cardClient, err := f.client.CardDAVClient()
	if err != nil {
		return nil, err
	}
	query := &rawcarddav.AddressBookQuery{
		DataRequest: rawcarddav.AddressDataRequest{AllProp: true},
	}

	var contacts []Contact
	for _, path := range paths {
		objects, err := cardClient.QueryAddressBook(ctx, path, query)
		if err != nil {
			return nil, fmt.Errorf("failed to query contacts: %w", err)
		}
		for _, obj := range objects {
			contacts = append(contacts, ParseContact(obj))
		}
	}
	return contacts, nil
}

func buildVTodoFilter(filter TodoFilter) (rawcaldav.CompFilter, error) {
	vtodo := rawcaldav.CompFilter{Name: "VTODO"}

	if filter.DueAfter != nil && filter.DueBefore != nil {
		vtodo.Start = *filter.DueAfter
		vtodo.End = *filter.DueBefore
	}
	if filter.Summary != "" {
		vtodo.Props = append(vtodo.Props, rawcaldav.PropFilter{
			Name:      "SUMMARY",
			TextMatch: &rawcaldav.TextMatch{Text: filter.Summary},
		})
	}
	if filter.Status != "" {
		status, err := normalizeTodoStatus(filter.Status)
		if err != nil {
			return rawcaldav.CompFilter{}, err
		}
		vtodo.Props = append(vtodo.Props, rawcaldav.PropFilter{
			Name:      "STATUS",
			TextMatch: &rawcaldav.TextMatch{Text: status},
		})
	}
	return vtodo, nil
}

// TodoMatchesFilter reports whether a parsed todo satisfies a TodoFilter.
func TodoMatchesFilter(todo Todo, filter TodoFilter) bool {
	if !filter.All && !todoIsActive(todo) {
		return false
	}
	if filter.DueAfter != nil || filter.DueBefore != nil {
		if todo.Due.IsZero() {
			return false
		}
		if filter.DueAfter != nil && todo.Due.Before(*filter.DueAfter) {
			return false
		}
		if filter.DueBefore != nil && todo.Due.After(*filter.DueBefore) {
			return false
		}
	}
	if filter.Summary != "" && !strings.Contains(strings.ToLower(todo.Summary), strings.ToLower(filter.Summary)) {
		return false
	}
	if filter.Status != "" && !strings.EqualFold(todo.Status, filter.Status) {
		return false
	}
	return true
}

// buildVEventFilter constructs a VEVENT comp-filter from the given EventFilter.
func buildVEventFilter(filter EventFilter) rawcaldav.CompFilter {
	vevent := rawcaldav.CompFilter{
		Name: "VEVENT",
	}

	if filter.Start != nil && filter.End != nil {
		vevent.Start = *filter.Start
		vevent.End = *filter.End
	}

	if filter.Summary != "" {
		vevent.Props = append(vevent.Props, rawcaldav.PropFilter{
			Name:      "SUMMARY",
			TextMatch: &rawcaldav.TextMatch{Text: filter.Summary},
		})
	}
	if filter.Location != "" {
		vevent.Props = append(vevent.Props, rawcaldav.PropFilter{
			Name:      "LOCATION",
			TextMatch: &rawcaldav.TextMatch{Text: filter.Location},
		})
	}
	if filter.Status != "" {
		vevent.Props = append(vevent.Props, rawcaldav.PropFilter{
			Name:      "STATUS",
			TextMatch: &rawcaldav.TextMatch{Text: filter.Status},
		})
	}

	return vevent
}

// GetEvent finds an event by UID in the given calendar.
// If calendarPath is empty, searches all calendars.
func (f *Facade) GetEvent(calendarPath, uid string) (*Event, error) {
	ctx := context.Background()

	paths := []string{calendarPath}
	if calendarPath == "" {
		calendars, err := f.GetCalendars()
		if err != nil {
			return nil, err
		}
		paths = make([]string, len(calendars))
		for i, c := range calendars {
			paths[i] = c.Path
		}
	}

	query := &rawcaldav.CalendarQuery{
		CompRequest: rawcaldav.CalendarCompRequest{
			Name:     "VCALENDAR",
			AllProps: true,
			AllComps: true,
		},
		CompFilter: rawcaldav.CompFilter{
			Name: "VCALENDAR",
			Comps: []rawcaldav.CompFilter{
				{
					Name: "VEVENT",
					Props: []rawcaldav.PropFilter{
						{
							Name:      "UID",
							TextMatch: &rawcaldav.TextMatch{Text: uid},
						},
					},
				},
			},
		},
	}

	for _, path := range paths {
		objects, err := f.client.CalDAVClient().QueryCalendar(ctx, path, query)
		if err != nil {
			continue
		}
		for _, obj := range objects {
			ev, err := ParseEvent(obj)
			if err != nil {
				continue
			}
			if ev.UID == uid {
				return &ev, nil
			}
		}
	}

	return nil, fmt.Errorf("event %q not found", uid)
}

// GetTodo finds a VTODO by UID. If calendarPath is empty, searches all calendars.
func (f *Facade) GetTodo(calendarPath, uid string) (*Todo, error) {
	ctx := context.Background()
	if err := validateCalendarObjectUID(uid); err != nil {
		return nil, err
	}

	paths := []string{calendarPath}
	if calendarPath == "" {
		calendars, err := f.GetCalendars()
		if err != nil {
			return nil, err
		}
		paths = make([]string, len(calendars))
		for i, c := range calendars {
			paths[i] = c.Path
		}
	}

	query := &rawcaldav.CalendarQuery{
		CompRequest: rawcaldav.CalendarCompRequest{
			Name:     "VCALENDAR",
			AllProps: true,
			AllComps: true,
		},
		CompFilter: rawcaldav.CompFilter{
			Name: "VCALENDAR",
			Comps: []rawcaldav.CompFilter{
				{
					Name: "VTODO",
					Props: []rawcaldav.PropFilter{
						{
							Name:      "UID",
							TextMatch: &rawcaldav.TextMatch{Text: uid},
						},
					},
				},
			},
		},
	}

	for _, path := range paths {
		objects, err := f.client.CalDAVClient().QueryCalendar(ctx, path, query)
		if err != nil {
			continue
		}
		for _, obj := range objects {
			todo, err := ParseTodo(obj)
			if err != nil {
				continue
			}
			if todo.UID == uid {
				return &todo, nil
			}
		}
	}

	return nil, fmt.Errorf("todo %q not found", uid)
}

// GetContact finds a contact by ID or path. If addressBookPath is empty, searches all address books.
func (f *Facade) GetContact(addressBookPath, idOrPath string) (*Contact, error) {
	if strings.TrimSpace(idOrPath) == "" {
		return nil, fmt.Errorf("contact ID cannot be empty")
	}
	contacts, err := f.ListContacts(addressBookPath)
	if err != nil {
		return nil, err
	}
	for _, contact := range contacts {
		if contact.ID == idOrPath || contact.Path == idOrPath || strings.TrimSuffix(pathBase(contact.Path), ".vcf") == idOrPath {
			c := contact
			return &c, nil
		}
	}
	return nil, fmt.Errorf("contact %q not found", idOrPath)
}

// GetNextOccurrence finds the next upcoming occurrence of a recurring event.
// It queries the CalDAV server with time-range expansion (now → +1 year) and
// a UID filter, then returns the earliest occurrence with Start >= now.
// Returns nil, nil if no future occurrences exist within the search window.
func (f *Facade) GetNextOccurrence(calendarPath, uid string) (*Event, error) {
	ctx := context.Background()
	now := time.Now().UTC()
	end := now.AddDate(1, 0, 0)

	query := &rawcaldav.CalendarQuery{
		CompRequest: rawcaldav.CalendarCompRequest{
			Name:     "VCALENDAR",
			AllProps: true,
			AllComps: true,
			Expand: &rawcaldav.CalendarExpandRequest{
				Start: now,
				End:   end,
			},
		},
		CompFilter: rawcaldav.CompFilter{
			Name: "VCALENDAR",
			Comps: []rawcaldav.CompFilter{
				{
					Name:  "VEVENT",
					Start: now,
					End:   end,
					Props: []rawcaldav.PropFilter{
						{
							Name:      "UID",
							TextMatch: &rawcaldav.TextMatch{Text: uid},
						},
					},
				},
			},
		},
	}

	objects, err := f.client.CalDAVClient().QueryCalendar(ctx, calendarPath, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query next occurrence: %w", err)
	}

	var earliest *Event
	for _, obj := range objects {
		evs, err := ParseEvents(obj)
		if err != nil {
			continue
		}
		for _, ev := range evs {
			if ev.UID != uid {
				continue
			}
			if !ev.Start.Before(now) && (earliest == nil || ev.Start.Before(earliest.Start)) {
				e := ev
				earliest = &e
			}
		}
	}

	return earliest, nil
}

// CreateEvent creates a new event in the given calendar and returns the UID.
func (f *Facade) CreateEvent(calendarPath string, data EventData) (string, error) {
	ctx := context.Background()

	cal, err := BuildICalEvent(data)
	if err != nil {
		return "", fmt.Errorf("failed to build event: %w", err)
	}

	events := cal.Events()
	if len(events) == 0 {
		return "", fmt.Errorf("no event in generated calendar")
	}
	uid, _ := events[0].Props.Text(ical.PropUID)

	path := ensureTrailingSlash(calendarPath) + uid + ".ics"
	if _, err := f.client.CalDAVClient().PutCalendarObject(ctx, path, cal); err != nil {
		return "", fmt.Errorf("failed to create event: %w", err)
	}

	return uid, nil
}

// CreateTodo creates a new VTODO in the given calendar and returns the UID.
func (f *Facade) CreateTodo(calendarPath string, data TodoData) (string, error) {
	ctx := context.Background()

	cal, err := BuildICalTodo(data)
	if err != nil {
		return "", fmt.Errorf("failed to build todo: %w", err)
	}

	todos := Todos(cal)
	if len(todos) == 0 {
		return "", fmt.Errorf("no todo in generated calendar")
	}
	uid, _ := todos[0].Props.Text(ical.PropUID)
	if err := validateCalendarObjectUID(uid); err != nil {
		return "", err
	}

	path := ensureTrailingSlash(calendarPath) + uid + ".ics"
	if _, err := f.client.CalDAVClient().PutCalendarObject(ctx, path, cal); err != nil {
		return "", fmt.Errorf("failed to create todo: %w", err)
	}

	return uid, nil
}

// CreateContact creates a new vCard contact in the given address book and returns its ID.
func (f *Facade) CreateContact(addressBookPath string, data ContactData) (string, error) {
	ctx := context.Background()
	card, err := BuildVCardContact(data)
	if err != nil {
		return "", fmt.Errorf("failed to build contact: %w", err)
	}
	uid, card, err := ensureVCardUID(card)
	if err != nil {
		return "", err
	}
	cardClient, err := f.client.CardDAVClient()
	if err != nil {
		return "", err
	}

	path := ensureTrailingSlash(addressBookPath) + uid + ".vcf"
	if _, err := cardClient.PutAddressObject(ctx, path, card); err != nil {
		return "", fmt.Errorf("failed to create contact: %w", err)
	}
	return uid, nil
}

// UpdateEvent updates an existing event with partial data.
func (f *Facade) UpdateEvent(calendarPath, uid string, data EventData) error {
	ctx := context.Background()

	ev, err := f.GetEvent(calendarPath, uid)
	if err != nil {
		return err
	}

	// Fetch the full calendar object to get the existing iCalendar data
	obj, err := f.client.CalDAVClient().GetCalendarObject(ctx, ev.Path)
	if err != nil {
		return fmt.Errorf("failed to get calendar object: %w", err)
	}
	if obj.Data == nil {
		return fmt.Errorf("calendar object has no data")
	}

	merged, err := MergeEventData(obj.Data, data)
	if err != nil {
		return fmt.Errorf("failed to merge event data: %w", err)
	}

	if _, err := f.client.CalDAVClient().PutCalendarObject(ctx, ev.Path, merged); err != nil {
		return fmt.Errorf("failed to update event: %w", err)
	}

	return nil
}

// UpdateTodo updates an existing VTODO with partial data.
func (f *Facade) UpdateTodo(calendarPath, uid string, patch TodoPatch) error {
	ctx := context.Background()

	todo, err := f.GetTodo(calendarPath, uid)
	if err != nil {
		return err
	}

	obj, err := f.client.CalDAVClient().GetCalendarObject(ctx, todo.Path)
	if err != nil {
		return fmt.Errorf("failed to get calendar object: %w", err)
	}
	if obj.Data == nil {
		return fmt.Errorf("calendar object has no data")
	}

	merged, err := MergeTodoData(obj.Data, patch)
	if err != nil {
		return fmt.Errorf("failed to merge todo data: %w", err)
	}

	if _, err := f.client.CalDAVClient().PutCalendarObject(ctx, todo.Path, merged); err != nil {
		return fmt.Errorf("failed to update todo: %w", err)
	}
	return nil
}

// UpdateContact applies a partial vCard update.
func (f *Facade) UpdateContact(addressBookPath, idOrPath string, patch ContactPatch) error {
	ctx := context.Background()
	contact, err := f.GetContact(addressBookPath, idOrPath)
	if err != nil {
		return err
	}
	cardClient, err := f.client.CardDAVClient()
	if err != nil {
		return err
	}
	obj, err := cardClient.GetAddressObject(ctx, contact.Path)
	if err != nil {
		return fmt.Errorf("failed to get address object: %w", err)
	}
	merged, err := MergeContactData(obj.Card, patch)
	if err != nil {
		return fmt.Errorf("failed to merge contact data: %w", err)
	}
	if _, err := cardClient.PutAddressObject(ctx, contact.Path, merged); err != nil {
		return fmt.Errorf("failed to update contact: %w", err)
	}
	return nil
}

// CompleteTodo marks an existing VTODO complete.
func (f *Facade) CompleteTodo(calendarPath, uid string, completedAt time.Time) error {
	ctx := context.Background()

	todo, err := f.GetTodo(calendarPath, uid)
	if err != nil {
		return err
	}

	obj, err := f.client.CalDAVClient().GetCalendarObject(ctx, todo.Path)
	if err != nil {
		return fmt.Errorf("failed to get calendar object: %w", err)
	}
	if obj.Data == nil {
		return fmt.Errorf("calendar object has no data")
	}

	merged, err := CompleteTodoData(obj.Data, completedAt)
	if err != nil {
		return fmt.Errorf("failed to complete todo: %w", err)
	}

	if _, err := f.client.CalDAVClient().PutCalendarObject(ctx, todo.Path, merged); err != nil {
		return fmt.Errorf("failed to complete todo: %w", err)
	}
	return nil
}

// DeleteEvent deletes an event by UID.
func (f *Facade) DeleteEvent(calendarPath, uid string) error {
	ev, err := f.GetEvent(calendarPath, uid)
	if err != nil {
		return err
	}
	return f.client.RemoveAll(context.Background(), ev.Path)
}

// DeleteTodo deletes a VTODO by UID.
func (f *Facade) DeleteTodo(calendarPath, uid string) error {
	todo, err := f.GetTodo(calendarPath, uid)
	if err != nil {
		return err
	}
	return f.client.RemoveAll(context.Background(), todo.Path)
}

// DeleteContact deletes a contact by ID or path.
func (f *Facade) DeleteContact(addressBookPath, idOrPath string) error {
	contact, err := f.GetContact(addressBookPath, idOrPath)
	if err != nil {
		return err
	}
	return f.client.RemoveAll(context.Background(), contact.Path)
}

// ImportICS imports iCalendar data into the given calendar and returns the UID.
func (f *Facade) ImportICS(calendarPath string, data []byte) (string, error) {
	ctx := context.Background()

	cal, err := DecodeCalendar(data)
	if err != nil {
		return "", fmt.Errorf("failed to parse ICS data: %w", err)
	}

	events := cal.Events()
	if len(events) == 0 {
		return "", fmt.Errorf("no VEVENT found in ICS data")
	}

	uid, _ := events[0].Props.Text(ical.PropUID)
	if uid == "" {
		return "", fmt.Errorf("event has no UID")
	}

	path := ensureTrailingSlash(calendarPath) + uid + ".ics"
	if _, err := f.client.CalDAVClient().PutCalendarObject(ctx, path, cal); err != nil {
		return "", fmt.Errorf("failed to import event: %w", err)
	}

	return uid, nil
}

// ImportTodoICS imports VTODO iCalendar data into the given calendar and returns the UID.
func (f *Facade) ImportTodoICS(calendarPath string, data []byte) (string, error) {
	ctx := context.Background()

	cal, err := DecodeCalendar(data)
	if err != nil {
		return "", fmt.Errorf("failed to parse ICS data: %w", err)
	}

	todos := Todos(cal)
	if len(todos) == 0 {
		return "", fmt.Errorf("no VTODO found in ICS data")
	}

	uid, _ := todos[0].Props.Text(ical.PropUID)
	if uid == "" {
		return "", fmt.Errorf("todo has no UID")
	}
	if err := validateCalendarObjectUID(uid); err != nil {
		return "", err
	}

	path := ensureTrailingSlash(calendarPath) + uid + ".ics"
	if _, err := f.client.CalDAVClient().PutCalendarObject(ctx, path, cal); err != nil {
		return "", fmt.Errorf("failed to import todo: %w", err)
	}

	return uid, nil
}

// ImportVCard imports vCard data into the given address book and returns the contact ID.
func (f *Facade) ImportVCard(addressBookPath string, data []byte) (string, error) {
	ctx := context.Background()
	card, err := DecodeVCard(data)
	if err != nil {
		return "", err
	}
	uid, card, err := ensureVCardUID(card)
	if err != nil {
		return "", err
	}
	cardClient, err := f.client.CardDAVClient()
	if err != nil {
		return "", err
	}
	path := ensureTrailingSlash(addressBookPath) + uid + ".vcf"
	if _, err := cardClient.PutAddressObject(ctx, path, card); err != nil {
		return "", fmt.Errorf("failed to import contact: %w", err)
	}
	return uid, nil
}

// ExportICS exports an event as iCalendar data.
func (f *Facade) ExportICS(calendarPath, uid string) ([]byte, error) {
	ev, err := f.GetEvent(calendarPath, uid)
	if err != nil {
		return nil, err
	}

	obj, err := f.client.CalDAVClient().GetCalendarObject(context.Background(), ev.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to get calendar object: %w", err)
	}
	if obj.Data == nil {
		return nil, fmt.Errorf("calendar object has no data")
	}

	var buf bytes.Buffer
	enc := ical.NewEncoder(&buf)
	if err := enc.Encode(obj.Data); err != nil {
		return nil, fmt.Errorf("failed to encode event: %w", err)
	}

	return buf.Bytes(), nil
}

// ExportTodoICS exports a VTODO as iCalendar data.
func (f *Facade) ExportTodoICS(calendarPath, uid string) ([]byte, error) {
	todo, err := f.GetTodo(calendarPath, uid)
	if err != nil {
		return nil, err
	}

	obj, err := f.client.CalDAVClient().GetCalendarObject(context.Background(), todo.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to get calendar object: %w", err)
	}
	if obj.Data == nil {
		return nil, fmt.Errorf("calendar object has no data")
	}

	var buf bytes.Buffer
	enc := ical.NewEncoder(&buf)
	if err := enc.Encode(obj.Data); err != nil {
		return nil, fmt.Errorf("failed to encode todo: %w", err)
	}

	return buf.Bytes(), nil
}

// ExportVCard exports a contact as vCard data.
func (f *Facade) ExportVCard(addressBookPath, idOrPath string) ([]byte, error) {
	contact, err := f.GetContact(addressBookPath, idOrPath)
	if err != nil {
		return nil, err
	}
	cardClient, err := f.client.CardDAVClient()
	if err != nil {
		return nil, err
	}
	obj, err := cardClient.GetAddressObject(context.Background(), contact.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to get address object: %w", err)
	}
	return EncodeVCard(obj.Card)
}

func ensureTrailingSlash(path string) string {
	if !strings.HasSuffix(path, "/") {
		return path + "/"
	}
	return path
}

func pathBase(p string) string {
	if idx := strings.LastIndex(p, "/"); idx >= 0 {
		return p[idx+1:]
	}
	return p
}
