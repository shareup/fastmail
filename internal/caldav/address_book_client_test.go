package caldav

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientMkAddressBook(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	client := newAddressBookProtocolTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(http.StatusCreated)
	})

	err := client.MkAddressBook(context.Background(), "/dav/addressbooks/user/team-contacts/", "Team & Clients")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != "MKCOL" {
		t.Errorf("method = %q", gotMethod)
	}
	if gotPath != "/dav/addressbooks/user/team-contacts/" {
		t.Errorf("path = %q", gotPath)
	}
	if !strings.Contains(gotBody, "<CARD:addressbook/>") {
		t.Errorf("body should include addressbook resource type: %s", gotBody)
	}
	if !strings.Contains(gotBody, "Team &amp; Clients") {
		t.Errorf("body should escape display name: %s", gotBody)
	}
}

func TestClientPropPatchAddressBookDisplayName(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	client := newAddressBookProtocolTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(http.StatusMultiStatus)
	})

	err := client.PropPatchAddressBookDisplayName(context.Background(), "/dav/addressbooks/user/team/", "Clients & Vendors")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != "PROPPATCH" {
		t.Errorf("method = %q", gotMethod)
	}
	if gotPath != "/dav/addressbooks/user/team/" {
		t.Errorf("path = %q", gotPath)
	}
	if !strings.Contains(gotBody, "Clients &amp; Vendors") {
		t.Errorf("body should escape display name: %s", gotBody)
	}
}

func TestClientDeleteAddressBook(t *testing.T) {
	var gotMethod, gotPath string
	client := newAddressBookProtocolTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})

	err := client.DeleteAddressBook(context.Background(), "/dav/addressbooks/user/team/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q", gotMethod)
	}
	if gotPath != "/dav/addressbooks/user/team/" {
		t.Errorf("path = %q", gotPath)
	}
}

func newAddressBookProtocolTestClient(t *testing.T, handleTarget func(http.ResponseWriter, *http.Request)) *Client {
	t.Helper()

	const username = "user@example.test"
	const password = "app-password"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUser, gotPassword, ok := r.BasicAuth()
		if !ok || gotUser != username || gotPassword != password {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/.well-known/caldav", "/.well-known/carddav":
			http.Redirect(w, r, "/dav/", http.StatusFound)
		default:
			handleTarget(w, r)
		}
	}))
	t.Cleanup(server.Close)

	client, err := NewClientWithEndpoint(server.URL, username, password)
	if err != nil {
		t.Fatalf("NewClientWithEndpoint() error = %v", err)
	}
	return client
}
