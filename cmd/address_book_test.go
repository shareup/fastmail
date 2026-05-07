package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/shareup/fastmail/internal/caldav"
)

func Test_runAddressBookList_Empty(t *testing.T) {
	mock := &mockCalDAVClient{}
	var out, stderr bytes.Buffer
	err := runAddressBookList(mock, &out, &stderr, addressBookListOptions{format: FormatPlain})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.String() != "" {
		t.Errorf("stdout should be empty, got %q", out.String())
	}
	if !strings.Contains(stderr.String(), "No address books found") {
		t.Errorf("stderr should contain empty message, got %q", stderr.String())
	}
}

func Test_runAddressBookList_Formats(t *testing.T) {
	tests := []struct {
		name     string
		format   OutputFormat
		contains string
	}{
		{name: "plain", format: FormatPlain, contains: "Contacts"},
		{name: "table", format: FormatTable, contains: "NAME"},
		{name: "json", format: FormatJSON, contains: `"name"`},
		{name: "jsonl", format: FormatJSONL, contains: `"path"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockCalDAVClient{
				addressBooks: []caldav.AddressBook{
					{Path: "/dav/addressbooks/user/contacts/", Name: "Contacts", Description: "Default address book"},
				},
			}
			var out bytes.Buffer
			err := runAddressBookList(mock, &out, io.Discard, addressBookListOptions{format: tt.format})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !strings.Contains(out.String(), tt.contains) {
				t.Fatalf("stdout = %q, want to contain %q", out.String(), tt.contains)
			}
		})
	}
}

func Test_runAddressBookList_Fields(t *testing.T) {
	mock := &mockCalDAVClient{
		addressBooks: []caldav.AddressBook{
			{Path: "/dav/addressbooks/user/contacts/", Name: "Contacts", Description: "Default address book"},
		},
	}
	var out bytes.Buffer
	err := runAddressBookList(mock, &out, io.Discard, addressBookListOptions{
		format: FormatJSON,
		fields: []string{"id", "name", "path"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), `"path"`) {
		t.Errorf("output should contain path field, got %q", out.String())
	}
	if !strings.Contains(out.String(), `"id"`) || !strings.Contains(out.String(), `"contacts"`) {
		t.Errorf("output should contain synthesized id field, got %q", out.String())
	}
	if strings.Contains(out.String(), `"description"`) {
		t.Errorf("output should not contain description field, got %q", out.String())
	}
}

func Test_runAddressBookList_Quiet(t *testing.T) {
	mock := &mockCalDAVClient{
		addressBooks: []caldav.AddressBook{
			{Path: "/dav/addressbooks/user/contacts/", Name: "Contacts"},
			{Path: "/dav/addressbooks/user/empty/", Name: "Empty Contacts"},
		},
	}
	var out bytes.Buffer
	err := runAddressBookList(mock, &out, io.Discard, addressBookListOptions{quiet: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines: %q", len(lines), out.String())
	}
	if lines[0] != "/dav/addressbooks/user/contacts/" {
		t.Errorf("line 0 = %q", lines[0])
	}
	if lines[1] != "/dav/addressbooks/user/empty/" {
		t.Errorf("line 1 = %q", lines[1])
	}
}

func Test_runAddressBookList_Error(t *testing.T) {
	mock := &mockCalDAVClient{addressBooksErr: fmt.Errorf("network error")}
	err := runAddressBookList(mock, io.Discard, io.Discard, addressBookListOptions{format: FormatPlain})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "network error") {
		t.Errorf("error should mention network error, got %v", err)
	}
}

func Test_runAddressBookCreate_Success(t *testing.T) {
	mock := &mockCalDAVClient{createdAddressBookPath: "/dav/addressbooks/user/team-contacts/"}
	var out bytes.Buffer
	err := runAddressBookCreate(mock, &out, io.Discard, "Team Contacts", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdAddressBookName != "Team Contacts" {
		t.Errorf("created name = %q", mock.createdAddressBookName)
	}
	if strings.TrimSpace(out.String()) != "/dav/addressbooks/user/team-contacts/" {
		t.Errorf("stdout = %q", out.String())
	}
}

func Test_runAddressBookCreate_DryRun(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer
	err := runAddressBookCreate(mock, io.Discard, &stderr, "Team Contacts", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.createdAddressBookName != "" {
		t.Fatal("CreateAddressBook should not be called during dry-run")
	}
	if !strings.Contains(stderr.String(), `Would create address book "Team Contacts"`) {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func Test_runAddressBookCreate_InvalidName(t *testing.T) {
	tests := []string{"", "   ", "../Team", "Team/Contacts", "Team\\Contacts", "Team?x=1", "Team#frag", "Team%252e", "Team\nContacts"}
	for _, name := range tests {
		t.Run(name, func(t *testing.T) {
			err := runAddressBookCreate(&mockCalDAVClient{}, io.Discard, io.Discard, name, false)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func Test_runAddressBookCreate_Error(t *testing.T) {
	mock := &mockCalDAVClient{createAddressBookErr: fmt.Errorf("permission denied")}
	err := runAddressBookCreate(mock, io.Discard, io.Discard, "Team Contacts", false)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("error should mention permission denied, got %v", err)
	}
}

func Test_runAddressBookRename_Success(t *testing.T) {
	mock := &mockCalDAVClient{
		addressBooks: []caldav.AddressBook{
			{Path: "/dav/addressbooks/user/team/", Name: "Team Contacts"},
		},
	}
	var stderr bytes.Buffer
	err := runAddressBookRename(mock, io.Discard, &stderr, "team", "Clients", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.renamedAddressBookPath != "/dav/addressbooks/user/team/" {
		t.Errorf("renamed path = %q", mock.renamedAddressBookPath)
	}
	if mock.renamedAddressBookName != "Clients" {
		t.Errorf("renamed name = %q", mock.renamedAddressBookName)
	}
	if !strings.Contains(stderr.String(), "Renamed address book") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func Test_runAddressBookRename_DryRun(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer
	err := runAddressBookRename(mock, io.Discard, &stderr, "Team Contacts", "Clients", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.renamedAddressBookPath != "" {
		t.Fatal("RenameAddressBook should not be called during dry-run")
	}
	if !strings.Contains(stderr.String(), `Would rename address book "Team Contacts" to "Clients"`) {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func Test_runAddressBookRename_NotFound(t *testing.T) {
	mock := &mockCalDAVClient{addressBooks: []caldav.AddressBook{}}
	err := runAddressBookRename(mock, io.Discard, io.Discard, "Missing", "Clients", false)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error should mention not found, got %v", err)
	}
}

func Test_runAddressBookRename_InvalidInputs(t *testing.T) {
	tests := []struct {
		target string
		name   string
	}{
		{target: "../team", name: "Clients"},
		{target: "team?x=1", name: "Clients"},
		{target: "team#frag", name: "Clients"},
		{target: "team%252e", name: "Clients"},
		{target: "team\n", name: "Clients"},
		{target: "team", name: "../Clients"},
		{target: "team", name: "Clients/West"},
	}
	for _, tt := range tests {
		t.Run(tt.target+"/"+tt.name, func(t *testing.T) {
			err := runAddressBookRename(&mockCalDAVClient{}, io.Discard, io.Discard, tt.target, tt.name, true)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func Test_runAddressBookRename_Error(t *testing.T) {
	mock := &mockCalDAVClient{
		addressBooks:         []caldav.AddressBook{{Path: "/dav/addressbooks/user/team/", Name: "Team"}},
		renameAddressBookErr: fmt.Errorf("server error"),
	}
	err := runAddressBookRename(mock, io.Discard, io.Discard, "Team", "Clients", false)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "server error") {
		t.Errorf("error should mention server error, got %v", err)
	}
}

func Test_runAddressBookDelete_Force(t *testing.T) {
	mock := &mockCalDAVClient{
		addressBooks: []caldav.AddressBook{{Path: "/dav/addressbooks/user/team/", Name: "Team"}},
	}
	var stderr bytes.Buffer
	err := runAddressBookDelete(mock, strings.NewReader(""), io.Discard, &stderr, "Team", true, false, neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.deletedAddressBookPath != "/dav/addressbooks/user/team/" {
		t.Errorf("deleted path = %q", mock.deletedAddressBookPath)
	}
	if !strings.Contains(stderr.String(), "Deleted address book") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func Test_runAddressBookDelete_Confirmed(t *testing.T) {
	mock := &mockCalDAVClient{
		addressBooks: []caldav.AddressBook{{Path: "/dav/addressbooks/user/team/", Name: "Team"}},
	}
	err := runAddressBookDelete(mock, strings.NewReader("y\n"), io.Discard, io.Discard, "Team", false, false, alwaysInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.deletedAddressBookPath != "/dav/addressbooks/user/team/" {
		t.Errorf("deleted path = %q", mock.deletedAddressBookPath)
	}
}

func Test_runAddressBookDelete_Declined(t *testing.T) {
	mock := &mockCalDAVClient{
		addressBooks: []caldav.AddressBook{{Path: "/dav/addressbooks/user/team/", Name: "Team"}},
	}
	err := runAddressBookDelete(mock, strings.NewReader("n\n"), io.Discard, io.Discard, "Team", false, false, alwaysInteractive)
	if !errors.Is(err, ErrCancelled) {
		t.Errorf("expected ErrCancelled, got %v", err)
	}
	if mock.deletedAddressBookPath != "" {
		t.Fatal("DeleteAddressBook should not be called when declined")
	}
}

func Test_runAddressBookDelete_NonTTYWithoutForce(t *testing.T) {
	mock := &mockCalDAVClient{
		addressBooks: []caldav.AddressBook{{Path: "/dav/addressbooks/user/team/", Name: "Team"}},
	}
	err := runAddressBookDelete(mock, strings.NewReader(""), io.Discard, io.Discard, "Team", false, false, neverInteractive)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "confirmation required") {
		t.Errorf("error should mention confirmation required, got %v", err)
	}
	if mock.deletedAddressBookPath != "" {
		t.Fatal("DeleteAddressBook should not be called in non-TTY without force")
	}
}

func Test_runAddressBookDelete_DryRun(t *testing.T) {
	mock := &mockCalDAVClient{}
	var stderr bytes.Buffer
	err := runAddressBookDelete(mock, strings.NewReader(""), io.Discard, &stderr, "Team", false, true, neverInteractive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.deletedAddressBookPath != "" {
		t.Fatal("DeleteAddressBook should not be called during dry-run")
	}
	if !strings.Contains(stderr.String(), "Would delete address book Team") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func Test_runAddressBookDelete_InvalidTarget(t *testing.T) {
	tests := []string{"", "../team", "team?x=1", "team#frag", "team%252e", "team\n"}
	for _, target := range tests {
		t.Run(target, func(t *testing.T) {
			err := runAddressBookDelete(&mockCalDAVClient{}, strings.NewReader(""), io.Discard, io.Discard, target, true, false, neverInteractive)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func Test_runAddressBookDelete_Error(t *testing.T) {
	mock := &mockCalDAVClient{
		addressBooks:         []caldav.AddressBook{{Path: "/dav/addressbooks/user/team/", Name: "Team"}},
		deleteAddressBookErr: fmt.Errorf("server error"),
	}
	err := runAddressBookDelete(mock, strings.NewReader(""), io.Discard, io.Discard, "Team", true, false, neverInteractive)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "server error") {
		t.Errorf("error should mention server error, got %v", err)
	}
}
