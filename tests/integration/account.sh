#!/usr/bin/env bash

scenario_account_agent() {
    local config subhome

    run_fm_env "FASTMAIL_TOKEN=" "FASTMAIL_USERNAME=" "FASTMAIL_APP_PASSWORD=" -- auth status
    assert_exit 0 || return 1
    assert_stderr_contains "No accounts configured" || return 1

    run_fm_with_stdin "$FAKEMAIL_USERNAME
$FAKEMAIL_TOKEN
initial-app-password
" auth login --account personal
    assert_exit 0 || return 1
    assert_stderr_contains "Logged in as $FAKEMAIL_USERNAME" || return 1

    config="$SCENARIO_HOME/.fastmail/config.toml"
    [[ -f "$config" ]] || {
        echo "missing config file" >&2
        return 1
    }
    [[ "$(stat -f '%Lp' "$config" 2>/dev/null || stat -c '%a' "$config")" == "600" ]] || {
        echo "config permissions were not 600" >&2
        return 1
    }

    run_fm auth status
    assert_exit 0 || return 1
    assert_stdout_contains "* $FAKEMAIL_USERNAME (account: personal) (CalDAV: configured)" || return 1

    run_fm auth default
    assert_exit 0 || return 1
    assert_stdout_contains "$FAKEMAIL_USERNAME (account: personal)" || return 1

    run_fm_with_stdin "other@example.test
other-token

" auth login
    assert_exit 0 || return 1

    run_fm auth default other@example.test
    assert_exit 0 || return 1
    assert_stderr_contains "Default account set to other@example.test" || return 1

    run_fm_with_stdin "updated-app-password
" auth set-app-password
    assert_exit 0 || return 1
    assert_stderr_contains "App password set for other@example.test" || return 1

    chmod 0644 "$config"
    run_fm auth status
    assert_exit 0 || return 1
    assert_stderr_contains "insecure permissions" || return 1

    run_fm auth logout --account other@example.test
    assert_exit 0 || return 1
    assert_stderr_contains "Logged out other@example.test" || return 1

    run_fm_with_stdin "$FAKEMAIL_USERNAME
$FAKEMAIL_TOKEN" auth login --account unterminated
    assert_exit 0 || return 1

    run_fm_env "FASTMAIL_TOKEN=bad-token" -- mailbox list
    assert_exit 1 || return 1
    assert_stderr_contains "authentication failed" || return 1

    run_fm_env "FASTMAIL_TOKEN=bad-token" -- mailbox list --token "$FAKEMAIL_TOKEN" -o json
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    subhome="$INTEGRATION_TMP/token-only-home"
    mkdir -p "$subhome"
    run_fm_env "HOME=$subhome" "FASTMAIL_TOKEN=$FAKEMAIL_TOKEN" "FASTMAIL_USERNAME=" -- mailbox list -o json
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm calendar list --app-password bad-password
    assert_exit 1 || return 1
    assert_stderr_contains "HTTP 401" || return 1

    run_fm_env "FASTMAIL_APP_PASSWORD=bad-password" -- calendar list
    assert_exit 1 || return 1
    assert_stderr_contains "HTTP 401" || return 1

    run_fm_env "FASTMAIL_APP_PASSWORD=bad-password" -- calendar list --app-password "$FAKEMAIL_APP_PASSWORD" -o json
    assert_exit 0 || return 1
    assert_json_stdout || return 1
}
