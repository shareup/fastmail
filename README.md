# fastmail

A command-line interface for accessing Fastmail email, calendar, and contacts via the [JMAP protocol](https://jmap.io/). Designed for both humans and AI agents.

## Installation

```bash
# From source
go install github.com/shareup/fastmail@latest

# Or build locally
bin/build.sh
```

## Quick Start

```bash
# Store your API token
fastmail auth login

# List mailboxes
fastmail mailbox list

# List recent emails
fastmail email list --mailbox INBOX --limit 10

# Show a specific email
fastmail email show <id>

# Send an email
fastmail email send --to alice@example.com --subject "Hello" --body "Hi there"

# Create a draft
fastmail email create --to alice@example.com --subject "Draft" --body "Work in progress"

# Body from stdin
echo "Hello from a script" | fastmail email send --to alice@example.com --subject "Piped"

# View HTML body
fastmail email show <id> --html | w3m -dump -T text/html

# Download attachments
fastmail email download <id> --all --dir ./attachments/

# Send with attachment
fastmail email send --to alice@example.com --subject "Report" --body "See attached" --attach report.pdf
```

## API Token Setup

Generate a token at [Fastmail Settings > API Tokens](https://app.fastmail.com/settings/security/tokens).

### Token Permissions

| Token scope | What it enables |
|-------------|-----------------|
| Read-only (`urn:ietf:params:jmap:mail`) | List, show, count, search, move, delete, flag, mark read/unread, create drafts, import |
| Read-write (adds `urn:ietf:params:jmap:submission`) | All of the above, plus send, reply, forward |

A read-only token is sufficient for most operations. Only sending email requires the submission permission.

### Multi-Account Support

```bash
fastmail auth login                    # stored under your email address
fastmail auth login                    # login again with a different email
fastmail auth status                   # list all accounts (* = default)
fastmail auth default work@company.com # change default account
fastmail email list --account work@company.com  # use a specific account
```

Credentials are stored in `~/.fastmail/config.toml` and written with `0600` permissions. If the file already has more open permissions, the CLI warns on stderr but still runs.
`fastmail auth login` reads the API token without echoing it, and `--token` / `FASTMAIL_TOKEN` can be used even when no account is configured in `~/.fastmail/config.toml`.

## Commands

```
fastmail auth login|status|logout|default  Manage authentication
fastmail mailbox list|create|delete|rename  Manage mailboxes (alias: folder)
fastmail identity list                 List sender identities
fastmail email list                    List/filter emails (alias: mail)
fastmail email show <id>               Show full email (--html for HTML body)
fastmail email count                   Count matching emails
fastmail email create                  Create a draft email
fastmail email create reply <id>       Create a draft reply
fastmail email create forward <id>     Create a draft forward
fastmail email send                    Send an email
fastmail email reply <id>              Reply to an email
fastmail email forward <id>            Forward an email
fastmail email move <id> <mailbox>     Move email to mailbox
fastmail email mark-read <id...>       Mark as read
fastmail email mark-unread <id...>     Mark as unread
fastmail email flag <id...>            Flag/unflag emails
fastmail email delete <id...>          Delete (trash or permanent)
fastmail email download <id> [name]    Download attachments
fastmail email upload <file...>        Upload files as blobs
fastmail email import <file...>        Import .eml files into a mailbox
fastmail help [command...]             Show help for a command
fastmail schema <command...>           Show JSON schema for a command
```

### Output Formats

All commands support `--output` / `-o`:

| Format | Flag | Description |
|--------|------|-------------|
| Auto | `auto` | Table for TTY, plain for pipes (default) |
| Plain | `plain` | Tab-separated, one item per line |
| Table | `table` | Aligned columns with header |
| JSON | `json` | JSON array for collection commands; single JSON object for single-item commands |
| JSONL | `jsonl` | JSON Lines (one object per line) |

Machine-readable output preserves native JSON types where possible, so booleans remain booleans and counts/sizes remain numbers.

Use `--quiet` / `-q` for IDs only. Use `--fields` to limit output fields.

### Agent-Friendly Features

- `--input-json` — Accept full JMAP payload as JSON (on create/send commands)
- `--schema` — Print the JSON schema for `--input-json` and exit
- `--dry-run` — Validate without executing (on all mutating commands)
- `--output json` / `--output jsonl` — Machine-readable output
- `--quiet` — IDs only, one per line
- `--no-header` — Suppress table header row for easier parsing
- `email create` — Create drafts without sending (also `create reply`, `create forward`)
- `email import` — Import `.eml` files into a mailbox
- `email upload` — Upload blobs independently, get blobIds for use in `--input-json`
- `help <command>` / `schema <command>` — Top-level commands for discovering flags and schemas without needing access to the underlying command:
  ```bash
  fastmail help email send        # discover flags
  fastmail schema email send      # discover --input-json schema
  ```

## Development

```bash
bin/test.sh      # Run tests
bin/format.sh    # Format code
bin/build.sh     # Build binary
```

See [CLAUDE.md](CLAUDE.md) for development guidelines.
