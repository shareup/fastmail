#!/usr/bin/env bash

scenario_identity_agent() {
    run_fm identity list
    assert_exit 0 || return 1
    assert_stdout_contains "$FAKEMAIL_USERNAME" || return 1

    run_fm identity list -o json
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    assert_json_query '.[0].email == "fakemail@example.test"' || return 1

    run_fm identity list --fields "id,name,email,replyTo"
    assert_exit 0 || return 1
    assert_stdout_contains "identity-main" || return 1

    run_fm identity list -q
    assert_exit 0 || return 1
    assert_stdout_contains "identity-main" || return 1
}
