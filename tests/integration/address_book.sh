#!/usr/bin/env bash

scenario_address_book_agent() {
    local book_path

    run_fm address-book list -o json --fields "id,name,path,description"
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    assert_json_query 'map(.name) | index("Contacts") != null' || return 1
    assert_json_query 'map(.id) | index("contacts") != null' || return 1
    assert_json_query 'map(.name) | index("Empty Contacts") != null' || return 1

    run_fm ab list -q
    assert_exit 0 || return 1
    assert_stdout_contains "/dav/addressbooks/" || return 1
    assert_stdout_contains "/contacts/" || return 1

    run_fm address-book list -o jsonl --fields "name,path"
    assert_exit 0 || return 1
    assert_jsonl_stdout || return 1

    run_fm address-book list -o plain --fields "name,path"
    assert_exit 0 || return 1
    assert_stdout_contains "Contacts" || return 1
    assert_stdout_contains "/contacts/" || return 1

    run_fm address-book list --fields "name,bogus"
    assert_exit 1 || return 1
    assert_stderr_contains "unknown field" || return 1

    run_fm address-book create "Dry Address Book" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would create address book" || return 1

    run_fm ab create "Team Contacts"
    assert_exit 0 || return 1
    book_path=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    [[ "$book_path" != "" ]] || {
        echo "created address book path was empty" >&2
        return 1
    }
    assert_stdout_contains "/team-contacts/" || return 1

    run_fm address-book rename "$book_path" "Clients"
    assert_exit 0 || return 1
    assert_stderr_contains "Renamed address book" || return 1

    run_fm address-book list -o json --fields "name,path"
    assert_exit 0 || return 1
    assert_json_query 'map(.name) | index("Clients") != null' || return 1
    assert_json_query 'map(.path) | index("'"$book_path"'") != null' || return 1

    run_fm address-book rename Clients "Client Contacts" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would rename address book" || return 1

    run_fm address-book rename Missing "Nope"
    assert_exit 1 || return 1
    assert_stderr_contains "not found" || return 1

    run_fm_with_stdin "" address-book delete team-contacts
    assert_exit 1 || return 1
    assert_stderr_contains "Delete address book" || return 1
    assert_stderr_contains "confirmation required" || return 1

    run_fm address-book delete team-contacts --force
    assert_exit 0 || return 1

    run_fm address-book create "../Unsafe"
    assert_exit 1 || return 1
    assert_stderr_contains "cannot contain" || return 1

    run_fm address-book rename "../Unsafe" "Safe" --dry-run
    assert_exit 1 || return 1
    assert_stderr_contains "reserved path" || return 1

    run_fm address-book delete "team?x=1" --force
    assert_exit 1 || return 1
    assert_stderr_contains "reserved path" || return 1

    run_fm_env "FASTMAIL_APP_PASSWORD=bad-app-password" -- address-book list
    assert_exit 1 || return 1
    assert_stderr_contains "HTTP 401" || return 1
    assert_stderr_not_contains "bad-app-password" || return 1

    run_fm address-book delete Contacts --force
    assert_exit 0 || return 1
    run_fm address-book delete "Empty Contacts" --force
    assert_exit 0 || return 1
    run_fm address-book list
    assert_exit 0 || return 1
    assert_stdout_empty || return 1
    assert_stderr_contains "No address books found" || return 1
}
