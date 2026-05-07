#!/usr/bin/env bash

scenario_tty_human() {
    local setup_cmd

    setup_cmd=$(printf 'export HOME=%q FASTMAIL_TOKEN=%q FASTMAIL_USERNAME=%q FASTMAIL_APP_PASSWORD=%q FASTMAIL_TEST_MODE=1 FASTMAIL_TEST_JMAP_SESSION_URL=%q FASTMAIL_TEST_CALDAV_URL=%q; fastmail() { %q "$@"; }' \
        "$SCENARIO_HOME" \
        "$FAKEMAIL_TOKEN" \
        "$FAKEMAIL_USERNAME" \
        "$FAKEMAIL_APP_PASSWORD" \
        "$FAKEMAIL_URL/jmap/session" \
        "$FAKEMAIL_URL" \
        "$FASTMAIL_BIN")

    cat <<'TTY'
The human TTY lane intentionally keeps the real terminal in play.

Open a real terminal and run these observations against the already-started
Fakemail environment using the setup command below. Keep the terminal visible while answering
the final verification prompt here.
TTY

    printf "\nPaste this setup command into the other shell:\n\n%s\n" "$setup_cmd"

    cat <<'TTY'

1. auth login hidden input
   fastmail auth login
   Confirm the API token and optional app password are not echoed.

2. auth set-app-password hidden input
   fastmail auth set-app-password
   Confirm the app password is not echoed.

3. destructive confirmation prompts
   Run each block. When the delete command prompts, type "n" and press Enter.
   The verification command after each prompt should still find the resource.

   Mailbox:
     TTY_MB=$(fastmail mailbox create "TTY Cancel Mailbox")
     fastmail mailbox delete "$TTY_MB"
     fastmail mailbox list -o plain --fields id,name | grep -F "$TTY_MB"
     fastmail mailbox delete "$TTY_MB" --force

   Calendar:
     TTY_CAL=$(fastmail calendar create "TTY Cancel Calendar")
     fastmail calendar delete "$TTY_CAL"
     fastmail calendar list -o plain --fields path,name | grep -F "$TTY_CAL"
     fastmail calendar delete "$TTY_CAL" --force

   Event:
     TTY_EVENT=$(fastmail event create --summary "TTY Cancel Event" --start "2026-07-20T10:00:00Z" --end "2026-07-20T11:00:00Z")
     fastmail event delete "$TTY_EVENT"
     fastmail event show "$TTY_EVENT" --fields uid,summary
     fastmail event delete "$TTY_EVENT" --force

   Todo:
     TTY_TODO=$(fastmail todo create --calendar Tasks --summary "TTY Cancel Todo" --due "2026-07-21T17:00:00Z")
     fastmail todo delete "$TTY_TODO" --calendar Tasks
     fastmail todo show "$TTY_TODO" --calendar Tasks --fields uid,summary
     fastmail todo delete "$TTY_TODO" --calendar Tasks --force

   Contact:
     TTY_CONTACT=$(fastmail contacts create --address-book Contacts --given-name TTY --family-name Contact --email tty-contact@example.test)
     fastmail contacts delete "$TTY_CONTACT" --address-book Contacts
     fastmail contacts show "$TTY_CONTACT" --address-book Contacts --fields id,fullName
     fastmail contacts delete "$TTY_CONTACT" --address-book Contacts --force

   Address book:
     TTY_AB=$(fastmail address-book create "TTY Cancel Address Book")
     fastmail address-book delete "$TTY_AB"
     fastmail address-book list -o plain --fields path,name | grep -F "$TTY_AB"
     fastmail address-book delete "$TTY_AB" --force

4. binary download to TTY
   fastmail email download email-1 report.pdf
   Confirm it errors and tells the user to use --file, --dir, or redirection.
TTY
    human_verify "All listed TTY-only checks behaved as described."
}
