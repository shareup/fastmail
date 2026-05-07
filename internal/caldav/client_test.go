package caldav

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDiscoverEndpoint_FollowsRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/caldav" {
			w.Header().Set("Location", "/dav/calendars")
			w.WriteHeader(http.StatusMovedPermanently)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	endpoint, err := discoverEndpoint(srv.URL+"/", "caldav", "user", "pass")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := srv.URL + "/dav/calendars"
	if endpoint != want {
		t.Errorf("got %q, want %q", endpoint, want)
	}
}

func TestDiscoverEndpoint_DirectSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/caldav" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	endpoint, err := discoverEndpoint(srv.URL+"/", "caldav", "user", "pass")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := srv.URL + "/.well-known/caldav"
	if endpoint != want {
		t.Errorf("got %q, want %q", endpoint, want)
	}
}

func TestDiscoverEndpoint_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	_, err := discoverEndpoint(srv.URL+"/", "caldav", "user", "pass")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestDiscoverEndpoint_SetsBasicAuth(t *testing.T) {
	var gotUser, gotPass string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUser, gotPass, _ = r.BasicAuth()
		w.Header().Set("Location", "/dav/calendars")
		w.WriteHeader(http.StatusMovedPermanently)
	}))
	defer srv.Close()

	_, err := discoverEndpoint(srv.URL+"/", "caldav", "alice", "secret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotUser != "alice" {
		t.Errorf("username = %q, want %q", gotUser, "alice")
	}
	if gotPass != "secret" {
		t.Errorf("password = %q, want %q", gotPass, "secret")
	}
}

func TestResolveURL(t *testing.T) {
	c := &Client{endpoint: "https://caldav.fastmail.com/dav/calendars"}

	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "relative path",
			path: "/dav/calendars/user/x/cal/",
			want: "https://caldav.fastmail.com/dav/calendars/user/x/cal/",
		},
		{
			name: "absolute URL returned as-is",
			path: "https://other.example.com/dav/calendars/user/x/cal/",
			want: "https://other.example.com/dav/calendars/user/x/cal/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.resolveURL(tt.path)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
