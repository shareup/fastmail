#!/usr/bin/env bash

scenario_calendar_agent() {
    local cal_path

    run_fm calendar list -o json --fields "name,path,description"
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    assert_json_query 'map(.name) | index("Personal") != null' || return 1

    run_fm cal list -q
    assert_exit 0 || return 1
    assert_stdout_contains "/personal/" || return 1

    run_fm calendar list -o jsonl
    assert_exit 0 || return 1
    assert_jsonl_stdout || return 1

    run_fm calendar list -o plain --fields "name,path"
    assert_exit 0 || return 1
    assert_stdout_contains "Personal" || return 1

    run_fm calendar list --fields "bogus"
    assert_exit 1 || return 1
    assert_stderr_contains "unknown field" || return 1

    run_fm calendar create "Dry Calendar" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would create calendar" || return 1

    run_fm calendar create "../Unsafe"
    assert_exit 1 || return 1
    assert_stderr_contains "cannot contain" || return 1

    run_fm calendar create "Project Calendar"
    assert_exit 0 || return 1
    cal_path=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    assert_stdout_contains "/project-calendar/" || return 1

    run_fm calendar rename "$cal_path" "Client Calendar"
    assert_exit 0 || return 1
    assert_stderr_contains "Renamed calendar" || return 1

    run_fm calendar rename Personal "Renamed Personal" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would rename calendar" || return 1

    run_fm calendar rename Nonexistent "Nope"
    assert_exit 1 || return 1
    assert_stderr_contains "not found" || return 1

    run_fm calendar delete "$cal_path"
    assert_exit 1 || return 1
    assert_stderr_contains "Delete calendar" || return 1

    run_fm calendar delete "$cal_path" --force
    assert_exit 0 || return 1

    run_fm calendar list --no-header
    assert_exit 0 || return 1
    assert_stdout_not_contains "NAME" || return 1
}
