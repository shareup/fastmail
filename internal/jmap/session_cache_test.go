package jmap

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

type sessionFetcherFunc func(token string) (*Session, error)

func (f sessionFetcherFunc) FetchSession(token string) (*Session, error) {
	return f(token)
}

func TestCachedSessionFetcher_UsesCacheForSameToken(t *testing.T) {
	cache := &FileSessionCache{Dir: t.TempDir()}
	calls := 0
	fetcher := &CachedSessionFetcher{
		Cache: cache,
		Fetcher: sessionFetcherFunc(func(token string) (*Session, error) {
			calls++
			return testSession("https://api.example.com/jmap/api/"), nil
		}),
	}

	if _, err := fetcher.FetchSession("token-1"); err != nil {
		t.Fatalf("unexpected error on first fetch: %v", err)
	}
	if _, err := fetcher.FetchSession("token-1"); err != nil {
		t.Fatalf("unexpected error on second fetch: %v", err)
	}
	if calls != 1 {
		t.Errorf("expected 1 underlying fetch, got %d", calls)
	}
}

func TestCachedSessionFetcher_DifferentTokensUseDifferentCacheEntries(t *testing.T) {
	cache := &FileSessionCache{Dir: t.TempDir()}
	calls := 0
	fetcher := &CachedSessionFetcher{
		Cache: cache,
		Fetcher: sessionFetcherFunc(func(token string) (*Session, error) {
			calls++
			return testSession("https://api.example.com/jmap/api/"), nil
		}),
	}

	if _, err := fetcher.FetchSession("token-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := fetcher.FetchSession("token-2"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 2 {
		t.Errorf("expected 2 underlying fetches, got %d", calls)
	}
}

func TestCachedSessionFetcher_InvalidCacheFallsBackToRefetch(t *testing.T) {
	cache := &FileSessionCache{Dir: t.TempDir()}
	if err := os.MkdirAll(cache.Dir, 0700); err != nil {
		t.Fatalf("failed to create cache dir: %v", err)
	}
	if err := os.WriteFile(cache.filePath("token-1"), []byte("not-json"), 0600); err != nil {
		t.Fatalf("failed to write corrupt cache: %v", err)
	}

	calls := 0
	fetcher := &CachedSessionFetcher{
		Cache: cache,
		Fetcher: sessionFetcherFunc(func(token string) (*Session, error) {
			calls++
			return testSession("https://api.example.com/jmap/api/"), nil
		}),
	}

	if _, err := fetcher.FetchSession("token-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 1 {
		t.Errorf("expected refetch after corrupt cache, got %d calls", calls)
	}
}

func TestClient_AuthFailureInvalidatesSessionCache(t *testing.T) {
	cache := &FileSessionCache{Dir: t.TempDir()}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	session := testSession(server.URL)
	if err := cache.Save("token-1", session); err != nil {
		t.Fatalf("failed to save cache: %v", err)
	}

	client, err := NewClient("token-1", session)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	client.SetAuthFailureHandler(func() {
		_ = cache.Delete("token-1")
	})

	_, err = client.Call(&Request{
		Using:       []string{CoreCapability, MailCapability},
		MethodCalls: []Invocation{{Name: "Mailbox/get", Args: map[string]interface{}{}, CallID: "c0"}},
	})
	if err == nil {
		t.Fatal("expected auth failure")
	}
	if _, statErr := os.Stat(cache.filePath("token-1")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("expected cache file to be removed, stat err = %v", statErr)
	}
}

func TestFileSessionCache_RoundTrip(t *testing.T) {
	cache := &FileSessionCache{Dir: t.TempDir()}
	session := testSession("https://api.example.com/jmap/api/")
	if err := cache.Save("token-1", session); err != nil {
		t.Fatalf("failed to save cache: %v", err)
	}

	got, err := cache.Load("token-1")
	if err != nil {
		t.Fatalf("failed to load cache: %v", err)
	}
	data, _ := json.Marshal(got)
	if len(data) == 0 {
		t.Fatal("expected cached session data")
	}
	if got.APIURL != session.APIURL {
		t.Errorf("APIURL = %q, want %q", got.APIURL, session.APIURL)
	}
}
