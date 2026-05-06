#!/usr/bin/env bash

scenario_mailbox_agent() {
    local mbid renamed

    run_fm mailbox list -o json --fields "id,name,role,total,unread"
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    assert_json_query 'map(.name) | index("Inbox") != null' || return 1

    run_fm folder list -q
    assert_exit 0 || return 1
    assert_stdout_contains "mb-inbox" || return 1

    run_fm mailbox list -o jsonl
    assert_exit 0 || return 1
    assert_jsonl_stdout || return 1

    run_fm mailbox list -o plain --fields "id,name"
    assert_exit 0 || return 1
    assert_stdout_contains $'mb-inbox\tInbox' || return 1

    run_fm mailbox list --fields "id, name, role"
    assert_exit 0 || return 1
    assert_stdout_contains "Inbox" || return 1

    run_fm mailbox list --fields "id,bogus"
    assert_exit 1 || return 1
    assert_stderr_contains "unknown field" || return 1

    run_fm mailbox create "Test-Integration-Suite" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would create mailbox" || return 1

    run_fm mailbox create "Test-Integration-Suite"
    assert_exit 0 || return 1
    mbid=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    [[ "$mbid" == mb-custom-* ]] || {
        echo "unexpected mailbox id: $mbid" >&2
        return 1
    }

    run_fm mailbox rename "$mbid" "Test-Renamed-ByID"
    assert_exit 0 || return 1
    assert_stderr_contains "Renamed mailbox" || return 1

    run_fm mailbox list -o json
    assert_exit 0 || return 1
    assert_json_query 'map(.name) | index("Test-Renamed-ByID") != null' || return 1

    run_fm mailbox create "Test-Rename-Source"
    assert_exit 0 || return 1
    renamed=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')

    run_fm mailbox rename "Test-Rename-Source" "Test-Rename-Target"
    assert_exit 0 || return 1
    assert_stderr_contains "Test-Rename-Target" || return 1

    run_fm mailbox rename INBOX "New Inbox Name" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would rename mailbox" || return 1

    run_fm mailbox rename "Nonexistent-XYZ" "New Name"
    assert_exit 1 || return 1
    assert_stderr_contains "not found" || return 1

    run_fm mailbox delete "$renamed" --force
    assert_exit 0 || return 1

    run_fm mailbox delete "$mbid"
    assert_exit 1 || return 1
    assert_stderr_contains "Delete mailbox" || return 1

    run_fm mailbox delete "$mbid" --force
    assert_exit 0 || return 1
    assert_stderr_contains "Deleted mailbox" || return 1
}
