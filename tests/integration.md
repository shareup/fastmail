# Manual Integration Test Suite

Run these commands against a real Fastmail account to verify the CLI works end-to-end. Prerequisites:

- A Fastmail account with some emails in the inbox
- A **read-only** API token (for read tests)
- A **read-write** API token with submission permission (for send tests)

Generate tokens at: https://app.fastmail.com/settings/security/tokens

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
```

- All should print the same help text as the --help flag equivalents and exit 0

### 23.7 Help command with aliases

```bash
fm help mail
fm help folder
fm help cal
fm help contact
```

- All should print help for the aliased resource and exit 0

### 23.8 Help command with unknown command

```bash
fm help nonexistent
```

- Should error: "unknown command: nonexistent"
- Exit code: 1

### 23.9 Schema command

```bash
fm schema email send
```

- Should print the same JSON schema as `fm email send --schema`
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
- Exit code: 1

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
