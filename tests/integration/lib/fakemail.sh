#!/usr/bin/env bash

FAKEMAIL_TOKEN="fakemail-token"
FAKEMAIL_READ_ONLY_TOKEN="fakemail-read-only-token"
FAKEMAIL_NO_SUBMISSION_TOKEN="fakemail-no-submission-token"
FAKEMAIL_USERNAME="fakemail@example.test"
FAKEMAIL_APP_PASSWORD="fakemail-app-password"

prepare_integration_runtime() {
    INTEGRATION_TMP=$(mktemp -d "${TMPDIR:-/tmp}/fastmail-integration.XXXXXX")
    trap cleanup_integration_runtime EXIT

    if [[ "$TRANSCRIPT" != "" ]]; then
        rm -f "$TRANSCRIPT"
    fi

    build_fastmail
    start_fakemail
}

cleanup_integration_runtime() {
    if [[ "$FAKEMAIL_PID" != "" ]]; then
        kill "$FAKEMAIL_PID" >/dev/null 2>&1 || true
        wait "$FAKEMAIL_PID" >/dev/null 2>&1 || true
    fi
    if [[ "$INTEGRATION_TMP" != "" && "${INTEGRATION_KEEP_TMP:-0}" != "1" ]]; then
        rm -rf "$INTEGRATION_TMP"
    fi
}

build_fastmail() {
    FASTMAIL_BIN="$INTEGRATION_TMP/fastmail"
    log_line "Building fastmail CLI..."
    run_cmd "go build -o $FASTMAIL_BIN ." go build -o "$FASTMAIL_BIN" .
    assert_exit 0
}

start_fakemail() {
    local stdout_file stderr_file deadline
    stdout_file="$INTEGRATION_TMP/fakemail.stdout"
    stderr_file="$INTEGRATION_TMP/fakemail.stderr"

    log_line "Starting Fakemail..."
    (
        cd "$ROOT/tests/fakemail"
        MIX_ENV=test FAKEMAIL_PORT=0 mix run --no-halt
    ) >"$stdout_file" 2>"$stderr_file" &
    FAKEMAIL_PID=$!

    deadline=$((SECONDS + 15))
    while [[ "$SECONDS" -lt "$deadline" ]]; do
        if grep -q '^FAKEMAIL_URL=' "$stdout_file" 2>/dev/null; then
            FAKEMAIL_URL=$(grep '^FAKEMAIL_URL=' "$stdout_file" | tail -1 | cut -d= -f2-)
            log_line "Fakemail listening at $FAKEMAIL_URL"
            return 0
        fi
        if ! kill -0 "$FAKEMAIL_PID" >/dev/null 2>&1; then
            echo "Fakemail exited before printing FAKEMAIL_URL" >&2
            cat "$stdout_file" >&2 || true
            cat "$stderr_file" >&2 || true
            return 1
        fi
        sleep 0.1
    done

    echo "Timed out waiting for Fakemail URL" >&2
    cat "$stdout_file" >&2 || true
    cat "$stderr_file" >&2 || true
    return 1
}

reset_fakemail() {
    curl -fsS -X POST "$FAKEMAIL_URL/fakemail/reset" >/dev/null
}

integration_env() {
    env \
        HOME="$SCENARIO_HOME" \
        FASTMAIL_TOKEN="$FAKEMAIL_TOKEN" \
        FASTMAIL_USERNAME="$FAKEMAIL_USERNAME" \
        FASTMAIL_APP_PASSWORD="$FAKEMAIL_APP_PASSWORD" \
        FASTMAIL_TEST_MODE=1 \
        FASTMAIL_TEST_JMAP_SESSION_URL="$FAKEMAIL_URL/jmap/session" \
        FASTMAIL_TEST_CALDAV_URL="$FAKEMAIL_URL" \
        FM="$FASTMAIL_BIN" \
        "$@"
}
