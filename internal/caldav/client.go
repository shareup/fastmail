package caldav

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	rawcaldav "github.com/emersion/go-webdav/caldav"
	rawcarddav "github.com/emersion/go-webdav/carddav"

	"github.com/emersion/go-webdav"
)

// Endpoint is the Fastmail CalDAV server URL.
const Endpoint = "https://caldav.fastmail.com/"

// CardDAVEndpoint is the Fastmail CardDAV server URL.
const CardDAVEndpoint = "https://carddav.fastmail.com/"

// Client wraps go-webdav CalDAV/CardDAV clients with discovery and raw HTTP methods.
type Client struct {
	caldav             *rawcaldav.Client
	carddav            *rawcarddav.Client
	httpC              webdav.HTTPClient
	endpoint           string
	cardEndpoint       string
	caldavBaseURL      string
	carddavBaseURL     string
	username           string
	appPassword        string
	homeSet            string // cached after discovery
	addressBookHomeSet string // cached after discovery
}

// NewClient creates a new CalDAV client with basic auth.
// It discovers the actual CalDAV endpoint via .well-known/caldav before
// creating the underlying go-webdav client.
func NewClient(username, appPassword string) (*Client, error) {
	endpoint, err := discoverEndpoint(Endpoint, "caldav", username, appPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to discover CalDAV endpoint: %w", err)
	}

	httpC := webdav.HTTPClientWithBasicAuth(http.DefaultClient, username, appPassword)
	caldavClient, err := rawcaldav.NewClient(httpC, endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to create CalDAV client: %w", err)
	}
	return &Client{
		caldav:         caldavClient,
		httpC:          httpC,
		endpoint:       endpoint,
		caldavBaseURL:  Endpoint,
		carddavBaseURL: CardDAVEndpoint,
		username:       username,
		appPassword:    appPassword,
	}, nil
}

// NewClientWithEndpoint creates a new CalDAV client using the provided server
// root instead of the built-in Fastmail endpoint. It still performs standard
// .well-known/caldav discovery against that root.
func NewClientWithEndpoint(baseURL, username, appPassword string) (*Client, error) {
	endpoint, err := discoverEndpoint(baseURL, "caldav", username, appPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to discover CalDAV endpoint: %w", err)
	}

	httpC := webdav.HTTPClientWithBasicAuth(http.DefaultClient, username, appPassword)
	caldavClient, err := rawcaldav.NewClient(httpC, endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to create CalDAV client: %w", err)
	}
	return &Client{
		caldav:         caldavClient,
		httpC:          httpC,
		endpoint:       endpoint,
		caldavBaseURL:  baseURL,
		carddavBaseURL: baseURL,
		username:       username,
		appPassword:    appPassword,
	}, nil
}

// discoverEndpoint resolves a DAV endpoint by following the requested
// .well-known redirect. baseURL is the server root (e.g.
// "https://caldav.fastmail.com/").
func discoverEndpoint(baseURL, service, username, appPassword string) (string, error) {
	noRedirect := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	wellKnownURL := strings.TrimRight(baseURL, "/") + "/.well-known/" + service
	req, err := http.NewRequest("GET", wellKnownURL, nil)
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(username, appPassword)

	resp, err := noRedirect.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		loc := resp.Header.Get("Location")
		if loc == "" {
			return "", fmt.Errorf("redirect without Location header")
		}
		base, _ := url.Parse(wellKnownURL)
		resolved, err := base.Parse(loc)
		if err != nil {
			return "", err
		}
		return resolved.String(), nil
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return wellKnownURL, nil
	}

	return "", fmt.Errorf("%s endpoint discovery failed: HTTP %d", service, resp.StatusCode)
}

// CalDAVClient returns the underlying go-webdav CalDAV client.
func (c *Client) CalDAVClient() *rawcaldav.Client {
	return c.caldav
}

// CardDAVClient returns the underlying go-webdav CardDAV client.
func (c *Client) CardDAVClient() (*rawcarddav.Client, error) {
	if c.carddav != nil {
		return c.carddav, nil
	}

	endpoint, err := discoverEndpoint(c.carddavBaseURL, "carddav", c.username, c.appPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to discover CardDAV endpoint: %w", err)
	}
	carddavClient, err := rawcarddav.NewClient(c.httpC, endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to create CardDAV client: %w", err)
	}
	c.cardEndpoint = endpoint
	c.carddav = carddavClient
	return c.carddav, nil
}

// FindHomeSet discovers the calendar home set for the authenticated user.
func (c *Client) FindHomeSet(ctx context.Context) (string, error) {
	if c.homeSet != "" {
		return c.homeSet, nil
	}

	principal, err := c.caldav.FindCurrentUserPrincipal(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to find current user principal: %w", err)
	}

	homeSet, err := c.caldav.FindCalendarHomeSet(ctx, principal)
	if err != nil {
		return "", fmt.Errorf("failed to find calendar home set: %w", err)
	}

	c.homeSet = homeSet
	return homeSet, nil
}

// FindAddressBookHomeSet discovers the address book home set for the authenticated user.
func (c *Client) FindAddressBookHomeSet(ctx context.Context) (string, error) {
	if c.addressBookHomeSet != "" {
		return c.addressBookHomeSet, nil
	}

	carddavClient, err := c.CardDAVClient()
	if err != nil {
		return "", err
	}
	principal, err := carddavClient.FindCurrentUserPrincipal(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to find current user principal: %w", err)
	}
	homeSet, err := carddavClient.FindAddressBookHomeSet(ctx, principal)
	if err != nil {
		return "", fmt.Errorf("failed to find address book home set: %w", err)
	}
	c.addressBookHomeSet = homeSet
	return homeSet, nil
}

// resolveURL resolves a potentially relative path against the client endpoint.
func (c *Client) resolveURL(path string) (string, error) {
	return resolveURLAgainst(c.endpoint, path)
}

func (c *Client) resolveCardURL(path string) (string, error) {
	if _, err := c.CardDAVClient(); err != nil {
		return "", err
	}
	return resolveURLAgainst(c.cardEndpoint, path)
}

func resolveURLAgainst(baseURL, path string) (string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	ref, err := url.Parse(path)
	if err != nil {
		return "", err
	}
	return base.ResolveReference(ref).String(), nil
}

// MkCalendar creates a new calendar using the MKCALENDAR HTTP method.
func (c *Client) MkCalendar(ctx context.Context, path, displayName string) error {
	body := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8" ?>
<C:mkcalendar xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav">
  <D:set>
    <D:prop>
      <D:displayname>%s</D:displayname>
    </D:prop>
  </D:set>
</C:mkcalendar>`, xmlEscape(displayName))

	resolved, err := c.resolveURL(path)
	if err != nil {
		return fmt.Errorf("failed to resolve MKCALENDAR URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "MKCALENDAR", resolved, strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create MKCALENDAR request: %w", err)
	}
	req.Header.Set("Content-Type", "application/xml; charset=utf-8")

	resp, err := c.httpC.Do(req)
	if err != nil {
		return fmt.Errorf("MKCALENDAR request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("MKCALENDAR failed with status %d", resp.StatusCode)
	}
	return nil
}

// MkAddressBook creates a new address book using the CardDAV MKCOL method.
func (c *Client) MkAddressBook(ctx context.Context, path, displayName string) error {
	body := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8" ?>
<D:mkcol xmlns:D="DAV:" xmlns:CARD="urn:ietf:params:xml:ns:carddav">
  <D:set>
    <D:prop>
      <D:resourcetype>
        <D:collection/>
        <CARD:addressbook/>
      </D:resourcetype>
      <D:displayname>%s</D:displayname>
    </D:prop>
  </D:set>
</D:mkcol>`, xmlEscape(displayName))

	resolved, err := c.resolveCardURL(path)
	if err != nil {
		return fmt.Errorf("failed to resolve MKCOL URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "MKCOL", resolved, strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create MKCOL request: %w", err)
	}
	req.Header.Set("Content-Type", "application/xml; charset=utf-8")

	resp, err := c.httpC.Do(req)
	if err != nil {
		return fmt.Errorf("MKCOL request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("MKCOL failed with status %d", resp.StatusCode)
	}
	return nil
}

// PropPatchDisplayName changes the display name of a calendar via PROPPATCH.
func (c *Client) PropPatchDisplayName(ctx context.Context, path, newName string) error {
	return c.propPatchDisplayName(ctx, path, newName, false)
}

// PropPatchAddressBookDisplayName changes an address book display name via PROPPATCH.
func (c *Client) PropPatchAddressBookDisplayName(ctx context.Context, path, newName string) error {
	return c.propPatchDisplayName(ctx, path, newName, true)
}

// DeleteAddressBook deletes a CardDAV address book collection.
func (c *Client) DeleteAddressBook(ctx context.Context, path string) error {
	resolved, err := c.resolveCardURL(path)
	if err != nil {
		return fmt.Errorf("failed to resolve DELETE URL: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, resolved, nil)
	if err != nil {
		return fmt.Errorf("failed to create DELETE request: %w", err)
	}
	resp, err := c.httpC.Do(req)
	if err != nil {
		return fmt.Errorf("DELETE request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("DELETE failed with status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) propPatchDisplayName(ctx context.Context, path, newName string, cardDAV bool) error {
	body := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8" ?>
<D:propertyupdate xmlns:D="DAV:">
  <D:set>
    <D:prop>
      <D:displayname>%s</D:displayname>
    </D:prop>
  </D:set>
</D:propertyupdate>`, xmlEscape(newName))

	var resolved string
	var err error
	if cardDAV {
		resolved, err = c.resolveCardURL(path)
	} else {
		resolved, err = c.resolveURL(path)
	}
	if err != nil {
		return fmt.Errorf("failed to resolve PROPPATCH URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "PROPPATCH", resolved, strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create PROPPATCH request: %w", err)
	}
	req.Header.Set("Content-Type", "application/xml; charset=utf-8")

	resp, err := c.httpC.Do(req)
	if err != nil {
		return fmt.Errorf("PROPPATCH request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMultiStatus && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("PROPPATCH failed with status %d", resp.StatusCode)
	}
	return nil
}

// RemoveAll deletes a resource at the given path.
func (c *Client) RemoveAll(ctx context.Context, path string) error {
	return c.caldav.RemoveAll(ctx, path)
}

func xmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "'", "&apos;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}
