#!/usr/bin/env bash

if [[ "${FASTMAIL_INTEGRATION_HARNESS_LOADED:-0}" == "1" ]]; then
    return 0
fi
FASTMAIL_INTEGRATION_HARNESS_LOADED=1

CASE_MODES=()
CASE_GROUPS=()
CASE_IDS=()
CASE_FUNCS=()
CASE_DOCS=()
CASE_INTENTS=()

RUN_EXIT=0
RUN_STDOUT=""
RUN_STDERR=""
RUN_STDOUT_FILE=""
RUN_STDERR_FILE=""

KEEP_GOING=0
TRANSCRIPT=""
INTEGRATION_TMP=""
FASTMAIL_BIN=""
FAKEMAIL_PID=""
FAKEMAIL_URL=""
SCENARIO_HOME=""

register_case() {
    local mode="$1"
    local group="$2"
    local id="$3"
    local func="$4"
    local doc="$5"
    local intent="$6"

    CASE_MODES+=("$mode")
    CASE_GROUPS+=("$group")
    CASE_IDS+=("$id")
    CASE_FUNCS+=("$func")
    CASE_DOCS+=("$doc")
    CASE_INTENTS+=("$intent")
}

integration_main() {
    load_integration_files

    if [[ "${1-}" == "" || "${1-}" == "-h" || "${1-}" == "--help" || "${1-}" == "help" ]]; then
        usage
        return 0
    fi

    local command="$1"
    shift || true

    case "$command" in
        list)
            list_cases "${1-all}"
            ;;
        agent | human)
            local target="${1-all}"
            shift || true
            parse_run_options "$@"
            verify_catalog_coverage
            prepare_integration_runtime
            run_cases "$command" "$target"
            ;;
        *)
            echo "fastmail integration: unknown command '$command'" >&2
            usage >&2
            return 2
            ;;
    esac
}

usage() {
    cat <<'USAGE'
Usage:
  bin/integration.sh list [all|group|scenario-id]
  bin/integration.sh agent [all|group|scenario-id] [--keep-going] [--transcript path]
  bin/integration.sh human [all|group|scenario-id] [--keep-going] [--transcript path]

Examples:
  bin/integration.sh agent all
  bin/integration.sh agent email
  bin/integration.sh human tty
  bin/integration.sh list
USAGE
}

load_integration_files() {
    # shellcheck source=./assertions.sh
    source "$INTEGRATION_ROOT/lib/assertions.sh"
    # shellcheck source=./fakemail.sh
    source "$INTEGRATION_ROOT/lib/fakemail.sh"

    local file
    for file in "$INTEGRATION_ROOT"/*.sh; do
        # shellcheck source=/dev/null
        source "$file"
    done

    register_documented_integration_cases
}

parse_run_options() {
    while [[ $# -gt 0 ]]; do
        case "$1" in
            --keep-going)
                KEEP_GOING=1
                ;;
            --transcript)
                if [[ $# -lt 2 ]]; then
                    echo "--transcript requires a path" >&2
                    return 2
                fi
                TRANSCRIPT="$2"
                shift
                ;;
            *)
                echo "unknown integration option '$1'" >&2
                return 2
                ;;
        esac
        shift
    done
}

list_cases() {
    local target="$1"
    printf "%-18s %-10s %-48s %s\n" "MODE" "GROUP" "ID" "DOC"
    printf "%-18s %-10s %-48s %s\n" "----" "-----" "--" "---"

    local i
    for ((i = 0; i < ${#CASE_IDS[@]}; i++)); do
        if case_matches_target "$i" "$target"; then
            printf "%-18s %-10s %-48s %s\n" \
                "${CASE_MODES[$i]}" "${CASE_GROUPS[$i]}" "${CASE_IDS[$i]}" "${CASE_DOCS[$i]}"
        fi
    done
}

run_cases() {
    local mode="$1"
    local target="$2"
    local total=0
    local case_total=0
    local passed=0
    local failed=0
    local skipped=0
    RUN_FUNCS=()
    RUN_NAMES=()
    local i

    for ((i = 0; i < ${#CASE_IDS[@]}; i++)); do
        if [[ "${CASE_MODES[$i]}" == "$mode" ]] && case_matches_target "$i" "$target"; then
            case_total=$((case_total + 1))
            add_unique_func "${CASE_FUNCS[$i]}" "${CASE_GROUPS[$i]}"
        fi
    done

    if [[ ${#RUN_FUNCS[@]} -eq 0 ]]; then
        echo "No $mode integration scenarios matched '$target'."
        return 1
    fi

    local idx
    for ((idx = 0; idx < ${#RUN_FUNCS[@]}; idx++)); do
        local func="${RUN_FUNCS[$idx]}"
        local name="${RUN_NAMES[$idx]}"

        total=$((total + 1))
        start_scenario "$name"
        log_case_ids_for_func "$mode" "$target" "$func"
        if "$func"; then
            passed=$((passed + 1))
            log_line "PASS $name"
        else
            failed=$((failed + 1))
            log_line "FAIL $name"
            if [[ "$KEEP_GOING" != "1" ]]; then
                break
            fi
        fi
    done

    local blocked_count
    blocked_count=$(count_blocked "$target")
    skipped=$blocked_count

    echo
    echo "Integration summary: $passed passed, $failed failed, $skipped blocked-fakemail, $total executable groups run, $case_total scenario IDs covered"
    if [[ "$failed" -gt 0 ]]; then
        return 1
    fi
}

RUN_FUNCS=()
RUN_NAMES=()

add_unique_func() {
    local func="$1"
    local name="$2"
    local existing

    for existing in "${RUN_FUNCS[@]}"; do
        if [[ "$existing" == "$func" ]]; then
            return 0
        fi
    done
    RUN_FUNCS+=("$func")
    RUN_NAMES+=("$name")
}

log_case_ids_for_func() {
    local mode="$1"
    local target="$2"
    local func="$3"
    local i

    log_line "Scenario IDs covered:"
    for ((i = 0; i < ${#CASE_IDS[@]}; i++)); do
        if [[ "${CASE_MODES[$i]}" == "$mode" ]] &&
            [[ "${CASE_FUNCS[$i]}" == "$func" ]] &&
            case_matches_target "$i" "$target"; then
            log_line "  ${CASE_IDS[$i]} - ${CASE_INTENTS[$i]}"
        fi
    done
}

case_matches_target() {
    local index="$1"
    local target="$2"

    [[ "$target" == "all" ]] ||
        [[ "${CASE_GROUPS[$index]}" == "$target" ]] ||
        [[ "${CASE_IDS[$index]}" == "$target" ]]
}

count_blocked() {
    local target="$1"
    local count=0
    local i

    for ((i = 0; i < ${#CASE_IDS[@]}; i++)); do
        if [[ "${CASE_MODES[$i]}" == "blocked-fakemail" ]] && case_matches_target "$i" "$target"; then
            count=$((count + 1))
        fi
    done
    echo "$count"
}

start_scenario() {
    local name="$1"
    local safe_name
    safe_name=$(echo "$name" | tr -c 'A-Za-z0-9._-' '_')
    SCENARIO_HOME="$INTEGRATION_TMP/home-$safe_name"
    rm -rf "$SCENARIO_HOME"
    mkdir -p "$SCENARIO_HOME"
    reset_fakemail

    log_line ""
    log_line "===== $name ====="
}

verify_catalog_coverage() {
    local missing=0
    local heading found i

    while IFS= read -r heading; do
        found=0
        for ((i = 0; i < ${#CASE_DOCS[@]}; i++)); do
            if [[ "${CASE_DOCS[$i]}" == "$heading" ]]; then
                found=1
                break
            fi
        done
        if [[ "$found" != "1" ]]; then
            echo "missing integration case for integration.md heading: $heading" >&2
            missing=1
        fi
    done < <(awk '/^### /{sub(/^### /,""); print}' "$ROOT/tests/integration.md")

    if [[ "$missing" == "1" ]]; then
        return 1
    fi
}

log_line() {
    local line="${1-}"
    echo "$line"
    if [[ "$TRANSCRIPT" != "" ]]; then
        mkdir -p "$(dirname "$TRANSCRIPT")"
        printf "%s\n" "$line" >>"$TRANSCRIPT"
    fi
}

run_cmd() {
    local label="$1"
    shift
    local stdout_file stderr_file
    stdout_file="$INTEGRATION_TMP/stdout.$RANDOM"
    stderr_file="$INTEGRATION_TMP/stderr.$RANDOM"

    log_line "\$ $label"
    set +o errexit
    "$@" >"$stdout_file" 2>"$stderr_file" </dev/null
    RUN_EXIT=$?
    set -o errexit

    RUN_STDOUT_FILE="$stdout_file"
    RUN_STDERR_FILE="$stderr_file"
    RUN_STDOUT=$(cat "$stdout_file")
    RUN_STDERR=$(cat "$stderr_file")

    log_line "[exit] $RUN_EXIT"
    log_line "[stdout]"
    log_line "$RUN_STDOUT"
    log_line "[stderr]"
    log_line "$RUN_STDERR"
}

run_shell() {
    local script="$1"
    shift || true
    run_cmd "$script" integration_env bash -c "$script"
}

run_fm() {
    run_cmd "fastmail $*" integration_env "$FASTMAIL_BIN" "$@"
}

run_fm_with_stdin() {
    local stdin="$1"
    shift
    local stdout_file stderr_file
    stdout_file="$INTEGRATION_TMP/stdout.$RANDOM"
    stderr_file="$INTEGRATION_TMP/stderr.$RANDOM"

    log_line "\$ printf %q ... | fastmail $*"
    set +o errexit
    printf "%s" "$stdin" | integration_env "$FASTMAIL_BIN" "$@" >"$stdout_file" 2>"$stderr_file"
    RUN_EXIT=$?
    set -o errexit

    RUN_STDOUT_FILE="$stdout_file"
    RUN_STDERR_FILE="$stderr_file"
    RUN_STDOUT=$(cat "$stdout_file")
    RUN_STDERR=$(cat "$stderr_file")

    log_line "[exit] $RUN_EXIT"
    log_line "[stdout]"
    log_line "$RUN_STDOUT"
    log_line "[stderr]"
    log_line "$RUN_STDERR"
}

run_fm_env() {
    local envs=()
    while [[ $# -gt 0 && "$1" != "--" ]]; do
        envs+=("$1")
        shift
    done
    if [[ "${1-}" == "--" ]]; then
        shift
    fi
    run_cmd "fastmail ${envs[*]} -- $*" integration_env env "${envs[@]}" "$FASTMAIL_BIN" "$@"
}

agent_verify() {
    operator_verify "agent" "$1"
}

human_verify() {
    operator_verify "human" "$1"
}

operator_verify() {
    local who="$1"
    local prompt="$2"
    local answer

    if [[ "${INTEGRATION_ASSUME_VERIFY:-}" == "pass" ]]; then
        log_line "[$who verify assumed pass] $prompt"
        return 0
    fi

    if [[ ! -t 0 ]]; then
        log_line "[$who verify failed: no TTY] $prompt"
        return 1
    fi

    printf "\n%s verification: %s\nType 'pass' or 'fail': " "$who" "$prompt" >/dev/tty
    read -r answer </dev/tty
    if [[ "$answer" == "pass" || "$answer" == "p" || "$answer" == "yes" || "$answer" == "y" ]]; then
        log_line "[$who verify pass] $prompt"
        return 0
    fi
    log_line "[$who verify fail] $prompt"
    return 1
}
