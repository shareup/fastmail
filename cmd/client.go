package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/shareup/fastmail/internal/auth"
	"github.com/shareup/fastmail/internal/jmap"
)

// newJMAPClient creates a real JMAP client from auth credentials.
// Uses precedence: flags > env vars > config file.
func newJMAPClient(stderr io.Writer) (JMAPClient, error) {
	token, _, _, warnings, err := auth.ResolveCredentials(tokenFlag, usernameFlag, account)
	printWarnings(stderr, warnings)
	if err != nil {
		return nil, err
	}

	var cache *jmap.FileSessionCache
	sessionFetcher := &jmap.HTTPSessionFetcher{}
	testMode := os.Getenv("FASTMAIL_TEST_MODE") == "1"
	// Used by the integration suite to point at tests/fakemail.
	if testMode {
		sessionURL := os.Getenv("FASTMAIL_TEST_JMAP_SESSION_URL")
		if sessionURL == "" {
			return nil, fmt.Errorf("FASTMAIL_TEST_JMAP_SESSION_URL is required when FASTMAIL_TEST_MODE=1")
		}
		sessionFetcher.URL = sessionURL
	}
	fetcher := jmap.SessionFetcher(sessionFetcher)
	if !testMode {
		if sessionCache, cacheErr := jmap.DefaultSessionCache(); cacheErr == nil {
			cache = sessionCache
			fetcher = &jmap.CachedSessionFetcher{
				Cache:   sessionCache,
				Fetcher: fetcher,
			}
		}
	}
	session, err := fetcher.FetchSession(token)
	if err != nil {
		return nil, err
	}

	client, err := jmap.NewClient(token, session)
	if err != nil {
		return nil, err
	}
	if cache != nil {
		client.SetAuthFailureHandler(func() {
			_ = cache.Delete(token)
		})
	}

	return jmap.NewFacade(client), nil
}

func printWarnings(stderr io.Writer, warnings []string) {
	if stderr == nil {
		return
	}
	for _, warning := range warnings {
		fmt.Fprintln(stderr, warning)
	}
}
