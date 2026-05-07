#!/usr/bin/env bash

scenario_utility_agent() {
    run_fm --help
    assert_exit 0 || return 1
    assert_stdout_contains "Fastmail" || return 1

    run_fm help email list
    assert_exit 0 || return 1
    assert_stdout_contains "List and filter emails" || return 1

    run_fm schema email create
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm schema event create
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm schema todo update
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm schema contacts create
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm email send --schema
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm version
    assert_exit 0 || return 1

    run_fm completion bash
    assert_exit 0 || return 1
    assert_stdout_contains "fastmail" || return 1

    run_fm contacts --help
    assert_exit 0 || return 1
    assert_stdout_contains "contacts" || return 1

    run_fm contact --help
    assert_exit 0 || return 1
    assert_stdout_contains "contacts" || return 1

    run_fm help contacts show
    assert_exit 0 || return 1
    assert_stdout_contains "Show full details" || return 1

    run_fm_env "FASTMAIL_TOKEN=" "FASTMAIL_USERNAME=" "FASTMAIL_APP_PASSWORD=" -- mailbox list
    assert_exit 1 || return 1
    assert_stderr_contains "no account specified" || return 1

    run_fm_env "FASTMAIL_TOKEN=bad-token" -- mailbox list
    assert_exit 1 || return 1
    assert_stderr_contains "authentication failed" || return 1

    run_fm email list --fields "id,bogus"
    assert_exit 1 || return 1
    assert_stderr_contains "unknown field" || return 1

    run_fm help nope
    assert_exit 2 || return 1
    assert_stderr_contains "unknown command" || return 1

    run_fm schema mailbox list
    assert_exit 1 || return 1
    assert_stderr_contains "does not support --schema" || return 1

    run_fm_env "FASTMAIL_TOKEN=$FAKEMAIL_READ_ONLY_TOKEN" -- email list -o json --limit 1
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm_env "FASTMAIL_TOKEN=$FAKEMAIL_READ_ONLY_TOKEN" -- email send --to someone@example.test --subject "Nope" --body "Blocked"
    assert_exit 1 || return 1
    assert_stderr_contains "accountReadOnly" || return 1

    run_fm_env "FASTMAIL_TOKEN=$FAKEMAIL_NO_SUBMISSION_TOKEN" -- email send --to someone@example.test --subject "Nope" --body "Blocked"
    assert_exit 1 || return 1
    assert_stderr_contains "submission" || return 1
}
