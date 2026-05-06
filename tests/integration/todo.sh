#!/usr/bin/env bash

scenario_todo_agent() {
    local tmp uid ics bad export_file

    tmp="$INTEGRATION_TMP/todo"
    mkdir -p "$tmp"

    run_fm todo list --calendar Tasks -o json --fields "uid,summary,due,status,percentComplete"
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    assert_json_query 'map(.uid) | index("todo-review") != null' || return 1

    run_fm task list --calendar Tasks -q
    assert_exit 0 || return 1
    assert_stdout_contains "todo-review" || return 1

    run_fm todo list --all -o json
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm todo list --status COMPLETED -o json
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    assert_json_query 'length >= 1' || return 1

    run_fm todo list --due-after "2026-01-01" --due-before "2030-01-01" -o json
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm todo list -o jsonl --fields "uid,summary"
    assert_exit 0 || return 1
    assert_jsonl_stdout || return 1

    run_fm task show todo-review --calendar Tasks -o json
    assert_exit 0 || return 1
    assert_json_query '.summary == "Review launch checklist"' || return 1

    run_fm todo create --summary "Dry Todo" --due "2026-05-12" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would create todo" || return 1

    run_fm todo create --calendar Tasks --summary "Write release notes" --due "2026-05-11T17:00:00Z" --priority 4 --percent-complete 20 --category release
    assert_exit 0 || return 1
    uid=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    [[ "$uid" != "" ]] || {
        echo "created todo uid was empty" >&2
        return 1
    }

    run_fm todo update "$uid" --calendar Tasks --status IN-PROCESS --percent-complete 50
    assert_exit 0 || return 1
    run_fm todo complete "$uid" --calendar Tasks
    assert_exit 0 || return 1
    run_fm todo show "$uid" --calendar Tasks --fields "uid,status,percentComplete"
    assert_exit 0 || return 1
    assert_stdout_contains "COMPLETED" || return 1
    assert_stdout_contains "100" || return 1

    run_fm todo complete "$uid" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would complete todo" || return 1

    run_fm todo delete "$uid"
    assert_exit 1 || return 1
    assert_stderr_contains "Delete 1 todo" || return 1
    run_fm todo delete "$uid" --calendar Tasks --force
    assert_exit 0 || return 1

    run_fm todo create --input-json '{"summary":"JSON Todo","due":"2026-05-12","status":"NEEDS-ACTION","priority":5,"percentComplete":0,"categories":["integration","todo"]}' --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would create todo" || return 1

    run_fm todo update todo-placeholder --input-json '{"summary":"Updated JSON Todo","percentComplete":0}' --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would update todo" || return 1

    run_fm todo create --input-json '{"bogus":true}' --dry-run
    assert_exit 1 || return 1
    assert_stderr_contains "unknown" || return 1

    run_fm todo create --schema
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    run_fm schema task update
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    ics="$tmp/import-todo.ics"
    cat >"$ics" <<'ICS'
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Fakemail Test//EN
BEGIN:VTODO
UID:todo-imported
DTSTAMP:20260501T000000Z
SUMMARY:Imported Todo
DUE:20260512T120000Z
STATUS:NEEDS-ACTION
END:VTODO
END:VCALENDAR
ICS
    run_fm todo import "$ics" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would import" || return 1

    run_fm todo import "$ics" --calendar Tasks
    assert_exit 0 || return 1
    assert_stdout_contains "todo-imported" || return 1
    run_fm todo show todo-imported --calendar Tasks
    assert_exit 0 || return 1
    assert_stdout_contains "Imported Todo" || return 1

    export_file="$tmp/export-todo.ics"
    run_shell "\"$FASTMAIL_BIN\" todo export todo-imported --calendar Tasks > \"$export_file\""
    assert_exit 0 || return 1
    assert_file_contains "$export_file" "BEGIN:VTODO" || return 1

    bad="$tmp/not-todo.ics"
    cat >"$bad" <<'ICS'
BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:not-a-todo
SUMMARY:Not A Todo
END:VEVENT
END:VCALENDAR
ICS
    run_fm todo import "$bad" --dry-run
    assert_exit 1 || return 1
    assert_stderr_contains "VTODO" || return 1

    run_fm todo import ../evil.ics
    assert_exit 1 || return 1
    assert_stderr_contains "invalid file path" || return 1

    run_fm todo list --summary definitely-empty
    assert_exit 0 || return 1
    assert_stdout_empty || return 1
    assert_stderr_contains "No todos found" || return 1
}
