package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/shareup/fastmail/internal/caldav"
	"github.com/spf13/cobra"
)

var todoCmd = &cobra.Command{
	Use:     "todo",
	Aliases: []string{"task"},
	Short:   "Manage todos",
	Long:    `View, create, and manage Fastmail todos via CalDAV VTODO.`,
}

var todoListFields = []string{"uid", "summary", "due", "start", "status", "percentComplete", "priority", "completed", "categories", "location", "allDay", "path"}
var todoShowFields = append(todoListFields, "description", "etag")

type todoInput struct {
	Summary         string   `json:"summary"`
	Description     string   `json:"description,omitempty"`
	Location        string   `json:"location,omitempty"`
	Status          string   `json:"status,omitempty"`
	Start           string   `json:"start,omitempty"`
	Due             string   `json:"due,omitempty"`
	Priority        *int     `json:"priority,omitempty"`
	PercentComplete *int     `json:"percentComplete,omitempty"`
	Categories      []string `json:"categories,omitempty"`
	AllDay          bool     `json:"allDay,omitempty"`
}

type todoPatchInput struct {
	Summary         *string   `json:"summary,omitempty"`
	Description     *string   `json:"description,omitempty"`
	Location        *string   `json:"location,omitempty"`
	Status          *string   `json:"status,omitempty"`
	Start           *string   `json:"start,omitempty"`
	Due             *string   `json:"due,omitempty"`
	Priority        *int      `json:"priority,omitempty"`
	PercentComplete *int      `json:"percentComplete,omitempty"`
	Categories      *[]string `json:"categories,omitempty"`
	AllDay          bool      `json:"allDay,omitempty"`
}

type todoListOptions struct {
	format    OutputFormat
	fields    []string
	quiet     bool
	calendar  string
	all       bool
	status    string
	summary   string
	dueAfter  string
	dueBefore string
	limit     int
}

type todoShowOptions struct {
	format   OutputFormat
	fields   []string
	calendar string
}

type todoCreateOptions struct {
	summary         string
	description     string
	location        string
	status          string
	start           string
	due             string
	priority        *int
	percentComplete *int
	categories      []string
	inputJSON       string
	calendar        string
	dryRun          bool
}

type todoUpdateOptions struct {
	summary         *string
	description     *string
	location        *string
	status          *string
	start           *string
	due             *string
	priority        *int
	percentComplete *int
	categories      *[]string
	inputJSON       string
	calendar        string
	dryRun          bool
}

var todoListCmd = &cobra.Command{
	Use:   "list",
	Short: "List todos",
	Long:  `List Fastmail todos. Defaults to active todos only.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		fieldsStr, _ := cmd.Flags().GetString("fields")
		fields, err := parseFields(fieldsStr, todoListFields)
		if err != nil {
			return err
		}
		calendar, _ := cmd.Flags().GetString("calendar")
		all, _ := cmd.Flags().GetBool("all")
		status, _ := cmd.Flags().GetString("status")
		summary, _ := cmd.Flags().GetString("summary")
		dueAfter, _ := cmd.Flags().GetString("due-after")
		dueBefore, _ := cmd.Flags().GetString("due-before")
		limit, _ := cmd.Flags().GetInt("limit")
		return runTodoList(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), todoListOptions{
			format:    resolveFormat(outputFormat, isStdoutTerminal),
			fields:    fields,
			quiet:     quiet,
			calendar:  calendar,
			all:       all,
			status:    status,
			summary:   summary,
			dueAfter:  dueAfter,
			dueBefore: dueBefore,
			limit:     limit,
		})
	},
}

func runTodoList(client CalDAVClient, out, stderr io.Writer, opts todoListOptions) error {
	filter, err := buildTodoFilter(opts)
	if err != nil {
		return err
	}

	var allTodos []caldav.Todo
	if opts.calendar != "" {
		calPath, err := resolveTodoCalendarPath(client, opts.calendar)
		if err != nil {
			return err
		}
		todos, err := client.ListTodos(calPath, filter)
		if err != nil {
			return fmt.Errorf("failed to list todos: %w", err)
		}
		allTodos = todos
	} else {
		calendars, err := client.GetCalendars()
		if err != nil {
			return fmt.Errorf("failed to list calendars: %w", err)
		}
		for _, cal := range calendars {
			if !calendarSupportsTodo(cal) {
				continue
			}
			todos, err := client.ListTodos(cal.Path, filter)
			if err != nil {
				continue
			}
			allTodos = append(allTodos, todos...)
		}
	}

	filtered := make([]caldav.Todo, 0, len(allTodos))
	for _, todo := range allTodos {
		if !caldav.TodoMatchesFilter(todo, filter) {
			continue
		}
		filtered = append(filtered, todo)
	}
	allTodos = filtered

	sort.SliceStable(allTodos, func(i, j int) bool {
		return todoSortLess(allTodos[i], allTodos[j])
	})

	if opts.limit > 0 && len(allTodos) > opts.limit {
		allTodos = allTodos[:opts.limit]
	}

	if len(allTodos) == 0 {
		fmt.Fprintln(stderr, "No todos found")
		return nil
	}
	if opts.quiet {
		for _, todo := range allTodos {
			fmt.Fprintln(out, todo.UID)
		}
		return nil
	}

	fields := opts.fields
	if fields == nil {
		fields = []string{"uid", "summary", "due", "status", "percentComplete"}
	}
	switch opts.format {
	case FormatJSON:
		return writeTodoJSON(out, allTodos, fields)
	case FormatJSONL:
		return writeTodoJSONL(out, allTodos, fields)
	case FormatTable:
		return writeTodoTable(out, allTodos, fields)
	default:
		return writeTodoPlain(out, allTodos, fields)
	}
}

func buildTodoFilter(opts todoListOptions) (caldav.TodoFilter, error) {
	var filter caldav.TodoFilter
	filter.All = opts.all || opts.status != ""
	filter.Summary = opts.summary
	if opts.status != "" {
		status, err := normalizeTodoStatusInput(opts.status)
		if err != nil {
			return filter, err
		}
		filter.Status = status
	}
	if opts.dueAfter != "" {
		t, _, err := parseTodoDateTime(opts.dueAfter)
		if err != nil {
			return filter, fmt.Errorf("invalid --due-after value: %w", err)
		}
		filter.DueAfter = &t
	}
	if opts.dueBefore != "" {
		t, _, err := parseTodoDateTime(opts.dueBefore)
		if err != nil {
			return filter, fmt.Errorf("invalid --due-before value: %w", err)
		}
		filter.DueBefore = &t
	}
	return filter, nil
}

func todoSortLess(a, b caldav.Todo) bool {
	if a.Due.IsZero() && !b.Due.IsZero() {
		return false
	}
	if !a.Due.IsZero() && b.Due.IsZero() {
		return true
	}
	if !a.Due.IsZero() && !b.Due.IsZero() && !a.Due.Equal(b.Due) {
		return a.Due.Before(b.Due)
	}
	if a.Summary != b.Summary {
		return strings.ToLower(a.Summary) < strings.ToLower(b.Summary)
	}
	return a.UID < b.UID
}

var todoShowCmd = &cobra.Command{
	Use:   "show <uid>",
	Short: "Show todo details",
	Long:  `Show full details of a Fastmail todo.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		fieldsStr, _ := cmd.Flags().GetString("fields")
		calendar, _ := cmd.Flags().GetString("calendar")
		opts := todoShowOptions{format: resolveFormat(outputFormat, isStdoutTerminal), calendar: calendar}
		if fieldsStr != "" {
			fields, err := parseFields(fieldsStr, todoShowFields)
			if err != nil {
				return err
			}
			opts.fields = fields
		}
		return runTodoShow(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
	},
}

func runTodoShow(client CalDAVClient, out, stderr io.Writer, uid string, opts todoShowOptions) error {
	if err := validateTodoUID(uid); err != nil {
		return err
	}
	var calPath string
	if opts.calendar != "" {
		path, err := resolveTodoCalendarPath(client, opts.calendar)
		if err != nil {
			return err
		}
		calPath = path
	}
	todo, err := client.GetTodo(calPath, uid)
	if err != nil {
		return fmt.Errorf("failed to get todo: %w", err)
	}
	if todo == nil {
		return fmt.Errorf("todo %s not found", uid)
	}

	switch opts.format {
	case FormatJSON:
		return writeTodoShowJSON(out, todo, opts.fields)
	case FormatJSONL:
		return writeTodoShowJSONL(out, todo, opts.fields)
	default:
		return writeTodoShowText(out, todo, opts.fields)
	}
}

var todoCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a todo",
	Long:  `Create a new Fastmail todo.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		if schema, _ := cmd.Flags().GetBool("schema"); schema {
			fmt.Fprintln(cmd.OutOrStdout(), todoCreateSchema)
			return nil
		}
		opts := todoCreateOptionsFromFlags(cmd)
		if opts.description == "" && opts.inputJSON == "" && !isStdinTerminal() {
			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				return fmt.Errorf("failed to read description from stdin: %w", err)
			}
			opts.description = strings.TrimRight(string(data), "\n")
		}
		if opts.dryRun {
			return runTodoCreate(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runTodoCreate(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
	},
}

func runTodoCreate(client CalDAVClient, out, stderr io.Writer, opts todoCreateOptions) error {
	data, err := todoDataFromCreateOptions(opts)
	if err != nil {
		return err
	}
	if opts.dryRun {
		fmt.Fprintln(stderr, "Would create todo:")
		fmt.Fprintf(stderr, "  Calendar: %s\n", describeCalendarTarget(opts.calendar))
		fmt.Fprintf(stderr, "  Summary: %s\n", data.Summary)
		if !data.Due.IsZero() {
			fmt.Fprintf(stderr, "  Due: %s\n", formatTodoTime(data.Due, data.DueDateOnly))
		}
		return nil
	}

	calPath, err := todoTargetCalendarPath(client, opts.calendar)
	if err != nil {
		return err
	}
	uid, err := client.CreateTodo(calPath, data)
	if err != nil {
		return fmt.Errorf("failed to create todo: %w", err)
	}
	fmt.Fprintln(out, uid)
	return nil
}

func todoCreateOptionsFromFlags(cmd *cobra.Command) todoCreateOptions {
	summary, _ := cmd.Flags().GetString("summary")
	description, _ := cmd.Flags().GetString("description")
	location, _ := cmd.Flags().GetString("location")
	status, _ := cmd.Flags().GetString("status")
	start, _ := cmd.Flags().GetString("start")
	due, _ := cmd.Flags().GetString("due")
	categories, _ := cmd.Flags().GetStringArray("category")
	inputJSON, _ := cmd.Flags().GetString("input-json")
	calendar, _ := cmd.Flags().GetString("calendar")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	var priority *int
	if cmd.Flags().Changed("priority") {
		v, _ := cmd.Flags().GetInt("priority")
		priority = &v
	}
	var percent *int
	if cmd.Flags().Changed("percent-complete") {
		v, _ := cmd.Flags().GetInt("percent-complete")
		percent = &v
	}
	return todoCreateOptions{
		summary:         summary,
		description:     description,
		location:        location,
		status:          status,
		start:           start,
		due:             due,
		priority:        priority,
		percentComplete: percent,
		categories:      categories,
		inputJSON:       inputJSON,
		calendar:        calendar,
		dryRun:          dryRun,
	}
}

func todoDataFromCreateOptions(opts todoCreateOptions) (caldav.TodoData, error) {
	input := todoInput{
		Summary:         opts.summary,
		Description:     opts.description,
		Location:        opts.location,
		Status:          opts.status,
		Start:           opts.start,
		Due:             opts.due,
		Priority:        opts.priority,
		PercentComplete: opts.percentComplete,
		Categories:      opts.categories,
	}
	if opts.inputJSON != "" {
		decoded, err := decodeTodoJSON(opts.inputJSON)
		if err != nil {
			return caldav.TodoData{}, fmt.Errorf("invalid --input-json: %w", err)
		}
		input = decoded
	}
	return normalizeTodoInput(input, true)
}

var todoUpdateCmd = &cobra.Command{
	Use:   "update <uid>",
	Short: "Update a todo",
	Long:  `Update an existing Fastmail todo. Only specified fields are changed.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		if schema, _ := cmd.Flags().GetBool("schema"); schema {
			fmt.Fprintln(cmd.OutOrStdout(), todoUpdateSchema)
			return nil
		}
		opts := todoUpdateOptionsFromFlags(cmd)
		if opts.dryRun {
			return runTodoUpdate(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runTodoUpdate(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], opts)
	},
}

func runTodoUpdate(client CalDAVClient, out, stderr io.Writer, uid string, opts todoUpdateOptions) error {
	if err := validateTodoUID(uid); err != nil {
		return err
	}
	patch, err := todoPatchFromUpdateOptions(opts)
	if err != nil {
		return err
	}
	if opts.dryRun {
		fmt.Fprintf(stderr, "Would update todo %s\n", uid)
		if opts.calendar != "" {
			fmt.Fprintf(stderr, "  Calendar: %s\n", describeCalendarTarget(opts.calendar))
		}
		return nil
	}
	var calPath string
	if opts.calendar != "" {
		path, err := resolveTodoCalendarPath(client, opts.calendar)
		if err != nil {
			return err
		}
		calPath = path
	}
	if err := client.UpdateTodo(calPath, uid, patch); err != nil {
		return fmt.Errorf("failed to update todo: %w", err)
	}
	if !quiet {
		fmt.Fprintf(stderr, "Updated todo %s\n", uid)
	}
	return nil
}

func todoUpdateOptionsFromFlags(cmd *cobra.Command) todoUpdateOptions {
	opts := todoUpdateOptions{}
	if cmd.Flags().Changed("summary") {
		v, _ := cmd.Flags().GetString("summary")
		opts.summary = &v
	}
	if cmd.Flags().Changed("description") {
		v, _ := cmd.Flags().GetString("description")
		opts.description = &v
	}
	if cmd.Flags().Changed("location") {
		v, _ := cmd.Flags().GetString("location")
		opts.location = &v
	}
	if cmd.Flags().Changed("status") {
		v, _ := cmd.Flags().GetString("status")
		opts.status = &v
	}
	if cmd.Flags().Changed("start") {
		v, _ := cmd.Flags().GetString("start")
		opts.start = &v
	}
	if cmd.Flags().Changed("due") {
		v, _ := cmd.Flags().GetString("due")
		opts.due = &v
	}
	if cmd.Flags().Changed("priority") {
		v, _ := cmd.Flags().GetInt("priority")
		opts.priority = &v
	}
	if cmd.Flags().Changed("percent-complete") {
		v, _ := cmd.Flags().GetInt("percent-complete")
		opts.percentComplete = &v
	}
	if cmd.Flags().Changed("category") {
		v, _ := cmd.Flags().GetStringArray("category")
		opts.categories = &v
	}
	opts.inputJSON, _ = cmd.Flags().GetString("input-json")
	opts.calendar, _ = cmd.Flags().GetString("calendar")
	opts.dryRun, _ = cmd.Flags().GetBool("dry-run")
	return opts
}

func todoPatchFromUpdateOptions(opts todoUpdateOptions) (caldav.TodoPatch, error) {
	if opts.inputJSON != "" {
		decoded, err := decodeTodoPatchJSON(opts.inputJSON)
		if err != nil {
			return caldav.TodoPatch{}, fmt.Errorf("invalid --input-json: %w", err)
		}
		return normalizeTodoPatchInput(decoded)
	}
	patch := caldav.TodoPatch{
		Summary:         opts.summary,
		Description:     opts.description,
		Location:        opts.location,
		Status:          opts.status,
		Priority:        opts.priority,
		PercentComplete: opts.percentComplete,
		Categories:      opts.categories,
	}
	if opts.start != nil {
		t, dateOnly, err := parseTodoDateTime(*opts.start)
		if err != nil {
			return patch, fmt.Errorf("invalid --start: %w", err)
		}
		patch.Start = &t
		patch.StartDateOnly = dateOnly
	}
	if opts.due != nil {
		t, dateOnly, err := parseTodoDateTime(*opts.due)
		if err != nil {
			return patch, fmt.Errorf("invalid --due: %w", err)
		}
		patch.Due = &t
		patch.DueDateOnly = dateOnly
	}
	if patch.Status != nil {
		status, err := normalizeTodoStatusInput(*patch.Status)
		if err != nil {
			return patch, err
		}
		patch.Status = &status
	}
	if patch.Priority != nil && (*patch.Priority < 0 || *patch.Priority > 9) {
		return patch, fmt.Errorf("--priority must be between 0 and 9")
	}
	if patch.PercentComplete != nil && (*patch.PercentComplete < 0 || *patch.PercentComplete > 100) {
		return patch, fmt.Errorf("--percent-complete must be between 0 and 100")
	}
	return patch, nil
}

var todoCompleteCmd = &cobra.Command{
	Use:   "complete <uid...>",
	Short: "Complete todos",
	Long:  `Mark one or more Fastmail todos as completed.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		calendar, _ := cmd.Flags().GetString("calendar")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		now := time.Now().UTC()
		if dryRun {
			return runTodoComplete(nil, cmd.ErrOrStderr(), args, calendar, true, now)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runTodoComplete(client, cmd.ErrOrStderr(), args, calendar, false, now)
	},
}

func runTodoComplete(client CalDAVClient, stderr io.Writer, uids []string, calendar string, dryRun bool, completedAt time.Time) error {
	for _, uid := range uids {
		if err := validateTodoUID(uid); err != nil {
			return err
		}
	}
	if dryRun {
		for _, uid := range uids {
			fmt.Fprintf(stderr, "Would complete todo %s\n", uid)
		}
		if calendar != "" {
			fmt.Fprintf(stderr, "Calendar: %s\n", describeCalendarTarget(calendar))
		}
		return nil
	}
	var calPath string
	if calendar != "" {
		path, err := resolveTodoCalendarPath(client, calendar)
		if err != nil {
			return err
		}
		calPath = path
	}
	for _, uid := range uids {
		if err := client.CompleteTodo(calPath, uid, completedAt); err != nil {
			return fmt.Errorf("failed to complete todo %s: %w", uid, err)
		}
		if !quiet {
			fmt.Fprintf(stderr, "Completed todo %s\n", uid)
		}
	}
	return nil
}

var todoDeleteCmd = &cobra.Command{
	Use:   "delete <uid...>",
	Short: "Delete todos",
	Long:  `Delete one or more Fastmail todos by UID.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		calendar, _ := cmd.Flags().GetString("calendar")
		force, _ := cmd.Flags().GetBool("force")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return runTodoDelete(nil, os.Stdin, cmd.ErrOrStderr(), args, calendar, force, true, isStdinTerminal)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runTodoDelete(client, os.Stdin, cmd.ErrOrStderr(), args, calendar, force, false, isStdinTerminal)
	},
}

func runTodoDelete(client CalDAVClient, stdin io.Reader, stderr io.Writer, uids []string, calendar string, force, dryRun bool, isTerminal func() bool) error {
	for _, uid := range uids {
		if err := validateTodoUID(uid); err != nil {
			return err
		}
	}
	if dryRun {
		for _, uid := range uids {
			fmt.Fprintf(stderr, "Would delete todo %s\n", uid)
		}
		if calendar != "" {
			fmt.Fprintf(stderr, "Calendar: %s\n", describeCalendarTarget(calendar))
		}
		return nil
	}
	var calPath string
	if calendar != "" {
		path, err := resolveTodoCalendarPath(client, calendar)
		if err != nil {
			return err
		}
		calPath = path
	}
	if !force {
		fmt.Fprintf(stderr, "Delete %d todo(s)?\n", len(uids))
		for _, uid := range uids {
			fmt.Fprintf(stderr, "  - %s\n", uid)
		}
		if err := requireConfirmation(stdin, stderr, isTerminal); err != nil {
			return err
		}
	}
	for _, uid := range uids {
		if err := client.DeleteTodo(calPath, uid); err != nil {
			return fmt.Errorf("failed to delete todo %s: %w", uid, err)
		}
		if !quiet {
			fmt.Fprintf(stderr, "Deleted todo %s\n", uid)
		}
	}
	return nil
}

var todoImportCmd = &cobra.Command{
	Use:   "import <file.ics>",
	Short: "Import a todo iCalendar file",
	Long:  `Import a VTODO .ics file into a calendar.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		calendar, _ := cmd.Flags().GetString("calendar")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return runTodoImport(nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], calendar, true)
		}
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		return runTodoImport(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], calendar, false)
	},
}

func runTodoImport(client CalDAVClient, out, stderr io.Writer, file, calendar string, dryRun bool) error {
	if strings.Contains(file, "..") {
		return fmt.Errorf("invalid file path: %q", file)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read %q: %w", file, err)
	}
	cal, err := caldav.DecodeCalendar(data)
	if err != nil {
		return fmt.Errorf("failed to parse %q: %w", file, err)
	}
	if len(caldav.Todos(cal)) == 0 {
		return fmt.Errorf("failed to parse %q: no VTODO found", file)
	}
	if dryRun {
		fmt.Fprintf(stderr, "Would import %s into %s\n", file, describeCalendarTarget(calendar))
		return nil
	}
	calPath, err := todoTargetCalendarPath(client, calendar)
	if err != nil {
		return err
	}
	uid, err := client.ImportTodoICS(calPath, data)
	if err != nil {
		return fmt.Errorf("failed to import %q: %w", file, err)
	}
	if !quiet {
		fmt.Fprintf(stderr, "Imported %s\n", file)
	}
	fmt.Fprintln(out, uid)
	return nil
}

var todoExportCmd = &cobra.Command{
	Use:   "export <uid>",
	Short: "Export a todo as iCalendar",
	Long:  `Export a Fastmail todo as iCalendar (.ics) data to stdout.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		client, err := newCalDAVClient(cmd.ErrOrStderr())
		if err != nil {
			return err
		}
		calendar, _ := cmd.Flags().GetString("calendar")
		return runTodoExport(client, cmd.OutOrStdout(), cmd.ErrOrStderr(), args[0], calendar)
	},
}

func runTodoExport(client CalDAVClient, out, stderr io.Writer, uid, calendar string) error {
	if err := validateTodoUID(uid); err != nil {
		return err
	}
	var calPath string
	if calendar != "" {
		path, err := resolveTodoCalendarPath(client, calendar)
		if err != nil {
			return err
		}
		calPath = path
	}
	data, err := client.ExportTodoICS(calPath, uid)
	if err != nil {
		return fmt.Errorf("failed to export todo: %w", err)
	}
	_, err = out.Write(data)
	return err
}

func decodeTodoJSON(input string) (todoInput, error) {
	var payload todoInput
	dec := json.NewDecoder(strings.NewReader(input))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&payload); err != nil {
		return todoInput{}, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return todoInput{}, fmt.Errorf("unexpected trailing JSON data")
	}
	return payload, nil
}

func decodeTodoPatchJSON(input string) (todoPatchInput, error) {
	var payload todoPatchInput
	dec := json.NewDecoder(strings.NewReader(input))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&payload); err != nil {
		return todoPatchInput{}, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return todoPatchInput{}, fmt.Errorf("unexpected trailing JSON data")
	}
	return payload, nil
}

func normalizeTodoInput(input todoInput, requireSummary bool) (caldav.TodoData, error) {
	if requireSummary && strings.TrimSpace(input.Summary) == "" {
		return caldav.TodoData{}, fmt.Errorf("--summary is required")
	}
	data := caldav.TodoData{
		Summary:         input.Summary,
		Description:     input.Description,
		Location:        input.Location,
		Priority:        input.Priority,
		PercentComplete: input.PercentComplete,
		Categories:      input.Categories,
	}
	if input.Status != "" {
		status, err := normalizeTodoStatusInput(input.Status)
		if err != nil {
			return data, err
		}
		data.Status = status
	}
	if input.Start != "" {
		t, dateOnly, err := parseTodoDateTime(input.Start)
		if err != nil {
			return data, fmt.Errorf("invalid --start: %w", err)
		}
		data.Start = t
		data.StartDateOnly = dateOnly || input.AllDay
	}
	if input.Due != "" {
		t, dateOnly, err := parseTodoDateTime(input.Due)
		if err != nil {
			return data, fmt.Errorf("invalid --due: %w", err)
		}
		data.Due = t
		data.DueDateOnly = dateOnly || input.AllDay
	}
	if data.Priority != nil && (*data.Priority < 0 || *data.Priority > 9) {
		return data, fmt.Errorf("--priority must be between 0 and 9")
	}
	if data.PercentComplete != nil && (*data.PercentComplete < 0 || *data.PercentComplete > 100) {
		return data, fmt.Errorf("--percent-complete must be between 0 and 100")
	}
	return data, nil
}

func normalizeTodoPatchInput(input todoPatchInput) (caldav.TodoPatch, error) {
	patch := caldav.TodoPatch{
		Summary:         input.Summary,
		Description:     input.Description,
		Location:        input.Location,
		Priority:        input.Priority,
		PercentComplete: input.PercentComplete,
		Categories:      input.Categories,
	}
	if input.Status != nil {
		status, err := normalizeTodoStatusInput(*input.Status)
		if err != nil {
			return patch, err
		}
		patch.Status = &status
	}
	if input.Start != nil {
		t, dateOnly, err := parseTodoDateTime(*input.Start)
		if err != nil {
			return patch, fmt.Errorf("invalid --start: %w", err)
		}
		patch.Start = &t
		patch.StartDateOnly = dateOnly || input.AllDay
	}
	if input.Due != nil {
		t, dateOnly, err := parseTodoDateTime(*input.Due)
		if err != nil {
			return patch, fmt.Errorf("invalid --due: %w", err)
		}
		patch.Due = &t
		patch.DueDateOnly = dateOnly || input.AllDay
	}
	if patch.Priority != nil && (*patch.Priority < 0 || *patch.Priority > 9) {
		return patch, fmt.Errorf("--priority must be between 0 and 9")
	}
	if patch.PercentComplete != nil && (*patch.PercentComplete < 0 || *patch.PercentComplete > 100) {
		return patch, fmt.Errorf("--percent-complete must be between 0 and 100")
	}
	return patch, nil
}

func parseTodoDateTime(s string) (time.Time, bool, error) {
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, true, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, false, nil
	}
	if t, err := time.Parse("2006-01-02T15:04:05", s); err == nil {
		return t, false, nil
	}
	return time.Time{}, false, fmt.Errorf("cannot parse %q (expected YYYY-MM-DD, YYYY-MM-DDThh:mm:ss, or RFC3339)", s)
}

func normalizeTodoStatusInput(status string) (string, error) {
	status = strings.ToUpper(strings.TrimSpace(status))
	switch status {
	case "", "NEEDS-ACTION", "IN-PROCESS", "COMPLETED", "CANCELLED":
		return status, nil
	default:
		return "", fmt.Errorf("invalid status %q (expected NEEDS-ACTION, IN-PROCESS, COMPLETED, or CANCELLED)", status)
	}
}

func todoTargetCalendarPath(client CalDAVClient, calendar string) (string, error) {
	if calendar != "" {
		return resolveTodoCalendarPath(client, calendar)
	}
	return defaultTodoCalendarPath(client)
}

func resolveTodoCalendarPath(client CalDAVClient, nameOrPath string) (string, error) {
	calendars, err := client.GetCalendars()
	if err != nil {
		return "", fmt.Errorf("failed to list calendars: %w", err)
	}

	nameOrPathLower := strings.ToLower(strings.TrimSpace(nameOrPath))
	for _, cal := range calendars {
		if cal.Path == nameOrPath || strings.ToLower(strings.TrimSpace(cal.Name)) == nameOrPathLower {
			if !calendarSupportsTodo(cal) {
				return "", fmt.Errorf("calendar %q does not support todos (supported components: %s)", nameOrPath, strings.Join(cal.SupportedComponents, ", "))
			}
			return cal.Path, nil
		}
	}

	names := make([]string, len(calendars))
	for i, cal := range calendars {
		names[i] = cal.Name
	}
	return "", fmt.Errorf("calendar %q not found (available: %s)", nameOrPath, strings.Join(names, ", "))
}

func defaultTodoCalendarPath(client CalDAVClient) (string, error) {
	calendars, err := client.GetCalendars()
	if err != nil {
		return "", fmt.Errorf("failed to list calendars: %w", err)
	}
	if len(calendars) == 0 {
		return "", fmt.Errorf("no calendars found")
	}
	candidates := make([]caldav.Calendar, 0, len(calendars))
	for _, cal := range calendars {
		if calendarSupportsTodo(cal) {
			candidates = append(candidates, cal)
		}
	}
	if len(candidates) == 0 {
		return "", fmt.Errorf("no calendars support todos")
	}
	for _, cal := range candidates {
		lower := strings.ToLower(cal.Name)
		if lower == "personal" || lower == "default" {
			return cal.Path, nil
		}
	}
	return candidates[0].Path, nil
}

func calendarSupportsTodo(cal caldav.Calendar) bool {
	if len(cal.SupportedComponents) == 0 {
		return true
	}
	for _, comp := range cal.SupportedComponents {
		if strings.EqualFold(comp, "VTODO") {
			return true
		}
	}
	return false
}

func validateTodoUID(uid string) error {
	if strings.TrimSpace(uid) == "" {
		return fmt.Errorf("todo UID cannot be empty")
	}
	if strings.Contains(uid, "..") || strings.ContainsAny(uid, `/\%?#`) {
		return fmt.Errorf("todo UID %q contains reserved path characters", uid)
	}
	if strings.IndexFunc(uid, func(r rune) bool { return unicode.IsControl(r) }) >= 0 {
		return fmt.Errorf("todo UID %q contains control characters", uid)
	}
	return nil
}

func todoFieldValue(todo caldav.Todo, field string) interface{} {
	switch field {
	case "uid":
		return todo.UID
	case "summary":
		return todo.Summary
	case "due":
		return formatTodoTime(todo.Due, todo.DueDateOnly)
	case "start":
		return formatTodoTime(todo.Start, todo.StartDateOnly)
	case "status":
		return todo.Status
	case "percentComplete":
		return todo.PercentComplete
	case "priority":
		return todo.Priority
	case "completed":
		return formatTodoTime(todo.Completed, false)
	case "categories":
		return todo.Categories
	case "location":
		return todo.Location
	case "allDay":
		return todo.StartDateOnly || todo.DueDateOnly
	case "path":
		return todo.Path
	case "description":
		return todo.Description
	case "etag":
		return todo.ETag
	default:
		return ""
	}
}

func formatTodoTime(t time.Time, dateOnly bool) string {
	if t.IsZero() {
		return ""
	}
	if dateOnly {
		return t.Format("2006-01-02")
	}
	return t.Format(time.RFC3339)
}

func writeTodoPlain(out io.Writer, todos []caldav.Todo, fields []string) error {
	var rows [][]string
	for _, todo := range todos {
		var row []string
		for _, f := range fields {
			row = append(row, outputValueString(todoFieldValue(todo, f)))
		}
		rows = append(rows, row)
	}
	return writePlain(out, rows)
}

func writeTodoTable(out io.Writer, todos []caldav.Todo, fields []string) error {
	var rows [][]string
	for _, todo := range todos {
		var row []string
		for _, f := range fields {
			row = append(row, outputValueString(todoFieldValue(todo, f)))
		}
		rows = append(rows, row)
	}
	return writeTable(out, fields, rows)
}

func writeTodoJSON(out io.Writer, todos []caldav.Todo, fields []string) error {
	result := make([]map[string]interface{}, 0, len(todos))
	for _, todo := range todos {
		obj := make(map[string]interface{})
		for _, f := range fields {
			obj[f] = todoFieldValue(todo, f)
		}
		result = append(result, obj)
	}
	return writeJSON(out, result)
}

func writeTodoJSONL(out io.Writer, todos []caldav.Todo, fields []string) error {
	items := make([]map[string]interface{}, 0, len(todos))
	for _, todo := range todos {
		obj := make(map[string]interface{})
		for _, f := range fields {
			obj[f] = todoFieldValue(todo, f)
		}
		items = append(items, obj)
	}
	return writeJSONL(out, items)
}

func writeTodoShowText(out io.Writer, todo *caldav.Todo, fields []string) error {
	if fields != nil {
		for _, f := range fields {
			v := todoFieldValue(*todo, f)
			fmt.Fprintf(out, "%s: %s\n", f, outputValueString(v))
		}
		return nil
	}
	fmt.Fprintf(out, "UID: %s\n", todo.UID)
	fmt.Fprintf(out, "Summary: %s\n", todo.Summary)
	if !todo.Due.IsZero() {
		fmt.Fprintf(out, "Due: %s\n", formatTodoTime(todo.Due, todo.DueDateOnly))
	}
	if !todo.Start.IsZero() {
		fmt.Fprintf(out, "Start: %s\n", formatTodoTime(todo.Start, todo.StartDateOnly))
	}
	if todo.Status != "" {
		fmt.Fprintf(out, "Status: %s\n", todo.Status)
	}
	if todo.PercentComplete != 0 {
		fmt.Fprintf(out, "Percent complete: %d\n", todo.PercentComplete)
	}
	if todo.Priority != 0 {
		fmt.Fprintf(out, "Priority: %d\n", todo.Priority)
	}
	if !todo.Completed.IsZero() {
		fmt.Fprintf(out, "Completed: %s\n", formatTodoTime(todo.Completed, false))
	}
	if len(todo.Categories) > 0 {
		fmt.Fprintf(out, "Categories: %s\n", strings.Join(todo.Categories, ", "))
	}
	if todo.Location != "" {
		fmt.Fprintf(out, "Location: %s\n", todo.Location)
	}
	if todo.Description != "" {
		fmt.Fprintln(out)
		fmt.Fprintln(out, todo.Description)
	}
	return nil
}

func writeTodoShowJSON(out io.Writer, todo *caldav.Todo, fields []string) error {
	if fields == nil {
		fields = todoShowFields
	}
	obj := make(map[string]interface{})
	for _, f := range fields {
		obj[f] = todoFieldValue(*todo, f)
	}
	return writeJSON(out, obj)
}

func writeTodoShowJSONL(out io.Writer, todo *caldav.Todo, fields []string) error {
	if fields == nil {
		fields = todoShowFields
	}
	obj := make(map[string]interface{})
	for _, f := range fields {
		obj[f] = todoFieldValue(*todo, f)
	}
	return writeJSONLine(out, obj)
}

var todoCreateSchema = `{
  "type": "object",
  "properties": {
    "summary": {"type": "string", "description": "Todo title"},
    "description": {"type": "string", "description": "Todo description"},
    "location": {"type": "string", "description": "Todo location"},
    "status": {"type": "string", "enum": ["NEEDS-ACTION", "IN-PROCESS", "COMPLETED", "CANCELLED"]},
    "start": {"type": "string", "description": "Start date/time (RFC3339, YYYY-MM-DDThh:mm:ss, or YYYY-MM-DD)"},
    "due": {"type": "string", "description": "Due date/time (RFC3339, YYYY-MM-DDThh:mm:ss, or YYYY-MM-DD)"},
    "priority": {"type": "integer", "minimum": 0, "maximum": 9},
    "percentComplete": {"type": "integer", "minimum": 0, "maximum": 100},
    "categories": {"type": "array", "items": {"type": "string"}},
    "allDay": {"type": "boolean", "description": "Encode start/due as DATE values"}
  },
  "required": ["summary"]
}`

var todoUpdateSchema = `{
  "type": "object",
  "description": "Partial update — only specified fields are changed",
  "properties": {
    "summary": {"type": "string", "description": "Todo title"},
    "description": {"type": "string", "description": "Todo description"},
    "location": {"type": "string", "description": "Todo location"},
    "status": {"type": "string", "enum": ["NEEDS-ACTION", "IN-PROCESS", "COMPLETED", "CANCELLED"]},
    "start": {"type": "string", "description": "Start date/time (RFC3339, YYYY-MM-DDThh:mm:ss, or YYYY-MM-DD)"},
    "due": {"type": "string", "description": "Due date/time (RFC3339, YYYY-MM-DDThh:mm:ss, or YYYY-MM-DD)"},
    "priority": {"type": "integer", "minimum": 0, "maximum": 9},
    "percentComplete": {"type": "integer", "minimum": 0, "maximum": 100},
    "categories": {"type": "array", "items": {"type": "string"}},
    "allDay": {"type": "boolean", "description": "Encode start/due as DATE values"}
  }
}`

func init() {
	rootCmd.AddCommand(todoCmd)

	todoListCmd.Flags().String("calendar", "", "filter by calendar name or path")
	todoListCmd.Flags().Bool("all", false, "include completed and cancelled todos")
	todoListCmd.Flags().String("status", "", "filter by status (NEEDS-ACTION, IN-PROCESS, COMPLETED, CANCELLED)")
	todoListCmd.Flags().String("summary", "", "filter by summary (substring match)")
	todoListCmd.Flags().String("due-after", "", "show todos due after date (YYYY-MM-DD or RFC3339)")
	todoListCmd.Flags().String("due-before", "", "show todos due before date (YYYY-MM-DD or RFC3339)")
	todoListCmd.Flags().Int("limit", 0, "maximum number of results")
	todoListCmd.Flags().StringP("fields", "f", "", "comma-separated list of fields (available: "+strings.Join(todoListFields, ", ")+")")
	todoCmd.AddCommand(todoListCmd)

	todoShowCmd.Flags().String("calendar", "", "calendar name or path (narrows search)")
	todoShowCmd.Flags().StringP("fields", "f", "", "comma-separated list of fields (available: "+strings.Join(todoShowFields, ", ")+")")
	todoCmd.AddCommand(todoShowCmd)

	todoCreateCmd.Flags().String("summary", "", "todo summary/title (required)")
	todoCreateCmd.Flags().String("description", "", "todo description")
	todoCreateCmd.Flags().String("location", "", "todo location")
	todoCreateCmd.Flags().String("status", "", "todo status (NEEDS-ACTION, IN-PROCESS, COMPLETED, CANCELLED)")
	todoCreateCmd.Flags().String("start", "", "start date/time (YYYY-MM-DD or ISO 8601)")
	todoCreateCmd.Flags().String("due", "", "due date/time (YYYY-MM-DD or ISO 8601)")
	todoCreateCmd.Flags().Int("priority", 0, "todo priority (0-9)")
	todoCreateCmd.Flags().Int("percent-complete", 0, "completion percentage (0-100)")
	todoCreateCmd.Flags().StringArray("category", nil, "todo category (repeatable)")
	todoCreateCmd.Flags().String("calendar", "", "target calendar name or path")
	todoCreateCmd.Flags().String("input-json", "", "full todo as JSON")
	todoCreateCmd.Flags().Bool("schema", false, "print JSON schema and exit")
	todoCreateCmd.Flags().Bool("dry-run", false, "show what would be created without executing")
	todoCmd.AddCommand(todoCreateCmd)

	todoUpdateCmd.Flags().String("summary", "", "todo summary/title")
	todoUpdateCmd.Flags().String("description", "", "todo description")
	todoUpdateCmd.Flags().String("location", "", "todo location")
	todoUpdateCmd.Flags().String("status", "", "todo status (NEEDS-ACTION, IN-PROCESS, COMPLETED, CANCELLED)")
	todoUpdateCmd.Flags().String("start", "", "start date/time (YYYY-MM-DD or ISO 8601)")
	todoUpdateCmd.Flags().String("due", "", "due date/time (YYYY-MM-DD or ISO 8601)")
	todoUpdateCmd.Flags().Int("priority", 0, "todo priority (0-9)")
	todoUpdateCmd.Flags().Int("percent-complete", 0, "completion percentage (0-100)")
	todoUpdateCmd.Flags().StringArray("category", nil, "todo category (repeatable)")
	todoUpdateCmd.Flags().String("calendar", "", "calendar name or path")
	todoUpdateCmd.Flags().String("input-json", "", "partial todo update as JSON")
	todoUpdateCmd.Flags().Bool("schema", false, "print JSON schema and exit")
	todoUpdateCmd.Flags().Bool("dry-run", false, "show what would be changed without executing")
	todoCmd.AddCommand(todoUpdateCmd)

	todoCompleteCmd.Flags().String("calendar", "", "calendar name or path")
	todoCompleteCmd.Flags().Bool("dry-run", false, "show what would be completed without executing")
	todoCmd.AddCommand(todoCompleteCmd)

	todoDeleteCmd.Flags().String("calendar", "", "calendar name or path")
	todoDeleteCmd.Flags().BoolP("force", "f", false, "skip confirmation prompt")
	todoDeleteCmd.Flags().Bool("dry-run", false, "show what would be deleted without executing")
	todoCmd.AddCommand(todoDeleteCmd)

	todoImportCmd.Flags().String("calendar", "", "target calendar name or path")
	todoImportCmd.Flags().Bool("dry-run", false, "show what would be done without executing")
	todoCmd.AddCommand(todoImportCmd)

	todoExportCmd.Flags().String("calendar", "", "calendar name or path")
	todoCmd.AddCommand(todoExportCmd)
}
