package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/shareup/fastmail/internal/auth"
	"github.com/shareup/fastmail/internal/caldav"
)

// newCalDAVClient creates a real CalDAV client from auth credentials.
// Uses precedence: flags > env vars > config file.
func newCalDAVClient(stderr io.Writer) (CalDAVClient, error) {
	appPassword, username, _, warnings, err := auth.ResolveCalDAVCredentials(appPasswordFlag, usernameFlag, account)
	printWarnings(stderr, warnings)
	if err != nil {
		return nil, err
	}

	var client *caldav.Client
	testMode := os.Getenv("FASTMAIL_TEST_MODE") == "1"
	if testMode {
		endpoint := os.Getenv("FASTMAIL_TEST_CALDAV_URL")
		if endpoint == "" {
			return nil, fmt.Errorf("FASTMAIL_TEST_CALDAV_URL is required when FASTMAIL_TEST_MODE=1")
		}
		client, err = caldav.NewClientWithEndpoint(endpoint, username, appPassword)
	} else {
		client, err = caldav.NewClient(username, appPassword)
	}
	if err != nil {
		return nil, err
	}

	return caldav.NewFacade(client), nil
}
