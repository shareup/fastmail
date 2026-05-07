#!/usr/bin/env bash

scenario_contacts_agent() {
    local tmp id vcf bad export_file

    tmp="$INTEGRATION_TMP/contacts"
    mkdir -p "$tmp"

    run_fm contacts list --address-book Contacts -o json --fields "id,fullName,emails,phones"
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    assert_json_query 'map(.id) | index("contact-alice") != null' || return 1

    run_fm contact list --address-book Contacts -q
    assert_exit 0 || return 1
    assert_stdout_contains "contact-alice" || return 1

    run_fm contacts list --address-book Contacts -o jsonl --fields "id,fullName"
    assert_exit 0 || return 1
    assert_jsonl_stdout || return 1

    run_fm contacts list --address-book "Empty Contacts"
    assert_exit 0 || return 1
    assert_stdout_empty || return 1
    assert_stderr_contains "No contacts found" || return 1

    run_fm contacts show contact-multi --address-book Contacts -o json
    assert_exit 0 || return 1
    assert_json_query '.emails | length == 2' || return 1
    assert_json_query '.phones | length == 2' || return 1

    run_fm contacts show contact-alice --fields "id,fullName,emails"
    assert_exit 0 || return 1
    assert_stdout_contains "Alice Example" || return 1

    run_fm contacts create --given-name Dry --family-name Contact --email dry@example.test --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would create contact" || return 1

    run_fm contacts create --address-book Contacts --given-name Alicia --family-name Example --email alicia@example.test --phone "+1-555-0201" --organization "Example Co"
    assert_exit 0 || return 1
    id=$(printf "%s" "$RUN_STDOUT" | tr -d '[:space:]')
    [[ "$id" != "" ]] || {
        echo "created contact id was empty" >&2
        return 1
    }

    run_fm contacts update "$id" --address-book Contacts --given-name Alice --title "Principal"
    assert_exit 0 || return 1
    run_fm contacts show "$id" --address-book Contacts -o json
    assert_exit 0 || return 1
    assert_json_query '.givenName == "Alice"' || return 1
    assert_json_query '.familyName == "Example"' || return 1
    assert_json_query '.title == "Principal"' || return 1

    run_fm contacts delete "$id"
    assert_exit 1 || return 1
    assert_stderr_contains "Delete 1 contact" || return 1
    run_fm contacts delete "$id" --address-book Contacts --force
    assert_exit 0 || return 1

    run_fm contacts create --input-json '{"givenName":"JSON","familyName":"Contact","emails":["json@example.test"],"phones":["+1-555-0202"]}' --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would create contact" || return 1

    run_fm contacts update contact-placeholder --input-json '{"givenName":"Updated JSON","emails":[]}' --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would update contact" || return 1

    run_fm contacts create --input-json '{"bogus":true}' --dry-run
    assert_exit 1 || return 1
    assert_stderr_contains "unknown" || return 1

    run_fm contacts create --schema
    assert_exit 0 || return 1
    assert_json_stdout || return 1
    run_fm schema contact update
    assert_exit 0 || return 1
    assert_json_stdout || return 1

    vcf="$tmp/import-contact.vcf"
    cat >"$vcf" <<'VCF'
BEGIN:VCARD
VERSION:4.0
UID:contact-imported
FN:Imported Contact
N:Contact;Imported;;;
EMAIL:imported@example.test
TEL:+1-555-0300
END:VCARD
VCF
    run_fm contacts import "$vcf" --dry-run
    assert_exit 0 || return 1
    assert_stderr_contains "Would import" || return 1

    run_fm contacts import "$vcf" --address-book Contacts
    assert_exit 0 || return 1
    assert_stdout_contains "contact-imported" || return 1
    run_fm contacts show contact-imported --address-book Contacts
    assert_exit 0 || return 1
    assert_stdout_contains "Imported Contact" || return 1

    export_file="$tmp/export-contact.vcf"
    run_shell "\"$FASTMAIL_BIN\" contacts export contact-imported --address-book Contacts > \"$export_file\""
    assert_exit 0 || return 1
    assert_file_contains "$export_file" "BEGIN:VCARD" || return 1

    bad="$tmp/not-contact.vcf"
    cat >"$bad" <<'VCF'
BEGIN:VCALENDAR
VERSION:2.0
END:VCALENDAR
VCF
    run_fm contacts import "$bad" --dry-run
    assert_exit 1 || return 1
    assert_stderr_contains "vCard" || return 1

    run_fm contacts import ../evil.vcf
    assert_exit 1 || return 1
    assert_stderr_contains "invalid file path" || return 1

    run_fm contacts show "../evil"
    assert_exit 1 || return 1
    assert_stderr_contains "reserved path" || return 1

    run_fm contacts list --fields "id,bogus"
    assert_exit 1 || return 1
    assert_stderr_contains "unknown field" || return 1

    run_fm_env "FASTMAIL_APP_PASSWORD=bad-app-password" -- contacts list
    assert_exit 1 || return 1
    assert_stderr_contains "HTTP 401" || return 1
}
