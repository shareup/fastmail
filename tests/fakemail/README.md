# Fakemail

`fakemail` is a tiny Elixir service that implements enough of Fastmail's
public JMAP, WebDAV, and CalDAV wire contracts for integration tests.
Contacts commands are currently help-only in the CLI, so CardDAV is limited to
discovery stubs until contact operations exist.

It intentionally avoids external dependencies so the integration suite can run
without fetching Hex packages.

```bash
cd tests/fakemail
FAKEMAIL_PORT=4001 mix run --no-halt
```

The service prints its base URL on startup:

```text
FAKEMAIL_URL=http://127.0.0.1:4001
```

The Go CLI only honors fakemail endpoint overrides when
`FASTMAIL_TEST_MODE=1` is set.

The integration suite uses:

```text
FASTMAIL_TOKEN=fakemail-token
FASTMAIL_USERNAME=fakemail@example.test
FASTMAIL_APP_PASSWORD=fakemail-app-password
FASTMAIL_TEST_JMAP_SESSION_URL=$FAKEMAIL_URL/jmap/session
FASTMAIL_TEST_CALDAV_URL=$FAKEMAIL_URL
```

State can be reset between tests with:

```bash
curl -X POST "$FAKEMAIL_URL/fakemail/reset"
```
