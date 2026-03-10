package jmap

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSession_MailAccountID(t *testing.T) {
	session := &Session{
		PrimaryAccounts: map[string]string{
			MailCapability: "u12345",
		},
	}

	id, err := session.MailAccountID()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "u12345" {
		t.Errorf("id = %q, want %q", id, "u12345")
	}
}

func TestSession_MailAccountID_Missing(t *testing.T) {
	session := &Session{
		PrimaryAccounts: map[string]string{},
	}

	_, err := session.MailAccountID()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "no primary mail account") {
		t.Errorf("error should mention missing mail account, got: %v", err)
	}
}

func TestHTTPSessionFetcher_Success(t *testing.T) {
	session := Session{
		Username: "test@fastmail.com",
		APIURL:   "https://api.fastmail.com/jmap/api/",
		PrimaryAccounts: map[string]string{
			MailCapability: "u99",
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(session)
	}))
	defer server.Close()

	fetcher := &HTTPSessionFetcher{URL: server.URL}
	got, err := fetcher.FetchSession("test-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.Username != "test@fastmail.com" {
		t.Errorf("Username = %q, want %q", got.Username, "test@fastmail.com")
	}

	id, err := got.MailAccountID()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "u99" {
		t.Errorf("MailAccountID = %q, want %q", id, "u99")
	}
}

func TestHTTPSessionFetcher_Unauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	fetcher := &HTTPSessionFetcher{URL: server.URL}
	_, err := fetcher.FetchSession("bad-token")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "authentication failed") {
		t.Errorf("error should mention auth failure, got: %v", err)
	}
}

func TestHTTPSessionFetcher_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal error"))
	}))
	defer server.Close()

	fetcher := &HTTPSessionFetcher{URL: server.URL}
	_, err := fetcher.FetchSession("token")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error should mention status code, got: %v", err)
	}
}
