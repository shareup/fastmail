package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shareup/fastmail/internal/jmap"
)

func TestNewJMAPClient_UsesTestSessionURLEnv(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("FASTMAIL_TOKEN", "test-token")
	t.Setenv("FASTMAIL_USERNAME", "")

	oldAccount, oldTokenFlag, oldUsernameFlag := account, tokenFlag, usernameFlag
	account, tokenFlag, usernameFlag = "", "", ""
	t.Cleanup(func() {
		account, tokenFlag, usernameFlag = oldAccount, oldTokenFlag, oldUsernameFlag
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(jmap.Session{
			Username: "test@fastmail.test",
			APIURL:   "https://example.test/jmap/api",
			PrimaryAccounts: map[string]string{
				jmap.MailCapability: "acct-test",
			},
			Accounts: map[string]jmap.SessionAccount{
				"acct-test": {
					Name:       "Test Account",
					IsPersonal: true,
					AccountCapabilities: map[string]json.RawMessage{
						jmap.MailCapability: json.RawMessage(`{}`),
					},
				},
			},
			Capabilities: map[string]json.RawMessage{
				jmap.CoreCapability: json.RawMessage(`{}`),
				jmap.MailCapability: json.RawMessage(`{}`),
			},
		})
	}))
	defer server.Close()

	t.Setenv("FASTMAIL_TEST_MODE", "1")
	t.Setenv("FASTMAIL_TEST_JMAP_SESSION_URL", server.URL)

	client, err := newJMAPClient(io.Discard)
	if err != nil {
		t.Fatalf("newJMAPClient() error = %v", err)
	}
	if client.AccountID() != "acct-test" {
		t.Fatalf("AccountID() = %q, want acct-test", client.AccountID())
	}
}
