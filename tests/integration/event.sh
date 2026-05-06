#!/usr/bin/env bash

scenario_event_agent() {
    local tmp uid uid2 ics imported export_file recurring recurring_export roundtrip new_id

    tmp="$INTEGRATION_TMP/event"
    mkdir -p "$tmp"

    run_fm event list --after 2026-05-01 --before 2026-05-31 -o json --fields "uid,summary,start,path"
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    assert_json_query 'map(.uid) | index("event-standup") != null' || return 1

    run_fm ev list --limit 1 -q
    assert_exit 0 || return 1
    assert_stdout_contains "event-standup" || return 1

    run_fm event list --calendar Personal --limit 1 -o json
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm event list --after not-a-date
    assert_exit 1 || return 1
    assert_stderr_contains "invalid" || return 1

    run_fm event list --calendar Nonexistent
    assert_exit 1 || return 1
    assert_stderr_contains "not found" || return 1

    run_fm event list --summary definitely-empty
    assert_exit 0 || return 1
    assert_stdout_empty || return 1
    assert_stderr_contains "No events found" || return 1

    run_fm event show event-standup
    assert_exit 0 || return 1
    assert_stdout_contains "Daily standup" || return 1

    run_fm event show event-standup -o json
    assert_exit 0 || return 1
    assert_json_query '.uid == "event-standup" and .summary == "Daily standup"' || return 1

    run_fm event show event-standup -o jsonl
    assert_exit 0 || return 1
    assert_jsonl_stdout || return 1

    run_fm event show nonexistent-uid-xyz
    assert_exit 1 || return 1
    assert_stderr_contains "not found" || return 1

    run_fm event show event-standup --fields "uid,summary,location"
    assert_exit 0 || return 1
    assert_stdout_contains "Video room" || return 1

    run_fm event create --summary "Dry" --start "2026-05-09T10:00:00Z" --end "2026-05-09T11:00:00Z" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would create event" || return 1

    run_fm event create --calendar Personal --summary "Planning" --start "2026-05-09T10:00:00Z" --end "2026-05-09T11:00:00Z" --location "Room 1"
    assert_exit 0 || return 1
    uid=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    [[ "$uid" != "" ]] || {
        echo "created event uid was empty" >&2
        return 1
    }

    run_fm event update "$uid" --calendar Personal --summary "Planning Updated"
    assert_exit 0 || return 1
    run_fm event show "$uid" --calendar Personal --fields "uid,summary"
    assert_exit 0 || return 1
    assert_stdout_contains "Planning Updated" || return 1

    run_fm event update "$uid" --calendar Personal --location "Room 2"
    assert_exit 0 || return 1

    run_fm event update "$uid" --input-json '{"summary":"JSON Updated","location":"Room 3"}' --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would update event" || return 1

    run_fm event update "$uid" --input-json '{"bogus":true}' --dry-run
    assert_exit 1 || return 1
    assert_stderr_contains "unknown" || return 1

    run_fm event update nonexistent-uid --summary Nope
    assert_exit 1 || return 1
    assert_stderr_contains "not found" || return 1

    run_fm event delete "$uid" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would delete event" || return 1

    run_fm event delete "$uid"
    assert_exit 1 || return 1
    assert_stderr_contains "Delete 1 event" || return 1

    run_fm event delete "$uid" --force
    assert_exit 0 || return 1

    run_fm event create --summary "Delete Multi 1" --start "2026-06-01T10:00:00Z" --end "2026-06-01T11:00:00Z"
    assert_exit 0 || return 1
    uid=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    run_fm event create --summary "Delete Multi 2" --start "2026-06-01T12:00:00Z" --end "2026-06-01T13:00:00Z"
    assert_exit 0 || return 1
    uid2=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    run_fm event delete "$uid" "$uid2" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would delete event" || return 1
    run_fm event delete "$uid" "$uid2" --force
    assert_exit 0 || return 1

    run_fm event create --schema
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    run_fm schema event create
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm event create --input-json '{"summary":"JSON Event","start":"2026-07-01T10:00:00Z","end":"2026-07-01T11:00:00Z"}' --dry-run
    assert_exit 0 || return 1
    run_fm event create --input-json '{"bogus":true}' --dry-run
    assert_exit 1 || return 1
    assert_stderr_contains "unknown" || return 1

    run_fm event create --start "2026-07-01T10:00:00Z" --end "2026-07-01T11:00:00Z"
    assert_exit 1 || return 1
    assert_stderr_contains "summary" || return 1
    run_fm event create --summary "Missing time"
    assert_exit 1 || return 1
    assert_stderr_contains "start" || return 1
    run_fm event create --summary "Bad date" --start nope --end "2026-07-01T11:00:00Z"
    assert_exit 1 || return 1
    assert_stderr_contains "invalid" || return 1

    run_fm_with_stdin "Meeting agenda from stdin
" event create --summary "Stdin Description Test" --start "2026-07-10T10:00:00Z" --end "2026-07-10T11:00:00Z" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Stdin Description Test" || return 1

    ics="$tmp/import-event.ics"
    cat >"$ics" <<'ICS'
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Fakemail Test//EN
BEGIN:VEVENT
UID:event-imported
DTSTAMP:20260501T000000Z
DTSTART:20260510T120000Z
DTEND:20260510T130000Z
SUMMARY:Imported Event
END:VEVENT
END:VCALENDAR
ICS
    run_fm event import "$ics" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would import" || return 1

    run_fm event import "$ics" --calendar Personal
    assert_exit 0 || return 1
    imported=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    [[ "$imported" == "event-imported" ]] || {
        echo "unexpected imported id: $imported" >&2
        return 1
    }

    run_fm event export "$imported"
    assert_exit 0 || return 1
    assert_stdout_contains "BEGIN:VCALENDAR" || return 1
    assert_stdout_contains "UID:event-imported" || return 1

    export_file="$tmp/export.ics"
    run_shell "\"$FASTMAIL_BIN\" event export event-imported > \"$export_file\""
    assert_exit 0 || return 1
    assert_file_contains "$export_file" "BEGIN:VCALENDAR" || return 1

    run_fm event export nonexistent-uid
    assert_exit 1 || return 1
    assert_stderr_contains "not found" || return 1

    run_fm event import ../evil.ics
    assert_exit 1 || return 1
    assert_stderr_contains "invalid file path" || return 1

    recurring="$tmp/recurring.ics"
    cat >"$recurring" <<'ICS'
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Fakemail Test//EN
BEGIN:VEVENT
UID:event-recurring
DTSTAMP:20260501T000000Z
DTSTART:20260804T090000Z
DTEND:20260804T093000Z
SUMMARY:Weekly Standup Recurrence Test
RRULE:FREQ=WEEKLY;COUNT=4
END:VEVENT
END:VCALENDAR
ICS
    run_fm event import "$recurring" --calendar Personal
    assert_exit 0 || return 1
    run_fm event show event-recurring -o json
    assert_exit 0 || return 1
    assert_json_query '.recurring == true and (.recurRule | contains("FREQ=WEEKLY"))' || return 1

    recurring_export="$tmp/recurring-export.ics"
    run_shell "\"$FASTMAIL_BIN\" event export event-recurring > \"$recurring_export\""
    assert_exit 0 || return 1
    assert_file_contains "$recurring_export" "RRULE:FREQ=WEEKLY" || return 1

    run_fm event delete event-recurring --force
    assert_exit 0 || return 1
    run_fm event import "$recurring_export" --calendar Personal
    assert_exit 0 || return 1
    new_id=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    run_fm event show "$new_id" -o json
    assert_exit 0 || return 1
    assert_json_query '.recurring == true' || return 1

    run_fm event list --limit 3 --no-header
    assert_exit 0 || return 1
    assert_stdout_not_contains "SUMMARY" || return 1
}
