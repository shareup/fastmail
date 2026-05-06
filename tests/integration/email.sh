#!/usr/bin/env bash

scenario_email_read_agent() {
    local first second

    run_fm email list -o json --mailbox inbox --ascending --fields "id,subject,from,unread"
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    assert_json_query 'length >= 2 and (map(.subject) | index("Quarterly report") != null)' || return 1

    run_fm mail list -o jsonl --from alice --fields "id,subject"
    assert_exit 0 || return 1
    assert_jsonl_stdout || return 1
    assert_stdout_contains "Quarterly report" || return 1

    run_fm email list --limit 3 -q
    assert_exit 0 || return 1
    assert_line_count_at_most 3 || return 1

    run_fm email list --text "meeting" --limit 5 -o json
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    assert_json_query 'length >= 1' || return 1

    run_fm email list --subject "Quarterly" --limit 5 -o json
    assert_exit 0 || return 1
    assert_json_query '.[0].subject == "Quarterly report"' || return 1

    run_fm email list --after "2025-01-01" --before "2027-01-01" --limit 5 -o json
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm email list --unread --limit 5 -o json --fields "id,unread"
    assert_exit 0 || return 1
    assert_json_query 'all(.[]; .unread == true)' || return 1

    run_fm email list --flagged --limit 5 -o json --fields "id,flagged"
    assert_exit 0 || return 1
    assert_json_query 'all(.[]; .flagged == true)' || return 1

    run_fm email list --cc team@example.test --limit 5 -o json
    assert_exit 0 || return 1
    assert_json_query 'length >= 1' || return 1

    run_fm email list --bcc archive@example.test --limit 5 -o json
    assert_exit 0 || return 1
    assert_json_query 'length >= 1' || return 1

    run_fm email list --mailbox Nonexistent-Mailbox-XYZ
    assert_exit 1 || return 1
    assert_stderr_contains "not found" || return 1

    run_fm email list --after not-a-date
    assert_exit 1 || return 1
    assert_stderr_contains "invalid --after date" || return 1

    run_fm email list --subject "definitely-empty" --limit 5
    assert_exit 0 || return 1
    assert_stdout_empty || return 1
    assert_stderr_contains "No emails found" || return 1

    run_fm email list --mailbox "Empty Folder"
    assert_exit 0 || return 1
    assert_stdout_empty || return 1
    assert_stderr_contains "No emails found" || return 1

    run_fm email list --limit 1 --offset 0 -q
    assert_exit 0 || return 1
    first=$(printf "%s" "$RUN_STDOUT" | head -1)
    run_fm email list --limit 1 --offset 1 -q
    assert_exit 0 || return 1
    second=$(printf "%s" "$RUN_STDOUT" | head -1)
    [[ "$first" != "$second" ]] || {
        echo "offset did not change email id" >&2
        return 1
    }

    run_fm email show email-1
    assert_exit 0 || return 1
    assert_stdout_contains "Quarterly report" || return 1
    assert_stdout_contains "Attachments" || return 1

    run_fm email show email-1 --raw
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    assert_json_query '.id == "email-1" and .bodyValues != null' || return 1

    run_fm email show email-1 -o json --fields "id,subject,hasAttachment"
    assert_exit 0 || return 1
    assert_json_query '.subject == "Quarterly report" and .hasAttachment == true' || return 1

    run_fm email show email-1 --html
    assert_exit 0 || return 1
    assert_stdout_contains "<p>Quarterly report attached.</p>" || return 1

    run_fm email show email-html-only
    assert_exit 0 || return 1
    assert_stderr_contains "no plain text body" || return 1

    run_fm email show M00000000000000000
    assert_exit 1 || return 1
    assert_stderr_contains "not found" || return 1

    run_fm email count --mailbox inbox
    assert_exit 0 || return 1
    assert_stdout_contains "3" || return 1

    run_fm email count --cc team@example.test
    assert_exit 0 || return 1
    assert_stdout_contains "1" || return 1

    run_shell '"$FM" email list -o json --limit 3 | jq ".[].subject"'
    assert_exit 0 || return 1
    assert_stdout_contains "Quarterly report" || return 1

    run_shell '"$FM" email list -q --limit 1 | xargs "$FM" email show'
    assert_exit 0 || return 1
    assert_stdout_contains "Subject:" || return 1
}

scenario_email_mutation_agent() {
    local tmp upload blob eml imported draft sent dl_dir file one two

    tmp="$INTEGRATION_TMP/email"
    mkdir -p "$tmp"

    run_fm email mark-read email-1 --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would" || return 1

    run_fm email mark-read email-1
    assert_exit 0 || return 1
    run_fm email mark-unread email-1
    assert_exit 0 || return 1
    run_fm email flag email-2
    assert_exit 0 || return 1
    run_fm email flag email-2 --unflag
    assert_exit 0 || return 1

    run_fm email move email-2 Archive --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would" || return 1

    run_fm email move email-2 Archive
    assert_exit 0 || return 1

    run_fm email move email-2 Nonexistent-Mailbox-XYZ
    assert_exit 1 || return 1
    assert_stderr_contains "not found" || return 1

    run_fm email delete email-1 --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would" || return 1

    run_fm email delete email-2
    assert_exit 0 || return 1

    run_fm email delete email-3 --permanent
    assert_exit 1 || return 1
    assert_stderr_contains "Permanently delete" || return 1

    run_fm email delete email-3 --permanent --force
    assert_exit 0 || return 1

    run_fm email send --schema
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm email send --to recipient@example.test --subject "Dry" --body "Body" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would send email" || return 1

    run_fm email send --to recipient@example.test --cc team@example.test --subject "Hello" --body "Body"
    assert_exit 0 || return 1
    sent=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    [[ "$sent" == email-* ]] || {
        echo "unexpected sent id: $sent" >&2
        return 1
    }

    run_fm email send --input-json '{"to":[{"email":"json@example.test"}],"subject":"JSON hello","textBody":[{"partId":"body","type":"text/plain"}],"bodyValues":{"body":{"value":"Hello from JSON"}}}' --dry-run
    assert_exit 0 || return 1

    run_fm email send --input-json '{bad-json'
    assert_exit 1 || return 1
    assert_stderr_contains "invalid --input-json" || return 1

    run_fm email send --subject "Missing recipient"
    assert_exit 1 || return 1
    assert_stderr_contains "--to" || return 1

    run_fm email send --to recipient@example.test --subject "Bad from" --from nope@example.test --body Body
    assert_exit 1 || return 1
    assert_stderr_contains "no identity found" || return 1

    upload="$tmp/upload.txt"
    printf "uploaded content\n" >"$upload"
    run_fm email upload "$upload" -o json
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    blob=$(jq -r '.blobId' "$RUN_STDOUT_FILE")
    [[ "$blob" == blob-upload-* ]] || {
        echo "unexpected blob id: $blob" >&2
        return 1
    }

    run_fm email upload "$upload" -q
    assert_exit 0 || return 1
    assert_stdout_contains "blob-upload-" || return 1

    run_fm email upload "$tmp/missing.txt"
    assert_exit 1 || return 1
    assert_stderr_contains "no such file" || return 1

    run_fm email send --input-json "{\"to\":[{\"email\":\"blob@example.test\"}],\"subject\":\"Blob send\",\"attachments\":[{\"blobId\":\"$blob\",\"type\":\"text/plain\",\"name\":\"upload.txt\",\"size\":17}]}"
    assert_exit 0 || return 1

    eml="$tmp/message.eml"
    printf "From: Importer <importer@example.test>\nTo: fakemail@example.test\nSubject: Imported subject\n\nImported body.\n" >"$eml"
    run_fm email import "$eml" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would import" || return 1

    run_fm email import "$eml" --mailbox Archive
    assert_exit 0 || return 1
    imported=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    run_fm email show "$imported" --fields "id,subject"
    assert_exit 0 || return 1
    assert_stdout_contains "Imported subject" || return 1

    run_fm email import ../evil.eml
    assert_exit 1 || return 1
    assert_stderr_contains "invalid file path" || return 1

    run_fm_with_stdin "draft body from stdin
" email create --to draft@example.test --subject "Draft from stdin"
    assert_exit 0 || return 1
    draft=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    [[ "$draft" == email-* ]] || {
        echo "unexpected draft id: $draft" >&2
        return 1
    }

    run_fm email create --to draft@example.test --subject "Draft" --body "Body" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would create draft" || return 1

    run_fm email create --schema
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    run_fm email create reply email-1 --body "Thanks"
    assert_exit 0 || return 1
    run_fm email create forward email-1 --to forward@example.test
    assert_exit 0 || return 1
    run_fm email reply email-1 --body "Reply body"
    assert_exit 0 || return 1
    run_fm email reply email-1 --all --body "Reply all" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would send reply" || return 1
    run_fm email forward email-1 --to forward@example.test --body "Forward body" --subject "Custom forward"
    assert_exit 0 || return 1
    run_fm email forward email-1
    assert_exit 1 || return 1
    assert_stderr_contains "--to" || return 1

    file="$tmp/report.pdf"
    run_fm email download email-1 report.pdf --file "$file"
    assert_exit 0 || return 1
    assert_file_contains "$file" "fake pdf attachment" || return 1

    dl_dir="$tmp/downloads"
    mkdir -p "$dl_dir"
    run_fm email download email-multi-attach --all --dir "$dl_dir"
    assert_exit 0 || return 1
    assert_file_exists "$dl_dir/report.pdf" || return 1
    assert_file_exists "$dl_dir/notes.txt" || return 1

    run_fm email download email-multi-attach --index 1
    assert_exit 0 || return 1
    assert_stdout_contains "meeting notes attachment" || return 1

    run_fm email download email-2
    assert_exit 1 || return 1
    assert_stderr_contains "no attachments" || return 1

    run_fm email download email-1 nonexistent.txt
    assert_exit 1 || return 1
    assert_stderr_contains "not found" || return 1

    run_fm email download email-1 --all
    assert_exit 1 || return 1
    assert_stderr_contains "--all requires --dir" || return 1

    one="$tmp/one.txt"
    two="$tmp/two.txt"
    printf "one\n" >"$one"
    printf "two\n" >"$two"
    run_fm email upload "$one" "$two" -o json
    assert_exit 0 || return 1
    assert_json_stdout || return 1
}
