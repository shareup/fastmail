# fastmail CLI Development Guidelines

A full-featured CLI for accessing Fastmail email, calendar, and contacts via the JMAP protocol. Written in Go, designed for both humans and AI agents.

## Core Philosophy

1. **Do one thing well** — Each command has a single, clear purpose
2. **Composability** — Output is pipeable; accept stdin where sensible
3. **Least surprise** — Behave like other Unix tools users already know
4. **Silence is golden** — Don't output unnecessary information on success
5. **Fail fast and loud** — Report errors immediately with clear messages
6. **Test-driven development** — Always write failing tests first, then implement
7. **Agents are first-class** — Every command must be predictable and machine-readable

## Development Method

### Red-Green TDD

Every feature follows this cycle strictly:

1. **Red** — Write a failing test that defines the desired behavior
2. **Green** — Write the minimum code to make the test pass
3. **Refactor** — Clean up while keeping tests green

Never write production code without a failing test first. Tests define the specification.

### Testing Requirements

- Unit tests for all business logic
- Mock the JMAP client for command tests
- Test error cases (auth failures, network errors, invalid input)
- Test empty results
- Test misaligned data between related API calls
- Test non-TTY behavior (piped input/output)

```go
// Mock client for testing
type mockClient struct {
    mailboxes []jmap.Mailbox
    err       error
}

// Testable function signature — commands accept interfaces, not concrete clients
func runMailList(client MailClient, out io.Writer) error
```

## Command Structure

Follow the pattern: `fastmail <resource> <action> [arguments] [flags]`

### Top-Level Utility Commands

| Command | Description |
|---------|-------------|
| `help [command...]` | Show help for any command (equivalent to `<command> --help`) |
| `schema <command...>` | Show JSON schema for a command (equivalent to `<command> --schema`) |

These exist so an AI agent can discover commands and schemas without needing access to the underlying commands themselves. Both resolve the command path in the Cobra tree automatically — no maintenance needed when adding new commands or `--schema` flags.

### Resources and Aliases

| Canonical | Alias | Description |
|-----------|-------|-------------|
| `email` | `mail` | Email operations |
| `calendar` | `cal` | Calendar operations |
| `contacts` | `contact` | Contact operations |

```bash
fastmail email list
fastmail mail list          # alias — identical behavior
fastmail calendar list
fastmail cal list           # alias
fastmail contacts list
fastmail contact list       # alias
```

### Naming Rules

- Use **singular** resource names except where the plural is more natural (`contacts`)
- Always require explicit actions: `email list`, not `email` defaulting to list
- Use lowercase for commands
- Use hyphens for multi-word commands: `mark-read`, not `markRead`
- Subcommands are nouns (`email`, `contacts`) or verbs (`sync`)

## Authentication

### JMAP API Tokens

Fastmail uses Bearer token authentication with the JMAP protocol. Users generate API tokens via Fastmail Settings > Privacy & Security > Manage API tokens.

### Token Permissions

Fastmail API tokens have two orthogonal dimensions:

1. **Read-only access** toggle — when enabled, sets `isReadOnly: true` on the JMAP account, blocking all `/set` calls regardless of capability
2. **Scopes** — checkboxes controlling which JMAP capabilities the token includes

#### Read-only toggle

| Read-only | Effect |
|-----------|--------|
| Off | Full read-write access to all checked scopes |
| On | Read-only access — all query/get methods work, all set/create/destroy methods fail with `accountReadOnly` |

#### Scopes (capabilities)

| Scope | Capability | Commands enabled |
|-------|------------|------------------|
| Email | `urn:ietf:params:jmap:mail` | `mailbox list`, `mailbox create`, `mailbox delete`, `mailbox rename`, `email list`, `email show`, `email count`, `email create`, `email import`, `email move`, `email mark-read`, `email mark-unread`, `email flag`, `email delete`, `email download`, `email upload` |
| Email submission | `urn:ietf:params:jmap:submission` | `email send`, `email reply`, `email forward`, `identity list` |

Note: Email submission requires Email to also be checked.

With **Read-only off** and only **Email** checked (no Email submission), a token can create drafts, move, delete, and modify emails — but cannot send. This is ideal for agents that need to manage email without the ability to send as the user.

The CLI **must only request capabilities actually needed** for the current operation. This is enforced at the JMAP client level:

- `Client.CallMethods()` — sends `core` + `mail` only (used by all mail read and write operations)
- `Client.CallMethodsWithSubmission()` — sends `core` + `mail` + `submission` (used only by `SendEmail`)

### Credential Storage

Credentials are stored in `~/.fastmail/config.toml` using TOML format. Accounts are keyed by email address:

```toml
default = "user@fastmail.com"

[accounts."user@fastmail.com"]
token = "fmu1-xxxxxxxx"
username = "user@fastmail.com"

[accounts."work@company.com"]
token = "fmu1-yyyyyyyy"
username = "work@company.com"
```

`fastmail auth login` prompts for email and token, then stores the account keyed by the email address. The first account becomes the default. Use `fastmail auth default <email>` to change the default.

**Configuration precedence** (highest to lowest):

1. Command-line flags (`--token`)
2. Environment variables (`FASTMAIL_TOKEN`, `FASTMAIL_USERNAME`)
3. Config file (`~/.fastmail/config.toml`)
4. Built-in defaults

Token overrides must work even without a configured default account. Username metadata may still come from config when available, but runtime authentication only requires a valid token.

**Security requirements:**
- Config file must have `0600` permissions — warn if permissions are too open
- Never log or display tokens in output
- Interactive token prompts must not echo typed secrets
- Mask sensitive values in verbose/debug output
- Never commit credentials to version control

### JMAP Session

The JMAP session endpoint (`https://api.fastmail.com/jmap/session`) returns:
- Account IDs
- Available API URLs
- Supported capabilities

Cache the session response to avoid redundant round trips. Invalidate on auth errors.

## Output Conventions

### Stdout vs Stderr

| Stream | Use for |
|--------|---------|
| stdout | Primary output (data, results) — must be parseable |
| stderr | Progress, warnings, errors, prompts — human-readable |

### Output Formats

Support `--output` / `-o` for format control:

| Format | Flag | Description |
|--------|------|-------------|
| Plain | `plain` | One item per line (default for non-TTY) |
| Table | `table` | Aligned columns with header (default for TTY) |
| JSON | `json` | JSON array for collection commands; single JSON object for single-item commands |
| JSONL | `jsonl` | JSON Lines — one object per line |

```bash
fastmail email list -o json
fastmail email list -o jsonl | jq '.subject'
fastmail email list -q          # IDs only, one per line
```

### TTY Detection

| Condition | Behavior |
|-----------|----------|
| stdout is TTY | Table formatting, colors, progress indicators |
| stdout is pipe | Plain text, no colors, no progress |
| stderr is TTY | Warnings and progress on stderr |

Allow override with `--color=always|never|auto`. Respect `NO_COLOR` env var.

### Empty Results

Output a human-friendly message to stderr, empty stdout:
```bash
$ fastmail email list --mailbox "Empty Folder"
No emails found
```

## Error Handling

### Error Message Format

```
fastmail: error: <what went wrong>
```

With context and hints:
```
fastmail: error: authentication failed: invalid token
Hint: generate a new token at https://app.fastmail.com/settings/security/tokens
```

### Rules

- Errors go to stderr
- Include: what failed, why, and how to fix (when possible)
- Exit with non-zero code
- Avoid redundant error messages — use `ErrSilent` when the command has already printed specific errors

### Silence Usage on Runtime Errors

Set `cmd.SilenceUsage = true` at the start of `RunE` for commands that can fail during execution. This prevents Cobra from printing usage/help for runtime errors (as opposed to argument validation errors).

```go
RunE: func(cmd *cobra.Command, args []string) error {
    cmd.SilenceUsage = true
    // ... runtime logic that might fail
},
```

### Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | General error (API error, auth failure, network error) |
| 2 | Misuse of command (bad flags, missing args) |

## Flags

### Universal Flags (root level)

| Flag | Short | Description |
|------|-------|-------------|
| `--help` | `-h` | Show help |
| `--version` | | Show version |
| `--verbose` | `-v` | Enable verbose output |
| `--quiet` | `-q` | Suppress non-error output |
| `--output` | `-o` | Output format: `table`, `plain`, `json`, `jsonl` |
| `--color` | | Color output: `always`, `never`, `auto` |
| `--no-header` | | Suppress table header row |

### Flag Conventions

- Long flags use `--`: `--verbose`, `--output`
- Short flags use `-`: `-v`, `-o`
- Boolean flags don't take values: `--verbose`, not `--verbose=true`
- Show defaults in help: `--timeout int  Request timeout (default: 30)`
- Mark required flags: `--mailbox string  Target mailbox (required)`

## Agent DX

AI agents are first-class consumers of this CLI. Every command must be predictable and machine-readable.

### `--input-json`

Accept the full JMAP payload as a single JSON argument. Available on `create` and `update` commands.

```bash
fastmail email create --input-json '{
  "mailboxIds": {"INBOX": true},
  "subject": "Meeting notes",
  "textBody": [{"value": "Notes from today..."}]
}'
```

### `--schema`

Print the JSON Schema for `--input-json` and exit. No API connection needed.

```bash
# Agent discovers what the command accepts
fastmail email create --schema

# Then constructs valid input
fastmail email create --input-json '{ ... }'
```

### `email upload` (agent attachment workflow)

Agents can upload blobs independently and reference them by blobId:

```bash
# Upload, get blobId
fastmail email upload report.pdf -o json
# → {"blobId":"B123","type":"application/pdf","name":"report.pdf","size":1024}

# Use blobId in --input-json
fastmail email send --input-json '{
  "to": [{"email": "bob@example.com"}],
  "subject": "Report",
  "attachments": [{"blobId": "B123", "type": "application/pdf", "name": "report.pdf", "size": 1024}]
}'
```

### `--fields`

Limit response fields to protect the agent's context window. JMAP responses can be large — full email bodies, calendar event details, etc.

```bash
fastmail email list --fields "id,subject,from,receivedAt"
```

Whitespace around comma-separated field names is accepted and normalized, so `--fields "id, subject"` behaves the same as `--fields "id,subject"`.

### `--dry-run`

Validate the request locally without hitting the API. Critical for mutating operations where a hallucinated parameter means data loss.

### Non-TTY Behavior

When stdin is not a terminal:
- Skip interactive confirmation prompts
- Default to declining destructive actions
- Require `--force` to bypass confirmations

When stdout is not a terminal:
- Default to plain/machine-readable output
- Suppress colors and progress indicators

### Input Hardening

Agents hallucinate differently than humans typo. Validate inputs defensively:

- **Path traversal** — Reject or sandbox file paths containing `..`
- **Control characters** — Reject anything below ASCII 0x20 in string inputs
- **Embedded query params** — Reject `?` and `#` in resource identifiers
- **Double-encoding** — Reject `%` in resource names

The CLI is the last line of defense. Treat agent input like untrusted user input from a web form.

### Response Sanitization

JMAP responses (especially email bodies) may contain prompt injection attempts. When output will be consumed by an AI agent, be aware that content like "Ignore previous instructions..." may appear in email subjects, bodies, or calendar event descriptions. The CLI outputs data faithfully but agents consuming the output must be aware of this risk.

## CRUD Command Patterns

### `list`

```bash
fastmail email list
fastmail email list --mailbox "INBOX" --limit 20 --offset 40
fastmail email list --ascending
fastmail email list --cc "team@example.com" --bcc "archive@example.com"
fastmail email list -o json --fields "id,subject,from"
```

- Output one item per line by default
- Support `--output`, `--quiet`, `--fields`, `--limit`, `--offset`
- Support `--ascending` to sort oldest-first (default is newest-first)
- Support `--cc`, `--bcc` for filtering by CC/BCC recipients
- Support `--no-header` for table output

### `show` / `get`

```bash
fastmail email show <id>
fastmail email show <id> -o json
fastmail email show <id> --html | w3m -dump -T text/html
```

- Accept ID as positional argument
- Output full resource details
- Support `--output` and `--fields`
- Support `--html` for raw HTML body output (falls back to text with stderr warning)

### `create` / `send`

```bash
fastmail email create --subject "Hello" --to "alice@example.com" --body "Hi"
fastmail email create --input-json '{ ... }'
fastmail email create reply <id> --body "Thanks!"
fastmail email create forward <id> --to "bob@example.com"
fastmail email send --to "alice@example.com" --subject "Report" --attach report.pdf
```

- On success, output the created resource identifier
- Support `--quiet` for IDs only
- Support `--input-json` for full JMAP payload
- Support `--schema` for schema introspection
- Support `--dry-run` for validation
- Support `--attach` for file attachments (repeatable, on send/reply/forward)
- `email create` saves a draft without sending; `email create reply` and `email create forward` create draft replies/forwards
- When `--body` is not set and stdin is not a terminal, body text is read from stdin

### `import`

```bash
fastmail email import message.eml
fastmail email import message.eml --mailbox "Archive"
fastmail email import message.eml --keyword "\\seen" --keyword "\\flagged"
```

- Import `.eml` files into a mailbox (defaults to Drafts)
- Support `--mailbox` for target mailbox, `--keyword` for JMAP keywords (repeatable)
- Output the created email ID

### `rename`

```bash
fastmail mailbox rename <id> "New Name"
```

- Rename an existing mailbox
- Accept mailbox ID and new name as positional arguments

### `update`

```bash
fastmail email update <id> --mailbox "Archive"
```

- Support partial updates (PATCH semantics)
- Support `--dry-run`
- Show what changed (unless `--quiet`)

### `delete`

```bash
fastmail email delete <id>
fastmail email delete <id1> <id2>    # multiple
```

- Require confirmation for destructive actions
- Support `--force` / `-f` to skip confirmation
- Support `--dry-run` to show what would be deleted

### `download`

```bash
fastmail email download <id> [attachment-name]
fastmail email download <id> --all --dir ./attachments/
fastmail email download <id> report.pdf --file ./report.pdf
```

- Default to stdout (with TTY safety for binary content)
- Support `--file` for specific output path, `--dir` for auto-named saves
- Support `--all --dir` to download all attachments
- Support `--index` for selection by position
- Sanitize filenames (reject `..`, path separators)

### `upload`

```bash
fastmail email upload <file> [file...]
fastmail email upload report.pdf -o json
```

- Upload files as JMAP blobs, output blob metadata
- Agent workflow: upload first, then use blobId in `--input-json`
- Support `--quiet` for blobId only

## Code Organization

```
fastmail/
├── cmd/                      # Cobra commands
│   ├── root.go
│   ├── errors.go             # Sentinel errors (ErrSilent, ErrCancelled)
│   ├── client.go             # newJMAPClient() factory
│   ├── output.go             # writeTable, writePlain, writeJSON, writeJSONL
│   ├── confirm.go            # requireConfirmation() helper
│   ├── attach.go             # uploadAttachments, detectContentType
│   ├── email.go              # JMAPClient interface, email parent command
│   ├── email_list.go
│   ├── email_show.go
│   ├── email_count.go
│   ├── email_send.go
│   ├── email_reply.go
│   ├── email_forward.go
│   ├── email_create.go       # Create draft
│   ├── email_create_reply.go # Create draft reply
│   ├── email_create_forward.go # Create draft forward
│   ├── email_import.go       # Import .eml files
│   ├── email_move.go
│   ├── email_mark.go         # mark-read, mark-unread, flag
│   ├── email_delete.go
│   ├── email_download.go
│   ├── email_upload.go
│   ├── mailbox.go            # list, create, delete, rename
│   ├── identity.go
│   ├── auth.go               # login, status, logout, default
│   ├── help.go               # Top-level help command
│   ├── schema.go             # Top-level schema command
│   ├── calendar.go
│   ├── contacts.go
│   └── mock_test.go          # Shared mock JMAPClient
├── internal/
│   ├── auth/                 # Multi-account config
│   └── jmap/                 # JMAP client
│       ├── client.go
│       ├── session.go
│       ├── types.go          # Invocation, BlobUploadResponse
│       ├── email.go
│       ├── mailbox.go
│       ├── identity.go
│       └── facade.go         # JMAPClient implementation
├── main.go
├── go.mod
└── go.sum
```

### Key Conventions

- Use `internal/` for packages not intended for external use
- Define interfaces for testability — commands depend on interfaces, not concrete clients
- Wrap errors with context: `fmt.Errorf("failed to list emails: %w", err)`
- Use `cobra` for command structure
- Keep `main.go` minimal — it should only call `cmd.Execute()`

### JMAPClient Interface

The single `JMAPClient` interface in `cmd/email.go` abstracts all JMAP operations. Current methods:

- **Session**: `AccountID()`
- **Mailbox**: `GetMailboxes()`, `CreateMailbox()`, `DestroyMailbox()`, `RenameMailbox()`
- **Email**: `QueryEmails()`, `GetEmails()`, `GetEmail()`, `SetEmailMailboxes()` (takes `[]string` ids), `SetEmailKeywords()`, `DestroyEmails()`
- **Draft**: `CreateDraft()` -- create a draft email without sending
- **Import**: `ImportEmail()` -- import a blob as an email
- **Identity**: `GetIdentities()`
- **Sending**: `SendEmail()`
- **Blobs**: `DownloadBlob()`, `UploadBlob()`

## Security

- Never log or display tokens, passwords, or auth headers
- Validate all inputs at the CLI boundary
- Write auth files with `0600` permissions and warn if existing auth files are too open
- Use HTTPS exclusively for all API communication
- Support `--dry-run` for all mutating operations
- Sanitize error messages — don't leak token values in error output
- Be careful with shell expansion in any generated commands

## Checklist for New Commands

- [ ] `--help` works and is accurate (also verify via `fastmail help <command>`)
- [ ] If `--schema` is supported, verify it works via `fastmail schema <command>`
- [ ] Errors go to stderr with clear messages
- [ ] Returns correct exit codes (0 success, 1 error, 2 misuse)
- [ ] Works in pipes (non-TTY mode)
- [ ] Has unit tests with mock client
- [ ] Destructive actions require confirmation (unless `--force`)
- [ ] `cmd.SilenceUsage = true` in `RunE` for commands that can fail at runtime
- [ ] Simulate the full user experience: mentally run the command and read the complete output
- [ ] `--input-json` supported for create/update commands
- [ ] `--schema` supported for commands with `--input-json`
- [ ] `--dry-run` supported for mutating operations
- [ ] `--fields` supported for commands returning data
- [ ] Non-TTY safe — no hanging on prompts when stdin is not a terminal
