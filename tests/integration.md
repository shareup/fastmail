# Manual Integration Test Suite

Run these commands against a real Fastmail account to verify the CLI works end-to-end. Prerequisites:

- A Fastmail account with some emails in the inbox
- A **read-only** API token (for read tests)
- A **read-write** API token with submission permission (for send tests)
- An **app password** for CalDAV/CardDAV (for calendar, event, and todo tests)

Generate API tokens at: https://app.fastmail.com/settings/security/tokens
Generate app passwords at: https://app.fastmail.com/settings/security/devicekeys

---

## 0. Setup

```bash
# Build the CLI
bin/build.sh

# Alias for convenience (adjust path if needed)
alias fm=./fastmail
```

---

## 1. Auth

### 1.1 Login (interactive)

```bash
fm auth login
```

- Should prompt for username and API token on stderr
- Typed API token characters should not be echoed back to the terminal
- Should print "Logged in as {email} (account: {email})" to stderr
- Account is keyed by the email address entered
- First account automatically becomes the default
- Exit code: 0

### 1.2 Login again with a different email

```bash
fm auth login
```

- Enter a different email and token
- Should create a second account (not overwrite the first)
- First account remains the default
- Exit code: 0

### 1.3 Login again with same email updates token

```bash
fm auth login
```

- Enter the same email as 1.1 with a new token
- Should update the existing account's token (not create a duplicate)
- Exit code: 0

### 1.4 Login with explicit --account override

```bash
fm auth login --account my-alias
```

- Should store the account under "my-alias" instead of the email
- Exit code: 0
- Clean up: `fm auth logout --account my-alias`

### 1.5 Status (all accounts)

```bash
fm auth status
```

- Should list all accounts, one per line
- Default account marked with `*`
- Format: `* user@fastmail.com` / `  other@company.com`
- Exit code: 0

### 1.6 Status with no accounts

```bash
# Temporarily move config aside
mv ~/.fastmail/config.toml ~/.fastmail/config.toml.bak
fm auth status
mv ~/.fastmail/config.toml.bak ~/.fastmail/config.toml
```

- Should print "No accounts configured" to stderr
- Exit code: 0

### 1.7 Set default account

```bash
# Show current default
fm auth default

# Change default (use the email from 1.2)
fm auth default other@company.com
fm auth status
```

- `fm auth default` prints current default to stdout
- After changing, `fm auth status` shows `*` next to the new default
- Exit code: 0

### 1.8 Logout

```bash
# Log out a specific account
fm auth logout --account other@company.com
```

- Should print "Logged out {email} (account: {email})" to stderr
- `fm auth status` should no longer list that account
- If the removed account was the default, default switches to remaining account

### 1.9 Credential precedence: env var overrides config

```bash
FASTMAIL_TOKEN=bad-token fm mailbox list
```

- Should fail with auth error (bad token), proving env var took precedence
- Exit code: 1

### 1.10 Credential precedence: flag overrides env var

```bash
GOOD_TOKEN="paste-a-known-good-token-here"
FASTMAIL_TOKEN=bad-token fm mailbox list --token "$GOOD_TOKEN"
```

- Should succeed (flag overrides bad env var)

### 1.10a Token-only override works without configured account

```bash
mv ~/.fastmail/config.toml ~/.fastmail/config.toml.bak
FASTMAIL_TOKEN="valid-token" fm mailbox list
mv ~/.fastmail/config.toml.bak ~/.fastmail/config.toml
```

- Should succeed without requiring a default account or configured username

### 1.11 Insecure config permissions warn but do not fail

```bash
chmod 0644 ~/.fastmail/config.toml
fm auth status
chmod 0600 ~/.fastmail/config.toml
```

- Should still succeed
- Should warn on stderr about insecure permissions

### 1.12 Saving credentials re-hardens config permissions

```bash
chmod 0644 ~/.fastmail/config.toml
printf 'user@example.com\ntoken\n' | fm auth login
stat -f '%Lp' ~/.fastmail/config.toml
```

- Should save successfully
- Final permissions should be `600`
- Should continue to list accounts on stdout if any are configured

### 1.13 Login with app password (interactive)

```bash
fm auth login
```

- Should prompt for username, API token, then "App password (for CalDAV/CardDAV, Enter to skip):"
- Typed app password characters should not be echoed back to the terminal
- Pressing Enter without typing anything should skip the app password (CalDAV: not configured)
- Entering an app password should store it alongside the token
- Exit code: 0

### 1.14 Set app password

```bash
fm auth set-app-password
```

- Should prompt "App password: " on stderr
- Should hide typed characters
- Should print "App password set for {account}" to stderr
- `fm auth status` should show "CalDAV: configured" for the account
- Exit code: 0

### 1.15 Auth status shows CalDAV status

```bash
fm auth status
```

- Format: `* user@fastmail.com (CalDAV: configured)` or `  user@fastmail.com (CalDAV: not configured)`
- Accounts with app passwords show "configured", others show "not configured"
- Exit code: 0

### 1.16 Login non-interactive with 3-line stdin (username, token, app password)

```bash
printf 'user@example.com\ntoken\napp-password\n' | fm auth login
fm auth status
```

- Should save all three credentials
- `fm auth status` should show "CalDAV: configured" for the account
- Clean up: `fm auth logout --account user@example.com`

### 1.17 Login non-interactive with 2-line stdin (backward compat, no app password)

```bash
printf 'user@example.com\ntoken\n' | fm auth login
fm auth status
```

- Should save username and token without error
- `fm auth status` should show "CalDAV: not configured" for the account
- Clean up: `fm auth logout --account user@example.com`

### 1.18 CalDAV credential precedence

```bash
# Flag overrides config
fm calendar list --app-password "bad-password"
# Should fail with auth error, proving flag took precedence

# Env var overrides config
FASTMAIL_APP_PASSWORD=bad-password fm calendar list
# Should fail with auth error, proving env var took precedence

# Flag overrides env var
FASTMAIL_APP_PASSWORD=bad-password fm calendar list --app-password "good-password"
# Should succeed (if good-password is valid), proving flag took precedence
```

---

## 2. Mailbox

### 2.1 List mailboxes (table)

```bash
fm mailbox list
```

- Should display a table with columns: NAME, ROLE, UNREAD, TOTAL
- Should include standard mailboxes (Inbox, Drafts, Sent, Trash, etc.)
- Exit code: 0

### 2.2 List mailboxes (alias)

```bash
fm folder list
```

- Should produce identical output to `fm mailbox list`

### 2.3 List mailboxes (JSON)

```bash
fm mailbox list -o json
```

- Should output valid JSON array
- Verify: `fm mailbox list -o json | jq length`

### 2.4 List mailboxes (JSONL)

```bash
fm mailbox list -o jsonl | head -3
```

- Each line should be a valid JSON object
- Verify: `fm mailbox list -o jsonl | jq -c '.name'`

### 2.5 List mailboxes (plain, piped)

```bash
fm mailbox list -o plain | head -5
```

- Tab-separated values, no header

### 2.6 List mailboxes (quiet = IDs only)

```bash
fm mailbox list -q
```

- One mailbox ID per line, nothing else

### 2.7 List mailboxes (custom fields)

```bash
fm mailbox list --fields "id,name,role"
```

- Should show only the 3 specified columns

### 2.7a List mailboxes (custom fields with spaces)

```bash
fm mailbox list --fields "id, name, role"
```

- Should show the same 3 columns with no blank or whitespace-prefixed field lookups

### 2.8 List mailboxes (invalid field)

```bash
fm mailbox list --fields "id,bogus"
```

- Should error with: unknown field "bogus" (available: ...)
- Exit code: 1

### 2.9 Create and delete mailbox (dry-run)

```bash
fm mailbox create "Test-Integration-Suite" --dry-run
```

- Should print "Would create mailbox "Test-Integration-Suite"" to stderr
- Should NOT actually create the mailbox
- Exit code: 0

### 2.10 Create and delete mailbox (real)

```bash
# Create
MBID=$(fm mailbox create "Test-Integration-Suite")
echo "Created: $MBID"

# Verify it exists
fm mailbox list -o json | jq '.[] | select(.name == "Test-Integration-Suite")'

# Delete (with force to skip prompt)
fm mailbox delete "$MBID" --force

# Verify it's gone
fm mailbox list -o json | jq '.[] | select(.name == "Test-Integration-Suite")'
```

- Create should output the new mailbox ID to stdout
- Delete should print "Deleted mailbox {id}" to stderr

### 2.11 Delete mailbox (confirmation prompt)

```bash
MBID=$(fm mailbox create "Test-Delete-Confirm")
fm mailbox delete "$MBID"
# Type "n" at the prompt
```

- Should prompt "Delete mailbox {id} and all its emails?"
- Typing "n" should cancel
- Clean up: `fm mailbox delete "$MBID" --force`

### 2.12 Delete mailbox (non-interactive without --force)

```bash
MBID=$(fm mailbox create "Test-Delete-NonTTY")
echo "" | fm mailbox delete "$MBID"
# Should fail
fm mailbox delete "$MBID" --force  # clean up
```

- Should error about requiring `--force` in non-interactive mode

### 2.13 Rename by name

```bash
MBID=$(fm mailbox create "Test-Rename-Source")
fm mailbox rename "Test-Rename-Source" "Test-Rename-Target"
fm mailbox list -o json | jq '.[] | select(.name == "Test-Rename-Target")'
fm mailbox delete "$MBID" --force
```

- Should rename the mailbox
- stderr: `Renamed mailbox to "Test-Rename-Target"`

### 2.14 Rename by ID

```bash
MBID=$(fm mailbox create "Test-Rename-ByID")
fm mailbox rename "$MBID" "Test-Renamed-ByID"
fm mailbox list -o json | jq '.[] | select(.name == "Test-Renamed-ByID")'
fm mailbox delete "$MBID" --force
```

### 2.15 Rename (dry-run)

```bash
fm mailbox rename INBOX "New Inbox Name" --dry-run
```

- Should print `Would rename mailbox INBOX to "New Inbox Name"` to stderr
- Should NOT rename anything

### 2.16 Rename nonexistent

```bash
fm mailbox rename "Nonexistent-XYZ" "New Name"
```

- Should error: mailbox "Nonexistent-XYZ" not found
- Exit code: 1

---

## 3. Identity

### 3.1 List identities

```bash
fm identity list
```

- Should show sender identities with NAME and EMAIL columns
- Exit code: 0

### 3.2 List identities (JSON)

```bash
fm identity list -o json
```

- Valid JSON array of identity objects

### 3.3 List identities (all fields)

```bash
fm identity list --fields "id,name,email,replyTo"
```

- Should show all 4 columns

### 3.4 List identities (quiet)

```bash
fm identity list -q
```

- One identity ID per line

---

## 4. Email List

### 4.1 Basic list

```bash
fm email list
```

- Should show recent emails in table format
- Default fields: ID, FROM, SUBJECT, RECEIVEDAT, UNREAD
- Default limit: 20

### 4.2 List with alias

```bash
fm mail list
```

- Identical output to `fm email list`

### 4.3 List with mailbox filter

```bash
fm email list --mailbox INBOX
fm email list --mailbox inbox    # case-insensitive
fm email list --mailbox Sent
fm email list --mailbox Trash
```

- Each should filter to the specified mailbox

### 4.4 List with limit

```bash
fm email list --limit 3
```

- Should return at most 3 emails

### 4.5 List with text search

```bash
fm email list --text "meeting" --limit 5
```

- Should return emails matching "meeting" in body or subject

### 4.6 List with subject filter

```bash
fm email list --subject "Re:" --limit 5
```

- Should return emails with "Re:" in the subject

### 4.7 List with date filter

```bash
fm email list --after "2025-01-01" --limit 5
fm email list --before "2025-01-01" --limit 5
fm email list --after "2025-01-01" --before "2025-06-01" --limit 5
```

- Should filter by date range

### 4.8 List unread only

```bash
fm email list --unread --limit 5
```

- All returned emails should have unread=true

### 4.9 List flagged only

```bash
fm email list --flagged --limit 5
```

- All returned emails should have flagged=true

### 4.10 List (JSON)

```bash
fm email list -o json --limit 3
```

- Should output a valid JSON array
- Verify: `fm email list -o json --limit 3 | jq 'length'`

### 4.11 List (JSONL)

```bash
fm email list -o jsonl --limit 3
```

- Each line is a valid JSON object
- Each JSON object should preserve native types for fields like `unread`, `flagged`, `hasAttachment`, and `size`
- Verify: `fm email list -o jsonl --limit 3 | jq -c '.subject'`

### 4.12 List (quiet = IDs only)

```bash
fm email list -q --limit 3
```

- One email ID per line, nothing else

### 4.13 List (custom fields)

```bash
fm email list --fields "id,subject,from,size,hasAttachment" --limit 5
```

- Should show only the specified fields

### 4.14 List (pipe to show)

```bash
fm email list -q --limit 1 | xargs ./fastmail email show
```

- Should show the full email from the first listed ID

### 4.15 List (empty result)

```bash
fm email list --subject "zzz-nonexistent-subject-xyz-12345" --limit 5
```

- Should print "No emails found" to stderr
- Stdout should be empty
- Exit code: 0

### 4.16 List (bad date format)

```bash
fm email list --after "not-a-date"
```

- Should error about invalid date format
- Exit code: 1

### 4.17 List (bad mailbox)

```bash
fm email list --mailbox "Nonexistent-Mailbox-XYZ"
```

- Should error: mailbox "Nonexistent-Mailbox-XYZ" not found
- Exit code: 1

### 4.18 List with --offset

```bash
fm email list --limit 5 --offset 0 -q
fm email list --limit 5 --offset 5 -q
```

- Second call should return different (later) emails
- IDs should not overlap

### 4.19 List with --ascending

```bash
fm email list --limit 3 --ascending --fields "id,receivedAt"
fm email list --limit 3 --fields "id,receivedAt"
```

- Ascending should show oldest first
- Default (descending) should show newest first

### 4.20 List with --cc filter

```bash
fm email list --cc "team@example.com" --limit 5
```

- Should filter emails with matching CC

### 4.21 List with --bcc filter

```bash
fm email list --bcc "archive@example.com" --limit 5
```

### 4.22 List with --from filter

```bash
fm email list --from "someone@example.com" --limit 5
```

- Should filter emails from the specified sender

---

## 5. Email Show

### 5.1 Show an email

```bash
# Get the first email ID
ID=$(fm email list -q --limit 1)
fm email show "$ID"
```

- Should display From, To, Subject, Date, ID, body text
- Exit code: 0

### 5.2 Show (raw JSON)

```bash
ID=$(fm email list -q --limit 1)
fm email show "$ID" --raw
```

- Should output raw JMAP JSON object
- Verify: `fm email show "$ID" --raw | jq '.id'`

### 5.3 Show (nonexistent ID)

```bash
fm email show "M00000000000000000"
```

- Should error: email not found
- Exit code: 1

### 5.4 Show (JSON output)

```bash
ID=$(fm email list -q --limit 1)
fm email show "$ID" -o json
```

- Should output valid JSON

### 5.5 Show (HTML body)

```bash
ID=$(fm email list -q --limit 1)
fm email show "$ID" --html
```

- Should output raw HTML body content
- If no HTML body available, should fall back to text with "No HTML body available" on stderr
- Exit code: 0

### 5.6 Show (HTML body, piped to renderer)

```bash
ID=$(fm email list -q --limit 1)
fm email show "$ID" --html | pandoc -f html -t markdown
```

- Should render HTML as readable text (requires pandoc installed)

### 5.7 Show (HTML body, JSON format)

```bash
ID=$(fm email list -q --limit 1)
fm email show "$ID" --html -o json
```

- Should output JSON with `id`, `subject`, and `htmlBody` fields
- Verify: `fm email show "$ID" --html -o json | jq '.htmlBody'`

### 5.8 Show HTML-only email

```bash
# Find an email that is HTML-only (no text body)
# When shown without --html:
ID=$(fm email list -q --limit 1)
fm email show "$ID"
```

- If the email has no plain text body but has HTML, stderr should show:
  `Note: this email has no plain text body. Use --html to view the full content.`

---

## 6. Email Count

### 6.1 Count all emails

```bash
fm email count
```

- Should output a single integer to stdout
- Exit code: 0

### 6.2 Count with mailbox filter

```bash
fm email count --mailbox INBOX
```

- Should output count of inbox emails

### 6.3 Count with search filter

```bash
fm email count --text "meeting"
```

- Should output count matching the search

### 6.4 Count unread

```bash
fm email count --unread
```

- Should output count of unread emails

### 6.5 Count with date range

```bash
fm email count --after "2025-01-01" --before "2025-12-31"
```

### 6.6 Count with --cc/--bcc

```bash
fm email count --cc "team@example.com"
fm email count --bcc "archive@example.com"
```

---

## 7. Email Mark / Flag

### 7.1 Mark as read then unread

```bash
# Find an email
ID=$(fm email list -q --limit 1)

# Mark as read
fm email mark-read "$ID"
# stderr: "Marked {id} as read"

# Verify
fm email show "$ID" -o json | jq '.keywords'
# Should contain "$seen": true

# Mark as unread
fm email mark-unread "$ID"
# stderr: "Marked {id} as unread"
```

### 7.2 Mark multiple emails

```bash
IDS=$(fm email list -q --limit 3)
fm email mark-read $IDS
```

- Should print "Marked {id} as read" for each email

### 7.3 Mark as read (dry-run)

```bash
ID=$(fm email list -q --limit 1)
fm email mark-read "$ID" --dry-run
```

- Should print "Would mark {id} as read" to stderr
- Should NOT actually change the email

### 7.4 Flag an email

```bash
ID=$(fm email list -q --limit 1)
fm email flag "$ID"
# stderr: "Flagged {id}"

# Verify
fm email show "$ID" -o json | jq '.keywords'
# Should contain "$flagged": true
```

### 7.5 Unflag an email

```bash
fm email flag "$ID" --unflag
# stderr: "Unflagged {id}"
```

### 7.6 Flag (dry-run)

```bash
ID=$(fm email list -q --limit 1)
fm email flag "$ID" --dry-run
```

- Should print "Would flag {id}" to stderr

---

## 8. Email Move

### 8.1 Move to a folder

```bash
# Create a test mailbox
MBID=$(fm mailbox create "Test-Move-Target")
ID=$(fm email list -q --mailbox INBOX --limit 1)

fm email move "$ID" "Test-Move-Target"
# stderr: "Moved {id} to Test-Move-Target"

# Verify the email is in the new mailbox
fm email list --mailbox "Test-Move-Target" -q
# Should include the moved email

# Move it back
fm email move "$ID" INBOX
fm mailbox delete "$MBID" --force
```

### 8.2 Move (dry-run)

```bash
ID=$(fm email list -q --limit 1)
fm email move "$ID" Trash --dry-run
```

- Should print "Would move {id} to Trash" to stderr
- Email should NOT move

### 8.3 Move to nonexistent mailbox

```bash
ID=$(fm email list -q --limit 1)
fm email move "$ID" "Nonexistent-Mailbox-XYZ"
```

- Should error: mailbox "Nonexistent-Mailbox-XYZ" not found
- Exit code: 1

---

## 9. Email Delete

### 9.1 Delete to trash (dry-run)

```bash
ID=$(fm email list -q --mailbox INBOX --limit 1)
fm email delete "$ID" --dry-run
```

- Should print "Would move {id} to Trash" to stderr
- Email should NOT move

### 9.2 Delete to trash (real)

```bash
# Send yourself a test email first (or pick a disposable one)
ID=$(fm email list -q --mailbox INBOX --limit 1)
fm email delete "$ID"
# stderr: "Moved {id} to Trash"

# Verify it's in trash
fm email list --mailbox Trash -q | grep "$ID"

# Move it back
fm email move "$ID" INBOX
```

### 9.3 Permanent delete (dry-run)

```bash
ID=$(fm email list -q --limit 1)
fm email delete "$ID" --permanent --dry-run
```

- Should print "Would permanently delete {id}" to stderr
- Email should NOT be deleted

### 9.4 Permanent delete (with confirmation)

```bash
# Create a disposable test email first (or use a trash email)
ID=$(fm email list -q --mailbox Trash --limit 1)
fm email delete "$ID" --permanent
# Prompt: "Permanently delete 1 email(s)? This cannot be undone."
# Type "n" to cancel
```

- Should prompt for confirmation
- Typing "n" should cancel

### 9.5 Permanent delete (force)

```bash
# Only run this on an email you truly want to delete!
ID=$(fm email list -q --mailbox Trash --limit 1)
fm email delete "$ID" --permanent --force
# stderr: "Permanently deleted {id}"
```

### 9.6 Delete multiple

```bash
IDS=$(fm email list -q --mailbox Trash --limit 2)
fm email delete $IDS --dry-run
```

- Should print "Would move {id} to Trash" for each email

### 9.7 Delete multiple emails to trash (batched)

```bash
IDS=$(fm email list -q --mailbox INBOX --limit 3)
fm email delete $IDS --dry-run
```

- Should show "Would move {id} to Trash" for each
- Internally uses a single API call (not observable from CLI, but verified by unit tests)

---

## 10. Email Send (requires read-write token)

### 10.1 Schema introspection (no auth needed)

```bash
fm email send --schema
```

- Should print JSON Schema to stdout
- Should NOT require auth (works without any token configured)
- Verify: `fm email send --schema | jq '.properties.to'`

### 10.2 Send (dry-run)

```bash
fm email send \
  --to "yourself@fastmail.com" \
  --subject "Integration Test - Dry Run" \
  --body "This should not be sent." \
  --dry-run
```

- Should print "Would send email:" with To, Subject, Identity to stderr
- Should NOT send anything
- Exit code: 0

### 10.3 Send a real email

```bash
fm email send \
  --to "yourself@fastmail.com" \
  --subject "Integration Test - $(date +%s)" \
  --body "This is an automated integration test."
```

- Should output the sent email ID to stdout
- Check your inbox to verify delivery

### 10.4 Send with CC

```bash
fm email send \
  --to "yourself@fastmail.com" \
  --cc "yourself@fastmail.com" \
  --subject "Integration Test CC" \
  --body "Testing CC." \
  --dry-run
```

- Dry-run output should show Cc line

### 10.5 Send with --input-json

```bash
fm email send --input-json '{
  "to": [{"email": "yourself@fastmail.com"}],
  "subject": "JSON Test",
  "textBody": [{"partId": "body", "type": "text/plain"}],
  "bodyValues": {"body": {"value": "Sent via --input-json"}}
}' --dry-run
```

- Should show dry-run output
- Exit code: 0

### 10.6 Send with --input-json (invalid JSON)

```bash
fm email send --input-json '{"bad json'
```

- Should error: invalid --input-json
- Exit code: 1

### 10.7 Send with missing required flags

```bash
fm email send --subject "No recipient"
```

- Should error: at least one --to recipient is required
- Exit code: 1

```bash
fm email send --to "someone@example.com"
```

- Should error: --subject is required
- Exit code: 1

### 10.8 Send with --from (identity selection)

```bash
# List your identities first
fm identity list --fields "id,email"

# Use a specific identity
fm email send \
  --to "yourself@fastmail.com" \
  --from "your-identity@fastmail.com" \
  --subject "From Test" \
  --body "Testing --from." \
  --dry-run
```

### 10.9 Send with bad --from

```bash
fm email send \
  --to "yourself@fastmail.com" \
  --from "nonexistent@example.com" \
  --subject "Bad From" \
  --body "Test" \
  --dry-run
```

- Should error: no identity found matching "nonexistent@example.com"

### 10.10 Send with attachment (dry-run)

```bash
echo "attachment data" > /tmp/test-attach.txt
fm email send \
  --to "yourself@fastmail.com" \
  --subject "Attachment Test" \
  --body "See attached" \
  --attach /tmp/test-attach.txt \
  --dry-run
rm /tmp/test-attach.txt
```

- Should print dry-run output including "Attachments: /tmp/test-attach.txt"
- Should NOT upload anything
- Exit code: 0

### 10.11 Send with attachment (real)

```bash
echo "real attachment" > /tmp/test-send-attach.txt
fm email send \
  --to "yourself@fastmail.com" \
  --subject "Real Attachment Test - $(date +%s)" \
  --body "This email has an attachment." \
  --attach /tmp/test-send-attach.txt
rm /tmp/test-send-attach.txt
```

- Should upload the file, then send the email with it attached
- Should output the sent email ID
- Check your inbox to verify the attachment arrived

### 10.12 Send with multiple attachments

```bash
echo "file 1" > /tmp/att1.txt
echo "file 2" > /tmp/att2.txt
fm email send \
  --to "yourself@fastmail.com" \
  --subject "Multi-Attach Test" \
  --body "Two files" \
  --attach /tmp/att1.txt \
  --attach /tmp/att2.txt \
  --dry-run
rm /tmp/att1.txt /tmp/att2.txt
```

- Dry-run should list both attachments

### 10.13 Attach nonexistent file

```bash
fm email send \
  --to "yourself@fastmail.com" \
  --subject "Bad Attach" \
  --body "Test" \
  --attach /nonexistent/file.txt
```

- Should error about failing to open the file
- Exit code: 1

---

## 11. Email Reply (requires read-write token)

### 11.1 Reply (dry-run)

```bash
ID=$(fm email list -q --limit 1)
fm email reply "$ID" --body "Thanks for your email!" --dry-run
```

- Should print "Would send reply:" with To, Subject to stderr
- Subject should have "Re:" prefix
- Exit code: 0

### 11.2 Reply (real)

```bash
ID=$(fm email list -q --mailbox INBOX --limit 1)
fm email reply "$ID" --body "Integration test reply - $(date +%s)"
```

- Should output sent email ID to stdout
- Check sent mail to verify

### 11.3 Reply-all (dry-run)

```bash
ID=$(fm email list -q --limit 1)
fm email reply "$ID" --body "Reply all test" --all --dry-run
```

- Should include Cc addresses in dry-run output

### 11.4 Reply to nonexistent email

```bash
fm email reply "M00000000000000000" --body "Test"
```

- Should error: email not found
- Exit code: 1

### 11.5 Reply with attachment (dry-run)

```bash
ID=$(fm email list -q --limit 1)
echo "reply attachment" > /tmp/test-reply-attach.txt
fm email reply "$ID" \
  --body "Here's the file you asked for" \
  --attach /tmp/test-reply-attach.txt \
  --dry-run
rm /tmp/test-reply-attach.txt
```

- Should show dry-run output with attachment filename

### 11.6 Reply marks original as answered

```bash
ID=$(fm email list -q --mailbox INBOX --limit 1)
fm email reply "$ID" --body "Integration reply test - $(date +%s)"
fm email show "$ID" --raw | jq '.keywords'
```

- Keywords should include `$answered: true`

---

## 12. Email Forward (requires read-write token)

### 12.1 Forward (dry-run)

```bash
ID=$(fm email list -q --limit 1)
fm email forward "$ID" --to "yourself@fastmail.com" --dry-run
```

- Should print "Would forward email:" with To, Subject to stderr
- Subject should have "Fwd:" prefix

### 12.2 Forward (real)

```bash
ID=$(fm email list -q --mailbox INBOX --limit 1)
fm email forward "$ID" --to "yourself@fastmail.com"
```

- Should output sent email ID to stdout

### 12.3 Forward with additional text

```bash
ID=$(fm email list -q --limit 1)
fm email forward "$ID" \
  --to "yourself@fastmail.com" \
  --body "FYI, see the original below." \
  --dry-run
```

### 12.4 Forward with custom subject

```bash
ID=$(fm email list -q --limit 1)
fm email forward "$ID" --to "yourself@fastmail.com" --subject "Custom forward subject" --dry-run
```

- Should print "Would forward email:" with the custom subject (not "Fwd: ...")
- Exit code: 0

### 12.5 Forward without --to

```bash
ID=$(fm email list -q --limit 1)
fm email forward "$ID"
```

- Should error: at least one --to recipient is required
- Exit code: 1

### 12.6 Forward with attachment (dry-run)

```bash
ID=$(fm email list -q --limit 1)
echo "forward attachment" > /tmp/test-fwd-attach.txt
fm email forward "$ID" \
  --to "yourself@fastmail.com" \
  --attach /tmp/test-fwd-attach.txt \
  --dry-run
rm /tmp/test-fwd-attach.txt
```

- Should show dry-run output with attachment filename

### 12.7 Forward marks original as forwarded

```bash
ID=$(fm email list -q --mailbox INBOX --limit 1)
fm email forward "$ID" --to "yourself@fastmail.com"
fm email show "$ID" --raw | jq '.keywords'
```

- Keywords should include `$forwarded: true`

---

## 13. Email Create (Draft)

### 13.1 Create draft (dry-run)

```bash
fm email create \
  --to "alice@example.com" \
  --subject "Draft Test" \
  --body "This is a draft." \
  --dry-run
```

- Should print "Would create draft:" to stderr
- Should NOT create anything

### 13.2 Create draft (real)

```bash
DRAFT_ID=$(fm email create \
  --to "alice@example.com" \
  --subject "Draft Test - $(date +%s)" \
  --body "This is a draft.")
echo "Created draft: $DRAFT_ID"
fm email show "$DRAFT_ID"
```

- Should output draft email ID to stdout
- Show should display the draft with "draft" flag

### 13.3 Create draft with --input-json

```bash
fm email create --input-json '{
  "to": [{"email": "alice@example.com"}],
  "subject": "JSON Draft",
  "textBody": [{"partId": "body", "type": "text/plain"}],
  "bodyValues": {"body": {"value": "Created via JSON"}}
}' --dry-run
```

### 13.4 Create draft --schema

```bash
fm email create --schema
fm schema email create
```

- Both should print JSON Schema and exit 0
- Output should be identical

### 13.5 Create draft with --mailbox

```bash
MBID=$(fm mailbox create "Test-Draft-Mailbox")
fm email create --subject "Draft in custom mailbox" --mailbox "Test-Draft-Mailbox" --dry-run
fm mailbox delete "$MBID" --force
```

### 13.6 Create draft with --attach (dry-run)

```bash
echo "draft attachment" > /tmp/test-draft-attach.txt
fm email create \
  --to "alice@example.com" \
  --subject "Draft with Attachment" \
  --body "See attached" \
  --attach /tmp/test-draft-attach.txt \
  --dry-run
rm /tmp/test-draft-attach.txt
```

- Should print dry-run output including attachment filename
- Should NOT upload anything

---

## 14. Email Create Reply (Draft)

### 14.1 Create draft reply (dry-run)

```bash
ID=$(fm email list -q --limit 1)
fm email create reply "$ID" --body "Draft reply" --dry-run
```

- Should print "Would create draft reply:" to stderr
- Subject should have "Re:" prefix

### 14.2 Create draft reply (real)

```bash
ID=$(fm email list -q --mailbox INBOX --limit 1)
DRAFT_ID=$(fm email create reply "$ID" --body "Draft reply - $(date +%s)")
echo "Created draft reply: $DRAFT_ID"
fm email show "$DRAFT_ID"
```

- Should output draft ID
- Show should display reply headers (In-Reply-To, References)

### 14.3 Create draft reply-all

```bash
ID=$(fm email list -q --limit 1)
fm email create reply "$ID" --body "Reply all draft" --all --dry-run
```

- Should include CC addresses in dry-run output

### 14.4 Create draft reply with --attach (dry-run)

```bash
ID=$(fm email list -q --limit 1)
echo "reply draft attachment" > /tmp/test-reply-draft-attach.txt
fm email create reply "$ID" \
  --body "Reply with attachment" \
  --attach /tmp/test-reply-draft-attach.txt \
  --dry-run
rm /tmp/test-reply-draft-attach.txt
```

- Should show dry-run output with attachment filename

---

## 15. Email Create Forward (Draft)

### 15.1 Create draft forward (dry-run)

```bash
ID=$(fm email list -q --limit 1)
fm email create forward "$ID" --to "dave@example.com" --dry-run
```

- Should print "Would create draft forward:" to stderr
- Subject should have "Fwd:" prefix

### 15.2 Create draft forward (real)

```bash
ID=$(fm email list -q --mailbox INBOX --limit 1)
DRAFT_ID=$(fm email create forward "$ID" --to "yourself@fastmail.com")
echo "Created draft forward: $DRAFT_ID"
fm email show "$DRAFT_ID"
```

- Should output draft ID
- Body should include forwarded message header

### 15.3 Create draft forward without --to

```bash
ID=$(fm email list -q --limit 1)
fm email create forward "$ID"
```

- Should error: at least one --to recipient is required

### 15.4 Create draft forward with --attach (dry-run)

```bash
ID=$(fm email list -q --limit 1)
echo "forward draft attachment" > /tmp/test-fwd-draft-attach.txt
fm email create forward "$ID" \
  --to "dave@example.com" \
  --attach /tmp/test-fwd-draft-attach.txt \
  --dry-run
rm /tmp/test-fwd-draft-attach.txt
```

- Should show dry-run output with attachment filename

---

## 16. Email Import

### 16.1 Import single .eml (dry-run)

```bash
printf "From: test@example.com\r\nSubject: Import Test\r\n\r\nImported body\r\n" > /tmp/test-import.eml
fm email import /tmp/test-import.eml --dry-run
rm /tmp/test-import.eml
```

- Should print "Would import /tmp/test-import.eml into inbox" to stderr
- Should NOT import anything

### 16.2 Import single .eml (real)

```bash
printf "From: test@example.com\r\nSubject: Import Test $(date +%s)\r\n\r\nImported body\r\n" > /tmp/test-import.eml
EMAIL_ID=$(fm email import /tmp/test-import.eml)
echo "Imported: $EMAIL_ID"
fm email show "$EMAIL_ID"
rm /tmp/test-import.eml
# Clean up: fm email delete "$EMAIL_ID" --permanent --force
```

- Should output imported email ID
- Show should display the imported email

### 16.3 Import to custom mailbox

```bash
printf "From: test@example.com\r\nSubject: Import Archive\r\n\r\nBody\r\n" > /tmp/test-import.eml
fm email import /tmp/test-import.eml --mailbox Archive --dry-run
rm /tmp/test-import.eml
```

### 16.4 Import multiple files

```bash
printf "From: a@b.com\r\nSubject: Import 1\r\n\r\nBody 1\r\n" > /tmp/imp1.eml
printf "From: c@d.com\r\nSubject: Import 2\r\n\r\nBody 2\r\n" > /tmp/imp2.eml
fm email import /tmp/imp1.eml /tmp/imp2.eml --dry-run
rm /tmp/imp1.eml /tmp/imp2.eml
```

- Should show dry-run message for each file

### 16.5 Import with path traversal

```bash
fm email import ../evil.eml
```

- Should error: invalid file path
- Exit code: 1

---

## 17. Email Download

### 17.1 List attachments (via show)

```bash
# Find an email with attachments
fm email list --has-attachment --limit 5
ID=$(fm email list -q --has-attachment --limit 1)
fm email show "$ID"
```

- Should show "Attachments (N):" section listing each attachment's name, type, and size

### 17.2 Download single attachment to file

```bash
ID=$(fm email list -q --has-attachment --limit 1)
fm email download "$ID" --index 0 --file /tmp/test-download
ls -la /tmp/test-download
rm /tmp/test-download
```

- Should create the file at the specified path
- File should have non-zero size
- Exit code: 0

### 17.3 Download by name

```bash
# First, check the attachment names
ID=$(fm email list -q --has-attachment --limit 1)
fm email show "$ID" | grep -A5 "Attachments"

# Use the actual attachment name from the output
fm email download "$ID" "actual-filename.ext" --file /tmp/test-by-name
rm /tmp/test-by-name
```

### 17.4 Download all attachments

```bash
ID=$(fm email list -q --has-attachment --limit 1)
mkdir -p /tmp/test-atts
fm email download "$ID" --all --dir /tmp/test-atts
ls -la /tmp/test-atts/
rm -rf /tmp/test-atts
```

- Should create one file per attachment in the directory
- Should print "Saved {path}" for each file on stderr

### 17.5 Download to stdout (text attachment, non-TTY)

```bash
ID=$(fm email list -q --has-attachment --limit 1)
fm email download "$ID" --index 0 | wc -c
```

- Should output content to stdout
- Exit code: 0

### 17.6 Binary download to TTY (should error)

```bash
# Only if the attachment is binary (image, pdf, etc.)
ID=$(fm email list -q --has-attachment --limit 1)
fm email download "$ID" --index 0
```

- If attachment is binary, should error with hint to use `--file` or redirect
- Text attachments should output directly

### 17.7 Download from email with no attachments

```bash
# Find an email without attachments
ID=$(fm email list -q --limit 1)
fm email download "$ID"
```

- Should error: "email has no attachments"
- Exit code: 1

### 17.8 Download with nonexistent name

```bash
ID=$(fm email list -q --has-attachment --limit 1)
fm email download "$ID" "nonexistent-file.xyz"
```

- Should error: attachment "nonexistent-file.xyz" not found
- Exit code: 1

### 17.9 Download --all without --dir

```bash
ID=$(fm email list -q --has-attachment --limit 1)
fm email download "$ID" --all
```

- Should error: --all requires --dir
- Exit code: 1

---

## 18. Email Upload

### 18.1 Upload a file (plain output)

```bash
echo "test content" > /tmp/test-upload.txt
fm email upload /tmp/test-upload.txt
rm /tmp/test-upload.txt
```

- Should output tab-separated: blobId, name, type, size
- Exit code: 0

### 18.2 Upload a file (JSON output)

```bash
echo "test content" > /tmp/test-upload.txt
fm email upload /tmp/test-upload.txt -o json
rm /tmp/test-upload.txt
```

- Should output valid JSON with `blobId`, `type`, `name`, `size` fields
- Verify: `fm email upload /tmp/test-upload.txt -o json | jq '.blobId'`

### 18.3 Upload a file (quiet = blobId only)

```bash
echo "test content" > /tmp/test-upload.txt
BLOB=$(fm email upload /tmp/test-upload.txt -q)
echo "Blob ID: $BLOB"
rm /tmp/test-upload.txt
```

- Should output only the blobId, nothing else

### 18.4 Upload multiple files

```bash
echo "file 1" > /tmp/test-up1.txt
echo "file 2" > /tmp/test-up2.txt
fm email upload /tmp/test-up1.txt /tmp/test-up2.txt
rm /tmp/test-up1.txt /tmp/test-up2.txt
```

- Should output one line per file

### 18.5 Upload nonexistent file

```bash
fm email upload /nonexistent/file.txt
```

- Should error: failed to open file
- Exit code: 1

### 18.6 Upload then send (agent workflow)

```bash
echo "Test attachment content" > /tmp/test-agent-attach.txt
BLOB_JSON=$(fm email upload /tmp/test-agent-attach.txt -o json)
BLOB_ID=$(echo "$BLOB_JSON" | jq -r '.blobId')

fm email send --input-json "{
  \"to\": [{\"email\": \"yourself@fastmail.com\"}],
  \"subject\": \"Agent Attachment Test\",
  \"textBody\": [{\"partId\": \"body\", \"type\": \"text/plain\"}],
  \"bodyValues\": {\"body\": {\"value\": \"See attached\"}},
  \"attachments\": [{\"blobId\": \"$BLOB_ID\", \"type\": \"text/plain\", \"name\": \"test-agent-attach.txt\", \"size\": 24}]
}" --dry-run

rm /tmp/test-agent-attach.txt
```

- Upload should succeed and return blobId
- Send dry-run should show the email would be sent

---

## 19. Body from Stdin

### 19.1 Send with stdin body

```bash
echo "Body from stdin" | fm email send \
  --to "yourself@fastmail.com" \
  --subject "Stdin Test" \
  --dry-run
```

- Should use "Body from stdin" as the body
- Dry-run should succeed

### 19.2 Reply with stdin body

```bash
ID=$(fm email list -q --limit 1)
echo "Reply from stdin" | fm email reply "$ID" --dry-run
```

### 19.3 Forward with stdin body

```bash
ID=$(fm email list -q --limit 1)
echo "Forward note from stdin" | fm email forward "$ID" \
  --to "yourself@fastmail.com" --dry-run
```

### 19.4 Create draft with stdin body

```bash
echo "Draft from stdin" | fm email create \
  --to "alice@example.com" \
  --subject "Stdin Draft" \
  --dry-run
```

### 19.5 Stdin body NOT read when --body provided

```bash
echo "Should be ignored" | fm email send \
  --to "yourself@fastmail.com" \
  --subject "Body Flag Test" \
  --body "Explicit body" \
  --dry-run
```

- Should use "Explicit body", not "Should be ignored"

### 19.6 Stdin body NOT read when --input-json provided

```bash
echo "Should be ignored" | fm email send --input-json '{
  "to": [{"email": "yourself@fastmail.com"}],
  "subject": "JSON overrides stdin"
}' --dry-run
```

- Should use the JSON input, not stdin

### 19.7 Create reply with stdin body

```bash
ID=$(fm email list -q --limit 1)
echo "Reply draft from stdin" | fm email create reply "$ID" --dry-run
```

- Should use stdin as the body

### 19.8 Create forward with stdin body

```bash
ID=$(fm email list -q --limit 1)
echo "Forward draft from stdin" | fm email create forward "$ID" \
  --to "dave@example.com" --dry-run
```

- Should use stdin as the body

---

## 20. Output Formats and Pipes

### 20.1 Pipe JSON to jq

```bash
fm email list -o json --limit 5 | jq '.[].subject'
fm mailbox list -o json | jq '.[].name'
fm identity list -o json | jq '.[].email'
```

- All should produce clean jq output

### 20.2 Pipe JSONL to jq

```bash
fm email list -o jsonl --limit 5 | jq -c '{id: .id, subject: .subject}'
fm mailbox list -o jsonl | jq -c '{name: .name, unread: .unread}'
```

### 20.3 Pipe quiet to xargs

```bash
# Show details of first 3 emails
fm email list -q --limit 3 | while read id; do
  echo "--- $id ---"
  ./fastmail email show "$id" | head -5
  echo
done
```

### 20.4 Count via pipe

```bash
fm email list -q --mailbox INBOX | wc -l
fm email count --mailbox INBOX
```

- Both numbers should be close (count may differ due to --limit default)

```bash
fm email list -q --mailbox INBOX --limit 1000 | wc -l
fm email count --mailbox INBOX
```

- These should match more closely

### 20.5 Plain output (force non-TTY)

```bash
fm mailbox list -o plain | cat
fm email list -o plain --limit 3 | cat
```

- Should be tab-separated, no header row

### 20.6 Mailbox list without header

```bash
fm mailbox list --no-header
```

- Should output table rows without the NAME/ROLE/UNREAD/TOTAL header line
- Compare with `fm mailbox list` (which has the header)

### 20.7 Email list without header

```bash
fm email list --limit 3 --no-header
```

- Should output email rows without the header line

---

## 21. Multi-Account

### 21.1 Switch between accounts

```bash
# Assuming you logged in with two emails in section 1
# Use the non-default account's email address
fm mailbox list --account other@company.com
fm email list --account other@company.com --limit 3
```

- Should use the credentials from the specified account

### 21.2 Account flag with identity

```bash
fm identity list --account other@company.com
```

---

## 22. Read-Only Token Tests

These tests verify that read-only tokens work for read operations and fail gracefully for write operations.

```bash
# Log in with a read-only token (use a different email or the same email with a read-only token)
# Use that account's email for the ACCT variable
ACCT="--account readonly@fastmail.com"
```

### 22.1 Read operations (should succeed)

```bash
fm mailbox list $ACCT
fm email list $ACCT --limit 3
fm email count $ACCT
fm identity list $ACCT
```

- All should succeed with exit code 0

### 22.2 Show email (should succeed)

```bash
ID=$(fm email list -q --limit 1 $ACCT)
fm email show "$ID" $ACCT
```

### 22.3 Send (should fail gracefully)

```bash
fm email send $ACCT \
  --to "test@example.com" \
  --subject "Should Fail" \
  --body "This should not send."
```

- Should fail with a clear error about permissions/capabilities
- Should NOT crash or produce a confusing error

### 22.4 Schema (should work without any token)

```bash
fm email send --schema
```

- Should print schema even with no auth configured

---

## 23. Help, Schema, and Errors

### 23.1 No auth configured

```bash
mv ~/.fastmail/config.toml ~/.fastmail/config.toml.bak
env -u FASTMAIL_TOKEN -u FASTMAIL_USERNAME fm mailbox list
mv ~/.fastmail/config.toml.bak ~/.fastmail/config.toml
```

- Should error about missing token with hint to run `fastmail auth login`

### 23.1a Auth login accepts non-terminated stdin token line

```bash
printf 'user@example.com\ntoken' | fm auth login
```

- Should save credentials successfully

### 23.2 Invalid token

```bash
fm mailbox list --token "bad-token-12345"
```

- Should error: authentication failed: invalid token
- Should include hint about generating a new token

### 23.3 Missing required arguments

```bash
fm email show
# Error: accepts 1 arg(s), received 0

fm email move
# Error: accepts 2 arg(s), received 0

fm mailbox create
# Error: accepts 1 arg(s), received 1
```

- Each should show usage help and exit with code 2

### 23.4 Unknown field

```bash
fm email list --fields "id,nonexistent"
```

- Should error: unknown field "nonexistent" (available: ...)

### 23.5 Help works for all commands (--help flag)

```bash
fm --help
fm auth --help
fm auth login --help
fm mailbox --help
fm mailbox list --help
fm email --help
fm email list --help
fm email show --help
fm email send --help
fm email reply --help
fm email forward --help
fm email move --help
fm email mark-read --help
fm email mark-unread --help
fm email flag --help
fm email delete --help
fm email count --help
fm email download --help
fm email upload --help
fm email import --help
fm email create --help
fm email create reply --help
fm email create forward --help
fm identity --help
fm identity list --help
fm mailbox rename --help
fm calendar --help
fm calendar list --help
fm calendar create --help
fm calendar delete --help
fm calendar rename --help
fm event --help
fm event list --help
fm event show --help
fm event create --help
fm event update --help
fm event delete --help
fm event import --help
fm event export --help
fm todo --help
fm todo list --help
fm todo show --help
fm todo create --help
fm todo update --help
fm todo complete --help
fm todo delete --help
fm todo import --help
fm todo export --help
fm auth set-app-password --help
```

- All should print help text and exit 0

### 23.6 Help works for all commands (help command)

```bash
fm help
fm help auth
fm help auth login
fm help mailbox
fm help mailbox list
fm help mailbox rename
fm help email
fm help email list
fm help email show
fm help email send
fm help email reply
fm help email forward
fm help email move
fm help email mark-read
fm help email mark-unread
fm help email flag
fm help email delete
fm help email count
fm help email download
fm help email upload
fm help email import
fm help email create
fm help email create reply
fm help email create forward
fm help identity
fm help identity list
fm help calendar
fm help calendar list
fm help calendar create
fm help calendar delete
fm help calendar rename
fm help event
fm help event list
fm help event show
fm help event create
fm help event update
fm help event delete
fm help event import
fm help event export
fm help todo
fm help todo list
fm help todo show
fm help todo create
fm help todo update
fm help todo complete
fm help todo delete
fm help todo import
fm help todo export
fm help auth set-app-password
```

- All should print the same help text as the --help flag equivalents and exit 0

### 23.7 Help command with aliases

```bash
fm help mail
fm help folder
fm help cal
fm help ev
fm help task
fm help contact
```

- All should print help for the aliased resource and exit 0

### 23.8 Help command with unknown command

```bash
fm help nonexistent
```

- Should error: "unknown command: nonexistent"
- Exit code: 2

### 23.9 Schema command

```bash
fm schema email send
fm schema email create
fm schema event create
fm schema event update
fm schema todo create
fm schema todo update
```

- Each should print the same JSON schema as the equivalent `--schema` flag
- Should NOT require authentication
- Exit code: 0

### 23.10 Schema command for unsupported command

```bash
fm schema email list
```

- Should error: "email list does not support --schema"
- Exit code: 1

### 23.11 Schema command with unknown command

```bash
fm schema nonexistent
```

- Should error: "unknown command: nonexistent"
- Exit code: 2

---

## 24. Version and Completion

### 24.1 Version

```bash
fm version
fm version --full
```

### 24.2 Completion

```bash
fm completion bash > /dev/null && echo "bash ok"
fm completion zsh > /dev/null && echo "zsh ok"
fm completion fish > /dev/null && echo "fish ok"
```

---

## 25. Edge Cases

### 25.1 Empty mailbox

```bash
MBID=$(fm mailbox create "Test-Empty")
fm email list --mailbox "Test-Empty"
# stderr: "No emails found"
# stdout: empty

fm email count --mailbox "Test-Empty"
# stdout: 0

fm mailbox delete "$MBID" --force
```

### 25.2 Very long subject

```bash
fm email send \
  --to "yourself@fastmail.com" \
  --subject "$(python3 -c "print('A' * 500)")" \
  --body "Long subject test" \
  --dry-run
```

- Should handle gracefully

### 25.3 Special characters in search

```bash
fm email list --text "re: hello & goodbye" --limit 3
fm email list --subject "\"quoted\"" --limit 3
```

- Should not crash

### 25.4 Limit 0

```bash
fm email list --limit 0
```

- Check behavior (may return all or none depending on JMAP server)

### 25.5 Large limit

```bash
fm email list --limit 1000 -q | wc -l
```

- Should return up to 1000 email IDs

---

## 26. Calendar

### 26.1 List calendars (table)

```bash
fm calendar list
```

- Should display a table with columns: NAME, DESCRIPTION
- Should include at least one calendar (e.g., "Personal")
- Exit code: 0

### 26.2 List calendars (alias)

```bash
fm cal list
```

- Should produce identical output to `fm calendar list`

### 26.3 List calendars (JSON)

```bash
fm calendar list -o json
```

- Should output valid JSON array
- Verify: `fm calendar list -o json | jq length`

### 26.4 List calendars (JSONL)

```bash
fm calendar list -o jsonl | head -3
```

- Each line should be a valid JSON object
- Verify: `fm calendar list -o jsonl | jq -c '.name'`

### 26.5 List calendars (plain, piped)

```bash
fm calendar list -o plain | head -5
```

- Tab-separated values, no header

### 26.6 List calendars (quiet = paths)

```bash
fm calendar list -q
```

- One calendar path per line, nothing else

### 26.7 List calendars (custom fields)

```bash
fm calendar list --fields "name,path,description"
```

- Should show all 3 specified columns

### 26.8 List calendars (invalid field)

```bash
fm calendar list --fields "name,bogus"
```

- Should error with: unknown field "bogus" (available: ...)
- Exit code: 1

### 26.9 Create and delete calendar (dry-run)

```bash
fm calendar create "Test-Integration-Cal" --dry-run
```

- Should print a dry-run message about creating the calendar to stderr
- Should NOT actually create the calendar
- Should not require CalDAV auth or server access in dry-run mode
- Exit code: 0

### 26.10 Create calendar with unsafe name

```bash
fm calendar create "../Bad-Cal" --dry-run
fm calendar create "Bad/Cal" --dry-run
```

- Should reject the name before any CalDAV request
- Should error about unsafe or reserved path characters in the calendar name
- Exit code: 1

### 26.11 Create and delete calendar (real)

```bash
# Create
fm calendar create "Test-Integration-Cal"

# Verify it exists
fm calendar list -o json | jq '.[] | select(.name == "Test-Integration-Cal")'

# Delete (with force to skip prompt)
fm calendar delete "Test-Integration-Cal" --force

# Verify it's gone
fm calendar list -o json | jq '.[] | select(.name == "Test-Integration-Cal")'
```

- Create should print a success message to stderr
- Delete should print a success message to stderr

### 26.12 Delete calendar (confirmation prompt, type "n")

```bash
fm calendar create "Test-Delete-Cal-Confirm"
fm calendar delete "Test-Delete-Cal-Confirm"
# Type "n" at the prompt
```

- Should prompt for confirmation before deleting
- Typing "n" should cancel
- Clean up: `fm calendar delete "Test-Delete-Cal-Confirm" --force`

### 26.13 Delete calendar (non-interactive without --force)

```bash
fm calendar create "Test-Delete-Cal-NonTTY"
echo "" | fm calendar delete "Test-Delete-Cal-NonTTY"
# Should fail
fm calendar delete "Test-Delete-Cal-NonTTY" --force  # clean up
```

- Should error about requiring `--force` in non-interactive mode

### 26.14 Rename by name

```bash
fm calendar create "Test-Rename-Cal-Source"
fm calendar rename "Test-Rename-Cal-Source" "Test-Rename-Cal-Target"
fm calendar list -o json | jq '.[] | select(.name == "Test-Rename-Cal-Target")'
fm calendar delete "Test-Rename-Cal-Target" --force
```

- Should rename the calendar
- stderr should confirm the rename

### 26.15 Rename (dry-run)

```bash
fm calendar rename "Personal" "New Calendar Name" --dry-run
```

- Should print a dry-run message to stderr
- Should NOT rename anything

### 26.16 Rename nonexistent

```bash
fm calendar rename "Nonexistent-Cal-XYZ" "New Name"
```

- Should error: calendar "Nonexistent-Cal-XYZ" not found
- Exit code: 1

---

## 27. Event List

### 27.1 Basic list (default: next 30 days)

```bash
fm event list
```

- Should show events in the default time range
- Default fields: UID, SUMMARY, START, END, LOCATION
- Exit code: 0

### 27.2 List with alias

```bash
fm ev list
```

- Identical output to `fm event list`

### 27.3 List with --calendar filter

```bash
fm event list --calendar "Personal"
```

- Should only show events from the "Personal" calendar

### 27.4 List with --limit

```bash
fm event list --limit 3
```

- Should return at most 3 events

### 27.5 List with --after / --before date range

```bash
fm event list --after "2025-01-01" --before "2025-12-31"
fm event list --after "2025-06-01"
fm event list --before "2025-06-01"
```

- Should filter by date range

### 27.6 List (JSON)

```bash
fm event list -o json --limit 5
```

- Should output a valid JSON array
- Verify: `fm event list -o json --limit 5 | jq 'length'`

### 27.7 List (JSONL)

```bash
fm event list -o jsonl --limit 5
```

- Each line should be a valid JSON object
- Verify: `fm event list -o jsonl --limit 5 | jq -c '.summary'`

### 27.8 List (quiet = UIDs)

```bash
fm event list -q --limit 5
```

- One event UID per line, nothing else

### 27.9 List (custom fields)

```bash
fm event list --fields "uid,summary,start,end,location,status,allDay,path" --limit 5
```

- Should show all specified fields

### 27.10 List (table)

```bash
fm event list -o table --limit 5
```

- Should display aligned columns with header row

### 27.11 List --ascending

```bash
fm event list --limit 3 --ascending --fields "uid,summary,start"
fm event list --limit 3 --fields "uid,summary,start"
```

- Ascending should show oldest first
- Default (descending) should show newest first

### 27.12 List (empty result)

```bash
fm event list --after "2099-01-01" --before "2099-01-02"
```

- Should print "No events found" to stderr
- Stdout should be empty
- Exit code: 0

### 27.13 List (bad date format)

```bash
fm event list --after "not-a-date"
```

- Should error about invalid date format
- Exit code: 1

### 27.14 List (bad calendar name)

```bash
fm event list --calendar "Nonexistent-Calendar-XYZ"
```

- Should error: calendar "Nonexistent-Calendar-XYZ" not found
- Exit code: 1

### 27.15 List without --no-header

```bash
fm event list --limit 3
fm event list --limit 3 --no-header
```

- First command should show header row (UID, SUMMARY, START, etc.)
- Second command should suppress the header row
- Compare output to verify the header is removed

---

## 28. Event Show

### 28.1 Show an event (text output)

```bash
# Get the first event UID
ID=$(fm event list -q --limit 1)
fm event show "$ID"
```

- Should display UID, Summary, Start, End, and other fields
- Exit code: 0

### 28.2 Show (JSON output)

```bash
ID=$(fm event list -q --limit 1)
fm event show "$ID" -o json
```

- Should output valid JSON object
- Verify: `fm event show "$ID" -o json | jq '.uid'`

### 28.3 Show (JSONL output)

```bash
ID=$(fm event list -q --limit 1)
fm event show "$ID" -o jsonl
```

- Should output a single JSON line

### 28.4 Show (nonexistent UID)

```bash
fm event show "nonexistent-uid-xyz-12345"
```

- Should error: event nonexistent-uid-xyz-12345 not found
- Exit code: 1

### 28.5 Show with --calendar (narrowed search)

```bash
ID=$(fm event list -q --calendar "Personal" --limit 1)
fm event show "$ID" --calendar "Personal"
```

- Should find the event searching only in the specified calendar

### 28.6 Show with --fields

```bash
ID=$(fm event list -q --limit 1)
fm event show "$ID" --fields "uid,summary,start,end,description"
```

- Should show only the specified fields

### 28.7 Show all-day event

```bash
# Create a temporary all-day event to test
fm event create --summary "All Day Test" --start "2025-06-15" --end "2025-06-16" --all-day
ID=$(fm event list -q --after "2025-06-14" --before "2025-06-17" | head -1)
fm event show "$ID"
```

- Start line should include "all day" indicator
- Clean up: `fm event delete "$ID" --force`

---

## 29. Event Create

### 29.1 Create event (dry-run)

```bash
fm event create \
  --summary "Test Event" \
  --start "2025-07-01T10:00:00" \
  --end "2025-07-01T11:00:00" \
  --dry-run
```

- Should print a dry-run message to stderr
- Should NOT actually create the event
- Should not require CalDAV auth or server access in dry-run mode
- Exit code: 0

### 29.2 Create event (real), then verify with show, then delete

```bash
fm event create \
  --summary "Integration Test Event - $(date +%s)" \
  --start "2025-07-01T10:00:00" \
  --end "2025-07-01T11:00:00" \
  --location "Conference Room A"

# Get the UID from the output
ID=$(fm event list -q --after "2025-06-30" --before "2025-07-02" | head -1)
fm event show "$ID"

# Clean up
fm event delete "$ID" --force
```

- Create should output the event UID to stdout
- Show should display the event details

### 29.3 Create with --input-json

```bash
fm event create --input-json '{
  "summary": "JSON Event",
  "start": "2025-07-01T14:00:00",
  "end": "2025-07-01T15:00:00",
  "location": "Room B",
  "description": "Created via --input-json"
}' --dry-run
```

- Should show dry-run output
- JSON `start`/`end` should accept the same formats as flag input: RFC3339, `YYYY-MM-DDThh:mm:ss`, `YYYY-MM-DD`
- Exit code: 0

### 29.4 Create with --input-json unknown key

```bash
fm event create --input-json '{
  "summary": "JSON Event",
  "start": "2025-07-01T14:00:00",
  "end": "2025-07-01T15:00:00",
  "bogus": true
}' --dry-run
```

- Should error: `invalid --input-json`
- Error should mention the unknown field
- Exit code: 1

### 29.5 Create --schema

```bash
fm event create --schema
```

- Should print JSON Schema to stdout
- Should NOT require authentication
- Schema should list `summary`, `start`, `end` as required
- Verify: `fm event create --schema | jq '.required'`

### 29.6 Schema via top-level command

```bash
fm schema event create
```

- Should print the same JSON schema as `fm event create --schema`
- Exit code: 0

### 29.7 Create with --calendar

```bash
fm event create \
  --summary "Calendar-Specific Event" \
  --start "2025-07-02T09:00:00" \
  --end "2025-07-02T10:00:00" \
  --calendar "Personal" \
  --dry-run
```

- Should target the specified calendar

### 29.8 Create all-day event

```bash
fm event create \
  --summary "All Day Meeting" \
  --start "2025-07-03" \
  --end "2025-07-04" \
  --all-day \
  --dry-run
```

- Should accept YYYY-MM-DD format for all-day events
- Exit code: 0

### 29.9 Create with missing --summary

```bash
fm event create \
  --start "2025-07-01T10:00:00" \
  --end "2025-07-01T11:00:00"
```

- Should error: --summary is required
- Exit code: 1

### 29.10 Create with missing --start or --end

```bash
fm event create --summary "Missing Start"
# Should error: --start is required

fm event create --summary "Missing End" --start "2025-07-01T10:00:00"
# Should error: --end is required
```

- Exit code: 1 for both

### 29.11 Create with invalid date format

```bash
fm event create \
  --summary "Bad Date" \
  --start "not-a-date" \
  --end "2025-07-01T11:00:00"
```

- Should error about invalid --start format
- Exit code: 1

### 29.12 Create with description from stdin

```bash
echo "Description from stdin" | fm event create \
  --summary "Stdin Desc Test" \
  --start "2025-07-01T10:00:00" \
  --end "2025-07-01T11:00:00" \
  --dry-run
```

- Should use "Description from stdin" as the event description
- Exit code: 0

---

## 30. Event Update

### 30.1 Update summary (dry-run)

```bash
# Create a temporary event
ID=$(fm event create \
  --summary "Update Test Original" \
  --start "2025-08-01T10:00:00" \
  --end "2025-08-01T11:00:00")

fm event update "$ID" --summary "Update Test Modified" --dry-run
```

- Should print a dry-run message showing the intended change
- Should NOT modify the event
- Clean up: `fm event delete "$ID" --force`

### 30.2 Update summary (real), verify with show

```bash
ID=$(fm event create \
  --summary "Update Real Test" \
  --start "2025-08-01T10:00:00" \
  --end "2025-08-01T11:00:00")

fm event update "$ID" --summary "Updated Summary"
fm event show "$ID"
```

- Show should display "Updated Summary" as the summary
- Clean up: `fm event delete "$ID" --force`

### 30.3 Partial update (only location)

```bash
ID=$(fm event create \
  --summary "Partial Update Test" \
  --start "2025-08-02T10:00:00" \
  --end "2025-08-02T11:00:00")

fm event update "$ID" --location "New Location"
fm event show "$ID" --fields "summary,location"
```

- Summary should remain "Partial Update Test"
- Location should be "New Location"
- Clean up: `fm event delete "$ID" --force`

### 30.4 Update with --input-json

```bash
ID=$(fm event create \
  --summary "JSON Update Test" \
  --start "2025-08-03T10:00:00" \
  --end "2025-08-03T11:00:00")

fm event update "$ID" --input-json '{
  "summary": "JSON Updated",
  "location": "Updated Room"
}' --dry-run
```

- Should show dry-run output
- JSON `start`/`end` should accept the same formats as flag input when included
- Clean up: `fm event delete "$ID" --force`

### 30.5 Update with --input-json unknown key

```bash
ID=$(fm event create \
  --summary "JSON Update Test" \
  --start "2025-08-03T10:00:00" \
  --end "2025-08-03T11:00:00")

fm event update "$ID" --input-json '{
  "summary": "JSON Updated",
  "bogus": true
}' --dry-run
```

- Should error: `invalid --input-json`
- Error should mention the unknown field
- Clean up: `fm event delete "$ID" --force`

### 30.6 Update --schema

```bash
fm event update --schema
```

- Should print JSON Schema to stdout
- Schema should have NO required fields (partial update)
- Verify: `fm event update --schema | jq 'has("required")'` should be false

### 30.7 Update nonexistent UID

```bash
fm event update "nonexistent-uid-xyz-12345" --summary "Nope"
```

- Should error about event not found
- Exit code: 1

---

## 31. Event Delete

### 31.1 Delete (dry-run)

```bash
ID=$(fm event create \
  --summary "Delete Dry Run Test" \
  --start "2025-09-01T10:00:00" \
  --end "2025-09-01T11:00:00")

fm event delete "$ID" --dry-run
```

- Should print a dry-run message to stderr
- Should NOT delete the event
- Clean up: `fm event delete "$ID" --force`

### 31.2 Delete with --force

```bash
ID=$(fm event create \
  --summary "Delete Force Test" \
  --start "2025-09-01T10:00:00" \
  --end "2025-09-01T11:00:00")

fm event delete "$ID" --force
```

- Should delete the event without prompting
- `fm event show "$ID"` should now fail with not found

### 31.3 Delete (confirmation prompt, type "n")

```bash
ID=$(fm event create \
  --summary "Delete Confirm Test" \
  --start "2025-09-02T10:00:00" \
  --end "2025-09-02T11:00:00")

fm event delete "$ID"
# Type "n" at the prompt
```

- Should prompt for confirmation
- Typing "n" should cancel
- Clean up: `fm event delete "$ID" --force`

### 31.4 Delete (non-interactive without --force)

```bash
ID=$(fm event create \
  --summary "Delete NonTTY Test" \
  --start "2025-09-03T10:00:00" \
  --end "2025-09-03T11:00:00")

echo "" | fm event delete "$ID"
# Should fail
```

- Should error about requiring `--force` in non-interactive mode
- Clean up: `fm event delete "$ID" --force`

### 31.5 Delete multiple UIDs

```bash
ID1=$(fm event create \
  --summary "Delete Multi 1" \
  --start "2025-09-04T10:00:00" \
  --end "2025-09-04T11:00:00")

ID2=$(fm event create \
  --summary "Delete Multi 2" \
  --start "2025-09-04T14:00:00" \
  --end "2025-09-04T15:00:00")

fm event delete "$ID1" "$ID2" --dry-run
```

- Should print a dry-run message for each UID
- Clean up: `fm event delete "$ID1" "$ID2" --force`

---

## 32. Event Import and Export

### 32.1 Export event to stdout

```bash
ID=$(fm event list -q --limit 1)
fm event export "$ID"
```

- Should output iCalendar (.ics) content to stdout
- Content should start with `BEGIN:VCALENDAR`
- Exit code: 0

### 32.2 Export to file

```bash
ID=$(fm event list -q --limit 1)
fm event export "$ID" > /tmp/test-export.ics
cat /tmp/test-export.ics
rm /tmp/test-export.ics
```

- File should contain valid iCalendar data

### 32.3 Export nonexistent UID

```bash
fm event export "nonexistent-uid-xyz-12345"
```

- Should error about event not found
- Exit code: 1

### 32.4 Import .ics file (dry-run)

```bash
cat > /tmp/test-import.ics << 'ICS'
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//Test//EN
BEGIN:VEVENT
UID:test-import-integration-12345
DTSTART:20250701T100000
DTEND:20250701T110000
SUMMARY:Imported Event Test
END:VEVENT
END:VCALENDAR
ICS
fm event import /tmp/test-import.ics --dry-run
rm /tmp/test-import.ics
```

- Should print a dry-run message to stderr
- Should NOT import anything
- Should parse the ICS locally and fail early if malformed, without requiring CalDAV auth
- Exit code: 0

### 32.5 Import .ics file (real), verify with show

```bash
cat > /tmp/test-import.ics << 'ICS'
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//Test//EN
BEGIN:VEVENT
UID:test-import-real-12345
DTSTART:20250801T100000
DTEND:20250801T110000
SUMMARY:Real Imported Event
END:VEVENT
END:VCALENDAR
ICS
ID=$(fm event import /tmp/test-import.ics)
echo "Imported: $ID"
fm event show "$ID"
rm /tmp/test-import.ics
```

- Should output the imported event UID
- Show should display the event details
- Clean up: `fm event delete "$ID" --force`

### 32.6 Import with --calendar

```bash
cat > /tmp/test-import-cal.ics << 'ICS'
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//Test//EN
BEGIN:VEVENT
UID:test-import-cal-12345
DTSTART:20250801T140000
DTEND:20250801T150000
SUMMARY:Calendar-Specific Import
END:VEVENT
END:VCALENDAR
ICS
fm event import /tmp/test-import-cal.ics --calendar "Personal" --dry-run
rm /tmp/test-import-cal.ics
```

- Should target the specified calendar in dry-run output

### 32.7 Import with path traversal

```bash
fm event import ../evil.ics
```

- Should error: invalid file path
- Exit code: 1

### 32.8 Round-trip: create → export → delete → import → show

```bash
# Create
ID=$(fm event create \
  --summary "Round Trip Test" \
  --start "2025-10-01T10:00:00" \
  --end "2025-10-01T11:00:00" \
  --location "Room 42" \
  --description "Testing round trip")

# Export
fm event export "$ID" > /tmp/round-trip.ics

# Delete
fm event delete "$ID" --force

# Import
NEW_ID=$(fm event import /tmp/round-trip.ics)

# Show and verify fields match
fm event show "$NEW_ID" --fields "summary,start,end,location,description"

# Clean up
fm event delete "$NEW_ID" --force
rm /tmp/round-trip.ics
```

- Summary, start, end, location, description should match the original event

---

## 33. Event Description from Stdin

### 33.1 Create event with stdin description

```bash
echo "Meeting agenda from stdin" | fm event create \
  --summary "Stdin Description Test" \
  --start "2025-07-10T10:00:00" \
  --end "2025-07-10T11:00:00" \
  --dry-run
```

- Should use "Meeting agenda from stdin" as the event description
- Exit code: 0

### 33.2 Stdin description NOT read when --description provided

```bash
echo "Should be ignored" | fm event create \
  --summary "Explicit Desc Test" \
  --start "2025-07-10T10:00:00" \
  --end "2025-07-10T11:00:00" \
  --description "Explicit description" \
  --dry-run
```

- Should use "Explicit description", not "Should be ignored"

### 33.3 Stdin description NOT read when --input-json provided

```bash
echo "Should be ignored" | fm event create --input-json '{
  "summary": "JSON overrides stdin",
  "start": "2025-07-10T10:00:00",
  "end": "2025-07-10T11:00:00"
}' --dry-run
```

- Should use the JSON input, not stdin

---

## 34. Calendar/Event Output Formats and Pipes

### 34.1 Pipe calendar JSON to jq

```bash
fm calendar list -o json | jq '.[].name'
```

- Should produce clean jq output with calendar names

### 34.2 Pipe event JSON to jq

```bash
fm event list -o json --limit 5 | jq '.[].summary'
```

- Should produce clean jq output with event summaries

### 34.3 Pipe event JSONL to jq

```bash
fm event list -o jsonl --limit 5 | jq -c '{uid: .uid, summary: .summary}'
```

- Should produce one JSON object per line

### 34.4 Pipe event quiet UIDs to while-read loop

```bash
fm event list -q --limit 3 | while read uid; do
  echo "--- $uid ---"
  ./fastmail event show "$uid" | head -5
  echo
done
```

- Should show details of each event

### 34.5 Calendar list --no-header

```bash
fm calendar list --no-header
```

- Should output table rows without the NAME/DESCRIPTION header line
- Compare with `fm calendar list` (which has the header)

### 34.6 Event list --no-header

```bash
fm event list --limit 3 --no-header
```

- Should output event rows without the header line

---

## 35. Recurring Events

These tests verify that recurring events display and round-trip correctly against a real CalDAV server. Since `event create` does not support a `--recurrence` flag, recurring events are created by importing .ics files with RRULE properties.

### 35.1 Import recurring event, show it, verify recurrence line

```bash
cat > /tmp/test-recurring.ics << 'ICS'
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//Test//EN
BEGIN:VEVENT
UID:test-recurring-weekly-12345
DTSTART:20250804T090000
DTEND:20250804T093000
SUMMARY:Weekly Standup Recurrence Test
RRULE:FREQ=WEEKLY;COUNT=4
END:VEVENT
END:VCALENDAR
ICS
ID=$(fm event import /tmp/test-recurring.ics)
rm /tmp/test-recurring.ics

fm event show "$ID"
```

- Show output should include a "Recurrence:" line (e.g., `Recurrence: Every week`)
- Exit code: 0
- Clean up: `fm event delete "$ID" --force`

### 35.2 Show recurring event (JSON), verify recurRule and recurring fields

```bash
cat > /tmp/test-recurring-json.ics << 'ICS'
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//Test//EN
BEGIN:VEVENT
UID:test-recurring-daily-12345
DTSTART:20250801T100000
DTEND:20250801T103000
SUMMARY:Daily Recurrence JSON Test
RRULE:FREQ=DAILY;COUNT=5
END:VEVENT
END:VCALENDAR
ICS
ID=$(fm event import /tmp/test-recurring-json.ics)
rm /tmp/test-recurring-json.ics

fm event show "$ID" -o json | jq '{recurRule: .recurRule, recurring: .recurring}'
```

- `recurRule` should be a string like `"FREQ=DAILY;COUNT=5"`
- `recurring` should be `true`
- Clean up: `fm event delete "$ID" --force`

### 35.3 Export recurring event, verify RRULE in .ics output

```bash
cat > /tmp/test-recurring-export.ics << 'ICS'
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//Test//EN
BEGIN:VEVENT
UID:test-recurring-monthly-12345
DTSTART:20250801T120000
DTEND:20250801T130000
SUMMARY:Monthly Recurrence Export Test
RRULE:FREQ=MONTHLY;COUNT=3
END:VEVENT
END:VCALENDAR
ICS
ID=$(fm event import /tmp/test-recurring-export.ics)
rm /tmp/test-recurring-export.ics

fm event export "$ID" | grep "RRULE"
```

- Output should contain an `RRULE:FREQ=MONTHLY;COUNT=3` line (or equivalent)
- Clean up: `fm event delete "$ID" --force`

### 35.4 Round-trip: import recurring → export → delete → import → show (recurrence preserved)

```bash
# Import
cat > /tmp/test-recurring-roundtrip.ics << 'ICS'
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//Test//EN
BEGIN:VEVENT
UID:test-recurring-roundtrip-12345
DTSTART:20251006T140000
DTEND:20251006T150000
SUMMARY:Round Trip Recurrence Test
LOCATION:Room 42
RRULE:FREQ=WEEKLY;BYDAY=MO;COUNT=8
END:VEVENT
END:VCALENDAR
ICS
ID=$(fm event import /tmp/test-recurring-roundtrip.ics)
rm /tmp/test-recurring-roundtrip.ics

# Export
fm event export "$ID" > /tmp/recurring-round-trip.ics

# Verify RRULE is in export
grep "RRULE" /tmp/recurring-round-trip.ics

# Delete
fm event delete "$ID" --force

# Import from exported file
NEW_ID=$(fm event import /tmp/recurring-round-trip.ics)

# Show and verify recurrence survived
fm event show "$NEW_ID" -o json | jq '{recurRule: .recurRule, recurring: .recurring}'

# Clean up
fm event delete "$NEW_ID" --force
rm /tmp/recurring-round-trip.ics
```

- After re-import, JSON output should have `recurring: true` and `recurRule` containing `"FREQ=WEEKLY"`
- Summary, start, end, location should match the original event

---

## 36. Todo

These tests verify CalDAV VTODO support. Fastmail stores todos in CalDAV calendar collections; use `--calendar` to target a specific collection when needed. The canonical command is `todo`; `task` is an alias.

### 36.1 List todos (default: active only)

```bash
fm todo list
```

- Should list active todos only
- Completed and cancelled todos should be excluded by default
- Empty results should leave stdout empty and print "No todos found" to stderr
- Exit code: 0

### 36.2 List todos with alias

```bash
fm task list
```

- Should behave the same as `fm todo list`
- Exit code: 0

### 36.3 List todos with --all

```bash
fm todo list --all
```

- Should include active, completed, and cancelled todos
- Exit code: 0

### 36.4 List todos with --status

```bash
fm todo list --status COMPLETED
fm todo list --status NEEDS-ACTION
```

- Should filter by status
- `--status COMPLETED` should include completed todos even though the default list is active-only
- Exit code: 0

### 36.5 List todos with due filters

```bash
fm todo list --due-before "2030-01-01"
fm todo list --due-after "2025-01-01" --due-before "2030-01-01"
```

- Should include only todos with due dates in the requested range
- Undated todos should not appear when a due filter is set
- Exit code: 0

### 36.6 List todos (JSON, JSONL, quiet, custom fields)

```bash
fm todo list -o json --fields "uid,summary,due,status,percentComplete" | jq .
fm todo list -o jsonl --fields "uid,summary" | jq -c .
fm todo list -q
fm todo list --fields "summary,due,status"
```

- JSON should be a valid array
- JSONL should be one object per line
- Quiet output should print UIDs only
- Custom fields should limit the output columns/properties

### 36.7 Create todo (dry-run, no auth/server required)

```bash
fm todo create \
  --summary "Integration Todo Dry Run" \
  --due "2026-05-12" \
  --description "Dry-run todo" \
  --dry-run
```

- Should print a dry-run message to stderr
- Should not require CalDAV auth or server access in dry-run mode
- Exit code: 0

### 36.8 Create todo (real), show, update, complete, delete

```bash
ID=$(fm todo create \
  --summary "Integration Todo - $(date +%s)" \
  --due "2026-05-12" \
  --description "Created by manual integration test" \
  --priority 3 \
  --percent-complete 0)

fm todo show "$ID"
fm todo update "$ID" --summary "Integration Todo Updated" --percent-complete 40
fm todo show "$ID" --fields "summary,percentComplete,status,due"
fm todo complete "$ID"
fm todo show "$ID" -o json | jq '{status: .status, percentComplete: .percentComplete, completed: .completed}'
fm todo delete "$ID" --force
```

- Create should print the new todo UID to stdout
- Update should preserve unspecified fields
- Complete should set `status` to `COMPLETED`, `percentComplete` to `100`, and populate `completed`
- Delete should remove the todo

### 36.9 Create todo with --input-json

```bash
fm todo create --input-json '{
  "summary": "JSON Todo",
  "due": "2026-05-12",
  "status": "NEEDS-ACTION",
  "priority": 5,
  "percentComplete": 0,
  "categories": ["integration", "todo"]
}' --dry-run
```

- Should show dry-run output
- Unknown JSON keys should be rejected
- Date strings should accept RFC3339, `YYYY-MM-DDTHH:MM:SS`, and `YYYY-MM-DD`

### 36.10 Update todo with --input-json

```bash
fm todo update "todo-placeholder" --input-json '{
  "summary": "Updated JSON Todo",
  "percentComplete": 0
}' --dry-run
```

- Should show dry-run output
- `percentComplete: 0` should be accepted and represented as an explicit patch value
- Unknown JSON keys should be rejected

### 36.11 Todo schemas

```bash
fm todo create --schema
fm todo update --schema
fm schema todo create
fm schema task update
```

- Each should print JSON schema without requiring authentication
- Top-level `schema` should work through both canonical command and alias

### 36.12 Complete todo (dry-run)

```bash
fm todo complete "todo-placeholder" --dry-run
```

- Should print "Would complete todo todo-placeholder" to stderr
- Should not require CalDAV auth or server access in dry-run mode

### 36.13 Delete todo (confirmation prompt, type "n")

```bash
ID=$(fm todo create --summary "Delete Prompt Todo")
fm todo delete "$ID"
# Type: n
fm todo show "$ID"
fm todo delete "$ID" --force
```

- First delete should ask for confirmation and cancel
- Todo should still exist after cancellation
- Force delete should remove it

### 36.14 Delete todo (non-interactive without --force)

```bash
ID=$(fm todo create --summary "Noninteractive Delete Todo")
printf '' | fm todo delete "$ID"
fm todo delete "$ID" --force
```

- Non-interactive delete without `--force` should fail
- Error should tell the user to use `--force`

### 36.15 Import VTODO .ics (dry-run)

```bash
cat > /tmp/test-todo-import.ics << 'ICS'
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//Test//EN
BEGIN:VTODO
UID:test-todo-import-12345
DTSTAMP:20260506T120000Z
SUMMARY:Imported Todo Test
DUE;VALUE=DATE:20260512
STATUS:NEEDS-ACTION
END:VTODO
END:VCALENDAR
ICS
fm todo import /tmp/test-todo-import.ics --dry-run
rm /tmp/test-todo-import.ics
```

- Should print a dry-run message to stderr
- Should parse the ICS locally and fail early if malformed, without requiring CalDAV auth
- Should not import anything

### 36.16 Import/export VTODO round-trip

```bash
cat > /tmp/test-todo-real.ics << 'ICS'
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//Test//EN
BEGIN:VTODO
UID:test-todo-real-12345
DTSTAMP:20260506T120000Z
SUMMARY:Real Imported Todo
DUE;VALUE=DATE:20260512
STATUS:NEEDS-ACTION
PERCENT-COMPLETE:0
END:VTODO
END:VCALENDAR
ICS

ID=$(fm todo import /tmp/test-todo-real.ics)
fm todo show "$ID"
fm todo export "$ID" > /tmp/test-todo-export.ics
grep "BEGIN:VTODO" /tmp/test-todo-export.ics
fm todo delete "$ID" --force
rm /tmp/test-todo-real.ics /tmp/test-todo-export.ics
```

- Import should output the todo UID
- Show should display the imported todo
- Export should contain `BEGIN:VTODO`
- Cleanup should delete the imported todo

### 36.17 Import rejects non-VTODO .ics

```bash
cat > /tmp/test-todo-bad.ics << 'ICS'
BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:not-a-todo
SUMMARY:Not A Todo
END:VEVENT
END:VCALENDAR
ICS
fm todo import /tmp/test-todo-bad.ics --dry-run
rm /tmp/test-todo-bad.ics
```

- Should fail with an error mentioning no VTODO found
- Exit code: 1

### 36.18 Import with path traversal

```bash
fm todo import ../evil.ics
```

- Should error: invalid file path
- Exit code: 1

---

## 37. Contacts

These tests verify CardDAV vCard contact support. The canonical command is `contacts`; `contact` is an alias. Use `--address-book` to target a specific address book when needed.

### 37.1 List contacts

```bash
fm contacts list
```

- Should list contacts from address books
- Empty address books should leave stdout empty and print "No contacts found" to stderr
- Exit code: 0

### 37.2 List contacts with alias

```bash
fm contact list
```

- Should behave the same as `fm contacts list`
- Exit code: 0

### 37.3 List contacts (JSON, JSONL, quiet, custom fields)

```bash
fm contacts list -o json --fields "id,fullName,emails,phones" | jq .
fm contacts list -o jsonl --fields "id,fullName" | jq -c .
fm contacts list -q
fm contacts list --fields "fullName,emails"
```

- JSON should be a valid array
- JSONL should be one object per line
- Quiet output should print contact IDs only
- Custom fields should limit the output columns/properties

### 37.4 Show contact

```bash
fm contacts show contact-alice
fm contacts show contact-alice -o json
fm contacts show contact-alice --fields "id,fullName,emails"
```

- Should accept a stable contact ID or path
- JSON output should include full contact details
- Custom fields should limit output

### 37.5 Contact with multiple emails and phones

```bash
fm contacts show contact-multi -o json | jq '{emails, phones}'
```

- Should preserve multiple email addresses and phone numbers
- Exit code: 0

### 37.6 Create contact (dry-run, no auth/server required)

```bash
fm contacts create \
  --given-name Alice \
  --family-name Example \
  --email alice@example.test \
  --dry-run
```

- Should print a dry-run message to stderr
- Should not require CardDAV auth or server access in dry-run mode
- Exit code: 0

### 37.7 Create contact (real), show, update, delete

```bash
ID=$(fm contacts create \
  --given-name Alice \
  --family-name Example \
  --email alice@example.test \
  --phone "+1-555-0201")

fm contacts show "$ID"
fm contacts update "$ID" --given-name Alicia
fm contacts show "$ID" --fields "givenName,familyName,emails"
fm contacts delete "$ID" --force
```

- Create should print the new contact ID to stdout
- Update should preserve unspecified fields
- Delete should remove the contact

### 37.8 Create contact with --input-json

```bash
fm contacts create --input-json '{
  "givenName": "JSON",
  "familyName": "Contact",
  "emails": ["json@example.test"],
  "phones": ["+1-555-0202"]
}' --dry-run
```

- Should show dry-run output
- Unknown JSON keys should be rejected

### 37.9 Update contact with --input-json

```bash
fm contacts update "contact-placeholder" --input-json '{
  "givenName": "Updated JSON",
  "emails": []
}' --dry-run
```

- Should show dry-run output
- Empty arrays should be accepted as explicit replacements
- Unknown JSON keys should be rejected

### 37.10 Contact schemas

```bash
fm contacts create --schema
fm contacts update --schema
fm schema contacts create
fm schema contact update
```

- Each should print JSON schema without requiring authentication
- Top-level `schema` should work through both canonical command and alias

### 37.11 Import vCard (dry-run)

```bash
cat > /tmp/test-contact-import.vcf << 'VCF'
BEGIN:VCARD
VERSION:4.0
UID:test-contact-import-12345
FN:Imported Contact
N:Contact;Imported;;;
EMAIL:imported@example.test
END:VCARD
VCF
fm contacts import /tmp/test-contact-import.vcf --dry-run
rm /tmp/test-contact-import.vcf
```

- Should print a dry-run message to stderr
- Should parse the VCF locally and fail early if malformed, without requiring CardDAV auth
- Should not import anything

### 37.12 Import/export vCard round-trip

```bash
cat > /tmp/test-contact-real.vcf << 'VCF'
BEGIN:VCARD
VERSION:4.0
UID:test-contact-real-12345
FN:Real Imported Contact
N:Contact;Real Imported;;;
EMAIL:real-imported@example.test
END:VCARD
VCF

ID=$(fm contacts import /tmp/test-contact-real.vcf)
fm contacts show "$ID"
fm contacts export "$ID" > /tmp/test-contact-export.vcf
grep "BEGIN:VCARD" /tmp/test-contact-export.vcf
fm contacts delete "$ID" --force
rm /tmp/test-contact-real.vcf /tmp/test-contact-export.vcf
```

- Import should output the contact ID
- Show should display the imported contact
- Export should contain `BEGIN:VCARD`
- Cleanup should delete the imported contact

### 37.13 Delete contact (confirmation prompt, type "n")

```bash
ID=$(fm contacts create --given-name Delete --family-name Prompt --email delete-prompt@example.test)
fm contacts delete "$ID"
# Type: n
fm contacts show "$ID"
fm contacts delete "$ID" --force
```

- First delete should ask for confirmation and cancel
- Contact should still exist after cancellation
- Force delete should remove it

### 37.14 Delete contact (non-interactive without --force)

```bash
ID=$(fm contacts create --given-name Noninteractive --family-name Delete --email noninteractive-delete@example.test)
printf '' | fm contacts delete "$ID"
fm contacts delete "$ID" --force
```

- Non-interactive delete without `--force` should fail
- Error should tell the user to use `--force`

### 37.15 Import rejects non-vCard data

```bash
cat > /tmp/test-contact-bad.vcf << 'VCF'
BEGIN:VCALENDAR
VERSION:2.0
END:VCALENDAR
VCF
fm contacts import /tmp/test-contact-bad.vcf --dry-run
rm /tmp/test-contact-bad.vcf
```

- Should fail with an error mentioning vCard
- Exit code: 1

### 37.16 Import with path traversal

```bash
fm contacts import ../evil.vcf
```

- Should error: invalid file path
- Exit code: 1

### 37.17 Invalid contact identifier

```bash
fm contacts show "../evil"
fm contacts show "contact?x=1"
fm contacts show "contact#frag"
fm contacts show "contact%252e"
```

- Should reject traversal, query parameters, fragments, and percent-encoded identifiers
- Exit code: 1

### 37.18 Bad app password for contacts

```bash
FASTMAIL_APP_PASSWORD=bad fm contacts list
```

- Should fail with a CardDAV/CalDAV authentication error
- Should not print the app password
- Exit code: 1

---

## 38. Address Books

These tests verify CardDAV address book container support. The canonical command is `address-book`; `ab` is an alias. Address books hold contacts and can be referenced by path, display name, or path identifier where practical.

### 38.1 List address books

```bash
fm address-book list
```

- Should list existing address books, including the default contacts address book
- Empty address book lists should leave stdout empty and print "No address books found" to stderr
- Exit code: 0

### 38.2 List address books with alias

```bash
fm ab list
```

- Should behave the same as `fm address-book list`
- Exit code: 0

### 38.3 List address books (JSON, JSONL, quiet, custom fields)

```bash
fm address-book list -o json --fields "id,name,path,description" | jq .
fm address-book list -o jsonl --fields "name,path" | jq -c .
fm address-book list -q
fm address-book list --fields "name,path"
```

- JSON should be a valid array
- JSONL should be one object per line
- Quiet output should print stable address book paths only
- Custom fields should limit the output columns/properties, including the stable path identifier `id`

### 38.4 Create address book (dry-run, no auth/server required)

```bash
fm address-book create "Team Contacts" --dry-run
```

- Should print a dry-run message to stderr
- Should not require CardDAV auth or server access in dry-run mode
- Exit code: 0

### 38.5 Create address book (real)

```bash
BOOK=$(fm address-book create "Team Contacts")
fm address-book list --fields "name,path"
```

- Create should print the new address book path to stdout
- List should show the new address book
- Exit code: 0

### 38.6 Rename address book

```bash
BOOK=$(fm address-book create "Team Contacts")
fm address-book rename "$BOOK" "Clients"
fm address-book list --fields "name,path"
```

- Rename should accept a stable path
- List should show the new display name while preserving the path
- Exit code: 0

### 38.7 Rename address book (dry-run)

```bash
fm address-book rename Clients "Client Contacts" --dry-run
```

- Should print a dry-run message to stderr
- Should not require CardDAV auth or server access in dry-run mode
- Exit code: 0

### 38.8 Delete address book (non-interactive without --force)

```bash
BOOK=$(fm address-book create "Delete Prompt Address Book")
printf '' | fm address-book delete "$BOOK"
fm address-book delete "$BOOK" --force
```

- Non-interactive delete without `--force` should fail
- Error should tell the user to use `--force`
- Force delete should remove the address book

### 38.9 Delete address book by identifier

```bash
BOOK=$(fm address-book create "Team Contacts")
fm address-book rename "$BOOK" "Clients"
fm address-book delete team-contacts --force
```

- Delete should accept the stable path identifier
- Exit code: 0

### 38.10 Invalid address book names and identifiers

```bash
fm address-book create "../Unsafe"
fm address-book rename "../Unsafe" "Safe" --dry-run
fm address-book delete "team?x=1" --force
```

- Should reject traversal, query parameters, fragments, percent-encoded names, path separators in names, and control characters
- Exit code: 1

### 38.11 Bad app password for address books

```bash
FASTMAIL_APP_PASSWORD=bad fm address-book list
```

- Should fail with a CardDAV/CalDAV authentication error
- Should not print the app password
- Exit code: 1

### 38.12 Delete address book (confirmation prompt, type "n")

```bash
BOOK=$(fm address-book create "TTY Cancel Address Book")
fm address-book delete "$BOOK"
# Type: n
fm address-book list --fields "path,name" | grep "$BOOK"
fm address-book delete "$BOOK" --force
```

- First delete should ask for confirmation and cancel
- Address book should still exist after cancellation
- Force delete should remove it
