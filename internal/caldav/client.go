package caldav

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	rawcaldav "github.com/emersion/go-webdav/caldav"

	"github.com/emersion/go-webdav"
)

// Endpoint is the Fastmail CalDAV server URL.
const Endpoint = "https://caldav.fastmail.com/"

// Client wraps the go-webdav CalDAV client with discovery and raw HTTP methods.
type Client struct {
	caldav   *rawcaldav.Client
	httpC    webdav.HTTPClient
	endpoint string
	homeSet  string // cached after discovery
}

// NewClient creates a new CalDAV client with basic auth.
// It discovers the actual CalDAV endpoint via .well-known/caldav before
// creating the underlying go-webdav client.
func NewClient(username, appPassword string) (*Client, error) {
	endpoint, err := discoverEndpoint(Endpoint, username, appPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to discover CalDAV endpoint: %w", err)
	}

	httpC := webdav.HTTPClientWithBasicAuth(http.DefaultClient, username, appPassword)
	caldavClient, err := rawcaldav.NewClient(httpC, endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to create CalDAV client: %w", err)
	}
	return &Client{
		caldav:   caldavClient,
		httpC:    httpC,
		endpoint: endpoint,
	}, nil
}

// NewClientWithEndpoint creates a new CalDAV client using the provided server
// root instead of the built-in Fastmail endpoint. It still performs standard
// .well-known/caldav discovery against that root.
func NewClientWithEndpoint(baseURL, username, appPassword string) (*Client, error) {
	endpoint, err := discoverEndpoint(baseURL, username, appPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to discover CalDAV endpoint: %w", err)
	}

	httpC := webdav.HTTPClientWithBasicAuth(http.DefaultClient, username, appPassword)
	caldavClient, err := rawcaldav.NewClient(httpC, endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to create CalDAV client: %w", err)
	}
	return &Client{
		caldav:   caldavClient,
		httpC:    httpC,
		endpoint: endpoint,
	}, nil
}

// discoverEndpoint resolves the CalDAV endpoint by following the
// .well-known/caldav redirect. baseURL is the server root (e.g.
// "https://caldav.fastmail.com/").
func discoverEndpoint(baseURL, username, appPassword string) (string, error) {
	noRedirect := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	wellKnownURL := strings.TrimRight(baseURL, "/") + "/.well-known/caldav"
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

	return "", fmt.Errorf("CalDAV endpoint discovery failed: HTTP %d", resp.StatusCode)
}

// CalDAVClient returns the underlying go-webdav CalDAV client.
func (c *Client) CalDAVClient() *rawcaldav.Client {
	return c.caldav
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

// resolveURL resolves a potentially relative path against the client endpoint.
func (c *Client) resolveURL(path string) (string, error) {
	base, err := url.Parse(c.endpoint)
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

// PropPatchDisplayName changes the display name of a calendar via PROPPATCH.
func (c *Client) PropPatchDisplayName(ctx context.Context, path, newName string) error {
	body := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8" ?>
<D:propertyupdate xmlns:D="DAV:">
  <D:set>
    <D:prop>
      <D:displayname>%s</D:displayname>
    </D:prop>
  </D:set>
</D:propertyupdate>`, xmlEscape(newName))

	resolved, err := c.resolveURL(path)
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
