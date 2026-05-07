#!/usr/bin/env bash

assert_exit() {
    local want="$1"
    if [[ "$RUN_EXIT" == "$want" ]]; then
        return 0
    fi
    echo "assertion failed: exit code $RUN_EXIT, want $want" >&2
    return 1
}

assert_stdout_contains() {
    local needle="$1"
    if grep -Fq -- "$needle" "$RUN_STDOUT_FILE"; then
        return 0
    fi
    echo "assertion failed: stdout did not contain '$needle'" >&2
    return 1
}

assert_stdout_not_contains() {
    local needle="$1"
    if ! grep -Fq -- "$needle" "$RUN_STDOUT_FILE"; then
        return 0
    fi
    echo "assertion failed: stdout unexpectedly contained '$needle'" >&2
    return 1
}

assert_stderr_contains() {
    local needle="$1"
    if grep -Fq -- "$needle" "$RUN_STDERR_FILE"; then
        return 0
    fi
    echo "assertion failed: stderr did not contain '$needle'" >&2
    return 1
}

assert_stderr_not_contains() {
    local needle="$1"
    if ! grep -Fq -- "$needle" "$RUN_STDERR_FILE"; then
        return 0
    fi
    echo "assertion failed: stderr unexpectedly contained '$needle'" >&2
    return 1
}

assert_stdout_empty() {
    if [[ ! -s "$RUN_STDOUT_FILE" ]]; then
        return 0
    fi
    echo "assertion failed: stdout was not empty" >&2
    return 1
}

assert_stderr_empty() {
    if [[ ! -s "$RUN_STDERR_FILE" ]]; then
        return 0
    fi
    echo "assertion failed: stderr was not empty" >&2
    return 1
}

assert_json_stdout() {
    if jq -e . "$RUN_STDOUT_FILE" >/dev/null; then
        return 0
    fi
    echo "assertion failed: stdout was not valid JSON" >&2
    return 1
}

assert_json_query() {
    local query="$1"
    if jq -e "$query" "$RUN_STDOUT_FILE" >/dev/null; then
        return 0
    fi
    echo "assertion failed: jq query was false: $query" >&2
    return 1
}

assert_jsonl_stdout() {
    local line
    if [[ ! -s "$RUN_STDOUT_FILE" ]]; then
        echo "assertion failed: JSONL stdout was empty" >&2
        return 1
    fi
    while IFS= read -r line; do
        if ! printf "%s\n" "$line" | jq -e . >/dev/null; then
            echo "assertion failed: invalid JSONL line: $line" >&2
            return 1
        fi
    done <"$RUN_STDOUT_FILE"
}

assert_file_exists() {
    local path="$1"
    if [[ -f "$path" ]]; then
        return 0
    fi
    echo "assertion failed: file does not exist: $path" >&2
    return 1
}

assert_file_contains() {
    local path="$1"
    local needle="$2"
    if [[ -f "$path" ]] && grep -Fq -- "$needle" "$path"; then
        return 0
    fi
    echo "assertion failed: file '$path' did not contain '$needle'" >&2
    return 1
}

assert_line_count_at_most() {
    local max="$1"
    local count
    count=$(grep -c '^' "$RUN_STDOUT_FILE" || true)
    if [[ "$count" -le "$max" ]]; then
        return 0
    fi
    echo "assertion failed: stdout had $count lines, want at most $max" >&2
    return 1
}
